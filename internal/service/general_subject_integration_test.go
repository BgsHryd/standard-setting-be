package service

import (
	"bytes"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/xuri/excelize/v2"
	"standard-setting/backend/internal/domain"
)

func TestGeneralSubjectItemFollowsDestinationThroughProjectLifecycle(t *testing.T) {
	ctx, s, st, _ := fixture(t, false)
	for _, sub := range []domain.Subject{
		{Code: "PU", Name: "Pengetahuan Umum", NormalizedName: "pengetahuan umum"},
		{Code: "BIO", Name: "Biologi", NormalizedName: "biologi"},
	} {
		if err := st.CreateSubject(ctx, sub); err != nil {
			t.Fatal(err)
		}
		if err := st.UpsertItems(ctx, []domain.Item{{
			ID: sub.Code + "-001", SubjectCode: sub.Code, SubjectName: sub.Name,
			QuestionType: domain.QuestionTypePG, MaxScore: 1, UsageStatus: domain.ItemAvailable,
		}}); err != nil {
			t.Fatal(err)
		}
	}
	input := domain.Project{
		Name: "Proyek butir umum", PlannedRounds: 1,
		StartDate: time.Now().Add(-time.Hour), EndDate: time.Now().Add(time.Hour),
		Subjects: []domain.ProjectSubject{{
			Code: "MAT", CandidateDefinition: "Menguasai konsep dasar.", PICName: "PIC",
			PanelistCount: 1, PanelistNames: []string{"Panelis"}, ItemIDs: []string{"BIO-001"},
		}},
	}
	if _, err := s.SaveProject(ctx, input, "admin"); err == nil || !strings.Contains(err.Error(), "BIO-001") {
		t.Fatalf("butir Khusus dari mapel lain harus ditolak: %v", err)
	}
	input.Subjects[0].ItemIDs = []string{"PU-001"}
	if _, err := s.SaveProject(ctx, input, "admin"); err == nil {
		t.Fatal("mapel lama tanpa jenis harus dianggap Khusus")
	}
	updated, err := s.UpdateSubjectKind(ctx, "PU", "umum")
	if err != nil || updated.Kind != domain.SubjectGeneral || updated.Name != "Pengetahuan Umum" || updated.Code != "PU" {
		t.Fatalf("ubah mapel lama menjadi Umum: %+v, %v", updated, err)
	}
	input.Subjects = append(input.Subjects, domain.ProjectSubject{
		Code: "BIO", CandidateDefinition: "Menguasai konsep dasar.", PICName: "PIC Biologi",
		PanelistCount: 1, PanelistNames: []string{"Panelis Biologi"}, ItemIDs: []string{"PU-001", "PU-001"},
	})
	if _, err := s.SaveProject(ctx, input, "admin"); err == nil {
		t.Fatal("butir Umum ganda pada mapel yang sama harus ditolak")
	}
	input.Subjects[1].ItemIDs = []string{"PU-001"}
	p, err := s.SaveProject(ctx, input, "admin")
	if err != nil {
		t.Fatal(err)
	}
	savedItems, err := st.ListItems(ctx, "MAT", p.ID, false)
	if err != nil || len(savedItems) != 1 || savedItems[0].SubjectCode != "PU" {
		t.Fatalf("alokasi MAT harus memuat butir dengan mapel asal PU: %v, %v", savedItems, err)
	}
	unassigned, err := st.ListItems(ctx, "PU", p.ID, false)
	if err != nil || len(unassigned) != 0 {
		t.Fatalf("butir tidak boleh muncul di mapel tujuan yang tidak dialokasikan: %v, %v", unassigned, err)
	}
	if _, err := s.UpdateSubjectKind(ctx, "PU", "khusus"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SaveProject(ctx, input, "admin"); err == nil {
		t.Fatal("mapel yang kembali Khusus tidak boleh dialokasikan ke mapel lain di proyek baru")
	}
	p, err = s.GetProject(ctx, p.ID)
	if err != nil {
		t.Fatal(err)
	}
	p, err = s.SaveProject(ctx, p, "admin")
	if err != nil {
		t.Fatalf("alokasi lama tetap harus bisa disimpan: %v", err)
	}
	accountRows, err := s.AccountRows(ctx, p.ID)
	if err != nil {
		t.Fatal(err)
	}
	var accounts []AccountInput
	for _, r := range accountRows {
		accounts = append(accounts, AccountInput{SlotID: r.SlotID, Name: r.Name, Role: r.Role, SubjectCode: r.SubjectCode})
	}
	if _, err := s.GenerateAccounts(ctx, p.ID, accounts); err != nil {
		t.Fatal(err)
	}
	p, issues, err := s.ActivateProject(ctx, p.ID)
	if err != nil || len(issues) != 0 {
		t.Fatalf("aktivasi: %v, %v", issues, err)
	}
	for i, sub := range p.Subjects {
		userID := sub.PanelistUserIDs[0]
		form, err := s.PanelistForm(ctx, userID, p.ID, sub.Code)
		if err != nil || len(form.Items) != 1 || form.Items[0].ID != "PU-001" {
			t.Fatalf("butir umum tidak muncul di borang %s: %v, %v", sub.Code, form.Items, err)
		}
		score := 65 + 15*i
		if _, err := s.SaveSubmissionWithOptions(ctx, userID, "Panelis", p.ID, sub.Code, 1, "PU-001",
			domain.Answer{QuestionType: domain.QuestionTypePG, Value: &score},
			SubmissionOptions{CandidateVersion: sub.CandidateVersion, RoundRevision: 1}); err != nil {
			t.Fatal(err)
		}
		if _, err := s.SubmitPanelistRound(ctx, userID, 1, 1, true); err != nil {
			t.Fatal(err)
		}
		if _, err := s.RoundAction(ctx, p.ID, sub.Code, "finalize", "FINALISASI PUTARAN", sub.PICUserID, 1, 1); err != nil {
			t.Fatal(err)
		}
		p, err = st.GetProject(ctx, p.ID)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := s.LockFinalNBK(ctx, sub.PICUserID, p.ID, sub.Code, 1, 1, p.Version, "Kesepakatan panel"); err != nil {
			t.Fatal(err)
		}
		rounds, err := st.ListRounds(ctx, p.ID, sub.Code)
		if err != nil || len(rounds) != 1 || rounds[0].FinalSnapshot == nil ||
			rounds[0].FinalSnapshot.ItemStatistics["PU-001"].Mean != float64(score) {
			t.Fatalf("hasil putaran harus sesuai alokasi %s: %+v, %v", sub.Code, rounds, err)
		}
	}
	if _, err := s.CompleteProject(ctx, p.ID, "SELESAIKAN PROYEK"); err != nil {
		t.Fatal(err)
	}
	detail, err := s.ItemResult(ctx, "PU-001")
	if err != nil || detail.Item.SubjectCode != "PU" || detail.Statistics == nil ||
		detail.Statistics.Mean != 80 || len(detail.Responses) != 1 || detail.Responses[0].SubjectCode != "BIO" {
		t.Fatalf("hasil Master Butir harus menampilkan respons mapel yang sama dengan statistik: %+v, %v", detail, err)
	}
	subjects, err := s.ListSubjects(ctx)
	if err != nil {
		t.Fatal(err)
	}
	kinds := map[string]string{}
	for _, sub := range subjects {
		kinds[sub.Code] = string(sub.Kind)
	}
	if got := []string{kinds["MAT"], kinds["PU"], kinds["BIO"]}; !reflect.DeepEqual(got, []string{"khusus", "khusus", "khusus"}) {
		t.Fatalf("jenis mapel lama dan baru: %v", got)
	}
}

func TestGeneralItemCanBeImportedForMultipleSubjects(t *testing.T) {
	ctx, s, st, p := fixture(t, false)
	const itemID = "PU-001"
	if err := st.CreateSubject(ctx, domain.Subject{Code: "PU", Name: "Pengetahuan Umum", Kind: domain.SubjectGeneral}); err != nil {
		t.Fatal(err)
	}
	if err := st.UpsertItems(ctx, []domain.Item{{
		ID: itemID, SubjectCode: "PU", SubjectName: "Pengetahuan Umum",
		QuestionType: domain.QuestionTypePG, MaxScore: 1, UsageStatus: domain.ItemAvailable,
	}}); err != nil {
		t.Fatal(err)
	}

	template, err := s.Template(ctx, p.ID, 2)
	if err != nil {
		t.Fatal(err)
	}
	stepTwo, err := excelize.OpenReader(bytes.NewReader(template))
	if err != nil {
		t.Fatal(err)
	}
	defer stepTwo.Close()
	for i, row := range [][]any{{"MAT", itemID}, {"IPA", itemID}, {"Ilmu Pengetahuan Alam", itemID}} {
		cell, _ := excelize.CoordinatesToCellName(1, i+2)
		stepTwo.SetSheetRow("Data", cell, &row)
	}
	invalid, err := s.ImportWorkbook(ctx, p.ID, 2, workbookBytes(t, stepTwo), true)
	if err != nil || invalid.Valid || invalid.Applied || len(invalid.Errors) != 1 || invalid.Errors[0].Row != 4 {
		t.Errorf("hanya duplikat dalam mapel yang sama yang harus ditolak: %+v, %v", invalid, err)
	}
	stepTwo.SetCellStr("Data", "A4", "")
	stepTwo.SetCellStr("Data", "B4", "")
	result, err := s.ImportWorkbook(ctx, p.ID, 2, workbookBytes(t, stepTwo), true)
	if err != nil || !result.Applied || result.Project == nil ||
		!contains(itemStructure(*result.Project)["MAT"], itemID) || !contains(itemStructure(*result.Project)["IPA"], itemID) {
		t.Errorf("impor Langkah 2 harus menyimpan dua alokasi: %+v, %v", result, err)
	}

	full := filledProjectWorkbook(t, s)
	full.SetCellStr("Mapel", "A3", "IPA")
	full.SetCellStr("Butir", "B2", itemID)
	full.SetCellStr("Butir", "A3", "IPA")
	full.SetCellStr("Butir", "B3", itemID)
	pic := []any{"IPA", "pic_mapel", "PIC IPA"}
	panelist := []any{"IPA", "panelis", "Panelis IPA"}
	full.SetSheetRow("Personel", "A4", &pic)
	full.SetSheetRow("Personel", "A5", &panelist)
	draft, err := s.ImportProjectWorkbook(ctx, workbookBytes(t, full), true, "admin")
	if err != nil || !draft.Applied || draft.Project == nil ||
		!contains(itemStructure(*draft.Project)["MAT"], itemID) || !contains(itemStructure(*draft.Project)["IPA"], itemID) {
		t.Errorf("impor proyek harus menyimpan dua alokasi: %+v, %v", draft, err)
	}
}
