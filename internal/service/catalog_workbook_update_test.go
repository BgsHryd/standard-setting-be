package service

import (
	"bytes"
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/xuri/excelize/v2"
	"go.mongodb.org/mongo-driver/mongo"
	"standard-setting/backend/internal/domain"
)

func itemUpdateWorkbook(t *testing.T, rows ...[]any) []byte {
	t.Helper()
	f := excelize.NewFile()
	defer f.Close()
	f.SetSheetName("Sheet1", "Data")
	headers := []string{"id_butir", "kj", "measure", "kategori_measure"}
	f.SetSheetRow("Data", "A1", &headers)
	for i := range rows {
		cell, _ := excelize.CoordinatesToCellName(1, i+2)
		f.SetSheetRow("Data", cell, &rows[i])
	}
	return workbookBytes(t, f)
}

func TestCatalogItemUpdateWorkbookRejectsUnknownIDWithoutWriting(t *testing.T) {
	st := &catalogImportMemory{items: map[string]domain.Item{
		"001": {ID: "001", KJ: "A", UsageStatus: domain.ItemAvailable},
	}}
	s := New(st, nil, "")
	data := itemUpdateWorkbook(t, []any{"001", "C", 0}, []any{"NEW", "B"})
	for _, apply := range []bool{false, true} {
		result, err := s.ImportCatalogWorkbook(context.Background(), "items-update", data, apply)
		if err != nil || result.Valid || result.Applied || len(result.Errors) != 1 ||
			result.Errors[0].Row != 3 || result.Errors[0].Column != "id_butir" || result.Errors[0].Value != "NEW" {
			t.Fatalf("expected rejection at unknown ID: %+v, %v", result, err)
		}
		if len(st.items) != 1 || st.items["001"].KJ != "A" {
			t.Fatal("invalid workbook changed catalog")
		}
	}
}

func TestCatalogItemUpdateWorkbookValidatesExistingItem(t *testing.T) {
	count := 3
	st := &catalogImportMemory{items: map[string]domain.Item{
		"001": {ID: "001", QuestionType: domain.QuestionTypeComplexBS, OptionCount: &count, KJ: "BSB", UsageStatus: domain.ItemAllocated},
		"002": {ID: "002", KJ: "A", UsageStatus: domain.ItemTested},
		"003": {ID: "003", KJ: "A", UsageStatus: domain.ItemAvailable},
	}}
	s := New(st, nil, "")
	data := itemUpdateWorkbook(t, []any{"001", "B,B,B", "NaN", "Sulit"}, []any{"001", "SSB"}, []any{"002", "C"}, []any{"003"})
	result, err := s.ImportCatalogWorkbook(context.Background(), "items-update", data, true)
	if err != nil || result.Valid || result.Applied {
		t.Fatalf("invalid workbook accepted: %+v, %v", result, err)
	}
	var got []string
	for _, issue := range result.Errors {
		got = append(got, issue.Column)
	}
	want := []string{"kj", "measure", "kategori_measure", "id_butir", "id_butir", "baris"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("wrong row errors: %+v", result.Errors)
	}
}

func TestCatalogItemUpdateWorkbookUpdatesOnlyMetadata(t *testing.T) {
	ctx, s, st, _ := fixture(t, true)
	before, err := st.GetItem(ctx, "MAT-001")
	if err != nil {
		t.Fatal(err)
	}
	otherBefore, err := st.GetItem(ctx, "MAT-002")
	if err != nil {
		t.Fatal(err)
	}
	otherBefore.KJ = "Kunci lama"
	otherBefore.PValue = metadataFloat(.63)
	if err := st.UpsertItems(ctx, []domain.Item{otherBefore}); err != nil {
		t.Fatal(err)
	}
	book, err := s.CatalogWorkbookTemplate(ctx, "items-update")
	if err != nil {
		t.Fatal(err)
	}
	f, err := excelize.OpenReader(bytes.NewReader(book))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	first := []any{"MAT-001", "B", 0, "sukar", "12,5"}
	second := []any{"MAT-002", "", "-1,25"}
	f.SetSheetRow("Data", "A2", &first)
	f.SetSheetRow("Data", "A3", &second)
	data := workbookBytes(t, f)
	preview, err := s.ImportCatalogWorkbook(ctx, "items-update", data, false)
	if err != nil || !preview.Valid || preview.Applied || preview.Count != 2 || len(preview.Rows) != 2 ||
		preview.Rows[0].Measure == nil || *preview.Rows[0].Measure != 0 || preview.Rows[1].KJ != "" ||
		preview.Rows[0].PValue == nil || *preview.Rows[0].PValue != 12.5 || preview.Rows[1].PValue != nil {
		t.Fatalf("unexpected preview: %+v, %v", preview, err)
	}
	unchanged, err := st.GetItem(ctx, before.ID)
	if err != nil || !reflect.DeepEqual(unchanged, before) {
		t.Fatalf("preview changed item: %+v, %v", unchanged, err)
	}
	result, err := s.ImportCatalogWorkbook(ctx, "items-update", data, true)
	if err != nil || !result.Applied {
		t.Fatalf("update failed: %+v, %v", result, err)
	}
	after, err := st.GetItem(ctx, before.ID)
	want := before
	zero := 0.0
	want.KJ, want.Measure, want.MeasureCategory, want.PValue, want.UpdatedAt = "B", &zero, "Sukar", metadataFloat(12.5), after.UpdatedAt
	if err != nil || !reflect.DeepEqual(after, want) {
		t.Fatalf("updated unexpected fields: %+v, %v", after, err)
	}
	other, err := st.GetItem(ctx, "MAT-002")
	if err != nil || other.KJ != otherBefore.KJ || other.Measure == nil || *other.Measure != -1.25 ||
		other.PValue == nil || *other.PValue != *otherBefore.PValue {
		t.Fatalf("partial update lost existing metadata: %+v, %v", other, err)
	}
	f.SetCellStr("Data", "E2", "0,25")
	for _, invalid := range []string{"0", "-0.01"} {
		f.SetCellStr("Data", "E3", invalid)
		invalidPValue, err := s.ImportCatalogWorkbook(ctx, "items-update", workbookBytes(t, f), true)
		if err != nil || invalidPValue.Applied || len(invalidPValue.Errors) != 1 ||
			invalidPValue.Errors[0].Row != 3 || invalidPValue.Errors[0].Column != "p_value" {
			t.Fatalf("P-Value %q update did not reject the batch: %+v %v", invalid, invalidPValue, err)
		}
	}
	if got, err := st.GetItem(ctx, before.ID); err != nil || got.PValue == nil || *got.PValue != 12.5 {
		t.Fatalf("invalid batch modified another item: %+v %v", got, err)
	}
	rejected, err := s.ImportCatalogWorkbook(ctx, "items-update", itemUpdateWorkbook(t, []any{"MAT-001", "C"}, []any{"NEW", "B"}), true)
	if err != nil || rejected.Applied || rejected.Valid {
		t.Fatalf("mixed workbook accepted: %+v, %v", rejected, err)
	}
	if found, _ := st.GetItem(ctx, before.ID); found.KJ != "B" {
		t.Fatalf("invalid workbook overwrote key: %+v", found)
	}
	if _, err := st.GetItem(ctx, "NEW"); !errors.Is(err, mongo.ErrNoDocuments) {
		t.Fatalf("invalid workbook inserted item: %v", err)
	}
}
