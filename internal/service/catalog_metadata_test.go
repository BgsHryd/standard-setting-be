package service

import (
	"bytes"
	"context"
	"testing"

	"github.com/xuri/excelize/v2"
	"standard-setting/backend/internal/domain"
)

func TestCatalogWorkbookMetadataRoundTrip(t *testing.T) {
	for _, tc := range []struct {
		name, key string
		input     any
		want      *float64
	}{
		{"negative integer", " A ", -3, metadataFloat(-3)},
		{"negative decimal", "B", -1.25, metadataFloat(-1.25)},
		{"comma decimal", "A,C", "2,75", metadataFloat(2.75)},
		{"zero", "0", 0, metadataFloat(0)},
		{"missing", "Kunci essay", "", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			st := &catalogImportMemory{subjects: []domain.Subject{{Code: "MAT", Name: "Matematika"}}, items: map[string]domain.Item{}}
			s := New(st, nil, "")
			data := catalogWorkbook(t, "items", []any{"META-001", "MAT", "essay", 4, tc.key, tc.input, "Catatan"})
			result, err := s.ImportCatalogWorkbook(context.Background(), "items", data, true)
			if err != nil || !result.Valid || !result.Applied || len(result.Rows) != 1 {
				t.Fatalf("import: %+v %v", result, err)
			}
			item := st.items["META-001"]
			if item.KJ == "" || item.KJ != result.Rows[0].KJ || len(item.Rubric) != 1 || item.Rubric[0] != "Catatan" {
				t.Fatalf("key/rubric lost: %+v", item)
			}
			for _, measure := range []*float64{item.Measure, result.Rows[0].Measure} {
				if (measure == nil) != (tc.want == nil) || (measure != nil && *measure != *tc.want) {
					t.Fatalf("Measure changed: %+v", item)
				}
			}
		})
	}
}

func metadataFloat(value float64) *float64 { return &value }

func TestCatalogWorkbookPValueAcceptsOptionalDecimalsAndRejectsWholeBatch(t *testing.T) {
	st := &catalogImportMemory{subjects: []domain.Subject{{Code: "MAT", Name: "Matematika"}}, items: map[string]domain.Item{}}
	s := New(st, nil, "")
	ctx := context.Background()
	book, err := excelize.OpenReader(bytes.NewReader(catalogWorkbook(t, "items",
		[]any{"ABOVE-ONE", "MAT", "essay", 4, "Kunci"},
		[]any{"COMMA", "MAT", "essay", 4, "Kunci"},
		[]any{"ZERO", "MAT", "essay", 4, "Kunci"},
		[]any{"EMPTY", "MAT", "essay", 4, "Kunci"},
	)))
	if err != nil {
		t.Fatal(err)
	}
	defer book.Close()
	book.SetCellStr("Data", "J1", "p_value")
	book.SetCellValue("Data", "J2", 12.5)
	book.SetCellStr("Data", "J3", "0,35")
	book.SetCellValue("Data", "J4", 0)
	book.SetCellStr("Data", "J5", "-0,01")
	result, err := s.ImportCatalogWorkbook(ctx, "items", workbookBytes(t, book), true)
	if err != nil || result.Applied || len(st.items) != 0 || len(result.Errors) != 1 ||
		result.Errors[0].Row != 5 || result.Errors[0].Column != "p_value" {
		t.Fatalf("negative P-Value was not rejected atomically: %+v %v", result, err)
	}
	book.SetCellStr("Data", "J5", "")
	result, err = s.ImportCatalogWorkbook(ctx, "items", workbookBytes(t, book), true)
	if err != nil || !result.Applied || len(result.Rows) != 4 {
		t.Fatalf("valid P-Value workbook did not apply: %+v %v", result, err)
	}
	for i, id := range []string{"ABOVE-ONE", "COMMA", "ZERO", "EMPTY"} {
		want := []*float64{metadataFloat(12.5), metadataFloat(.35), metadataFloat(0), nil}[i]
		for _, value := range []*float64{st.items[id].PValue, result.Rows[i].PValue} {
			if (value == nil) != (want == nil) || (value != nil && *value != *want) {
				t.Fatalf("item %s: P-Value=%v expected %v", id, value, want)
			}
		}
	}
}

func TestCatalogWorkbookRejectsMissingKeyAndInvalidMeasureAtomically(t *testing.T) {
	for _, tc := range []struct{ key, measure, column string }{
		{"  ", "-2", "kj"}, {"A", "bukan angka", "measure"}, {"A", "NaN", "measure"},
		{"A", "Infinity", "measure"}, {"A", "1e9999", "measure"},
	} {
		t.Run(tc.column+tc.measure, func(t *testing.T) {
			st := &catalogImportMemory{subjects: []domain.Subject{{Code: "MAT", Name: "Matematika"}}, items: map[string]domain.Item{}}
			s := New(st, nil, "")
			data := catalogWorkbook(t, "items",
				[]any{"GOOD", "MAT", "essay", 4, "A", 1, ""},
				[]any{"BAD", "MAT", "essay", 4, tc.key, tc.measure, ""},
			)
			result, err := s.ImportCatalogWorkbook(context.Background(), "items", data, true)
			if err != nil || result.Valid || result.Applied || len(st.items) != 0 {
				t.Fatalf("invalid batch stored: %+v %v", result, err)
			}
			for _, issue := range result.Errors {
				if issue.Row == 3 && issue.Column == tc.column {
					return
				}
			}
			t.Fatalf("row/column missing: %+v", result.Errors)
		})
	}
}
