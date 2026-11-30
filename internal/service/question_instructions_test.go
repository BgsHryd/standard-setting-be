package service

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"testing"

	"standard-setting/backend/internal/domain"
)

func TestPGKScoreMappingsByOptionCount(t *testing.T) {
	ctx := context.Background()
	st := &instructionMemory{actor: domain.User{ID: "admin", Role: domain.RoleAdminSuper, Active: true}}
	st.config = domain.QuestionInstructionConfig{Version: 1, PGKRecode: []int{0, 1, 1, 1, 2, 2}}
	s := New(st, nil, "")
	initial, err := s.QuestionInstructions(ctx)
	legacy := []domain.PGKScoreMapping{{OptionCount: 5, Scores: st.config.PGKRecode}}
	if err != nil || !reflect.DeepEqual(initial.PGKScoreMappings, legacy) {
		t.Fatal(initial.PGKScoreMappings, err)
	}
	for _, invalid := range [][]domain.PGKScoreMapping{
		{{OptionCount: 3, Scores: []int{0, 2, 1, 3}}},
		{{OptionCount: 3, Scores: []int{0, 1, 2}}},
		{{OptionCount: 3, Scores: []int{1, 1, 2, 3}}},
		{{OptionCount: 3, Scores: []int{0, 0, 0, 0}}},
		{{OptionCount: 5, Scores: legacy[0].Scores}, legacy[0]},
	} {
		_, err := s.SaveQuestionSettings(ctx, "admin", initial.Version, initial.Instructions, QuestionInstructionSettings{PGKScoreMappings: invalid})
		if err == nil || st.config.Version != initial.Version {
			t.Fatal("invalid mappings saved", invalid, err)
		}
	}
	mappings := []domain.PGKScoreMapping{
		{OptionCount: 3, Scores: []int{0, 1, 3, 4}},
		{OptionCount: 5, Scores: []int{0, 0, 1, 2, 2, 3}},
	}
	saved, err := s.SaveQuestionSettings(ctx, "admin", initial.Version, initial.Instructions, QuestionInstructionSettings{PGKScoreMappings: mappings})
	if err != nil || !reflect.DeepEqual(saved.PGKScoreMappings, mappings) {
		t.Fatal(saved.PGKScoreMappings, err)
	}
	current, err := s.SaveQuestionInstructions(ctx, "admin", saved.Version, saved.Instructions)
	if err != nil || !reflect.DeepEqual(current.PGKScoreMappings, mappings) {
		t.Fatal(current.PGKScoreMappings, err)
	}
	ctx, panelist, _, project := fixture(t, true)
	panelist.store = &answerFormStore{Store: panelist.store, config: current}
	form, err := panelist.PanelistForm(ctx, "p1", project.ID, "MAT")
	if err != nil || !reflect.DeepEqual(form.PGKScoreMappings, mappings) {
		t.Fatal(form.PGKScoreMappings, err)
	}
	_, err = s.SaveQuestionSettings(ctx, "admin", current.Version, current.Instructions, QuestionInstructionSettings{PGKScoreMappings: []domain.PGKScoreMapping{}})
	if err != nil {
		t.Fatal(err)
	}
	empty, err := s.QuestionInstructions(ctx)
	if err != nil || empty.PGKScoreMappings == nil || len(empty.PGKScoreMappings) != 0 {
		t.Fatal("deleted mappings were restored", empty.PGKScoreMappings, err)
	}
}

func TestPGKRecodePersistsAndReachesPanelistForm(t *testing.T) {
	ctx := context.Background()
	st := &instructionMemory{actor: domain.User{ID: "admin", Role: domain.RoleAdminSuper, Active: true}}
	s := New(st, nil, "")
	initial, err := s.QuestionInstructions(ctx)
	if err != nil || !slices.Equal(initial.PGKRecode, []int{0, 0, 1, 1, 2, 2}) {
		t.Fatal(initial.PGKRecode, err)
	}
	for _, invalid := range [][]int{{}, {0, 1, 2}, {0, 1, 1, 0, 2, 2}, {0, 0, 0, 2, 2, 2}, {0, 0, 1, 1, 2, 3}} {
		_, err := s.SaveQuestionSettings(ctx, "admin", 0, initial.Instructions, QuestionInstructionSettings{PGKRecode: invalid})
		if err == nil || st.config.Version != 0 {
			t.Fatal("invalid mapping saved", invalid, err)
		}
	}
	custom := []int{0, 1, 1, 1, 2, 2}
	saved, err := s.SaveQuestionSettings(ctx, "admin", 0, initial.Instructions, QuestionInstructionSettings{PGKRecode: custom})
	if err != nil || !slices.Equal(saved.PGKRecode, custom) {
		t.Fatal(saved.PGKRecode, err)
	}
	updated, err := s.SaveQuestionInstructions(ctx, "admin", saved.Version, saved.Instructions)
	if err != nil || !slices.Equal(updated.PGKRecode, custom) {
		t.Fatal("legacy save changed mapping", updated.PGKRecode, err)
	}
	ctx, panelist, _, project := fixture(t, true)
	panelist.store = &answerFormStore{Store: panelist.store, config: updated}
	form, err := panelist.PanelistForm(ctx, "p1", project.ID, "MAT")
	if err != nil || !slices.Equal(form.PGKRecode, custom) {
		t.Fatal(form.PGKRecode, err)
	}
}

func TestQuestionInstructionsSaveSanitizesPersistsAndRejectsStaleVersion(t *testing.T) {
	m := &instructionMemory{actor: domain.User{ID: "admin", Role: domain.RoleAdminSuper, Active: true}}
	s := New(m, nil, "")
	ctx := context.Background()
	first, err := s.QuestionInstructions(ctx)
	if err != nil || first.Version != 0 || len(first.Instructions) != 5 {
		t.Fatal(first, err)
	}
	first.Instructions[domain.QuestionTypePG] = `<h1 onclick="bad()">Petunjuk baru</h1><p><u>Isi</u></p>`
	saved, err := s.SaveQuestionInstructions(ctx, "admin", 0, first.Instructions)
	if err != nil || saved.Version != 1 || saved.Instructions[domain.QuestionTypePG] != `<h1>Petunjuk baru</h1><p><u>Isi</u></p>` {
		t.Fatal(saved, err)
	}
	reloaded, err := s.QuestionInstructions(ctx)
	if err != nil || reloaded.Version != 1 || reloaded.Instructions[domain.QuestionTypePG] != saved.Instructions[domain.QuestionTypePG] {
		t.Fatal(reloaded, err)
	}
	if _, err = s.SaveQuestionInstructions(ctx, "admin", 0, first.Instructions); !errors.Is(err, domain.ErrInstructionConflict) {
		t.Fatal("stale save accepted", err)
	}
}

func TestQuestionInstructionsEnforceAdminAndCompleteValidContent(t *testing.T) {
	for _, role := range []domain.Role{domain.RolePanelist, domain.RolePICMapel, domain.RoleAdminSuper} {
		m := &instructionMemory{actor: domain.User{Role: role, Active: role != domain.RoleAdminSuper}}
		if _, err := New(m, nil, "").SaveQuestionInstructions(context.Background(), "actor", 0, domain.DefaultQuestionInstructions()); err == nil {
			t.Fatal("unauthorized actor accepted", role)
		}
	}
	m := &instructionMemory{actor: domain.User{Role: domain.RoleAdminSuper, Active: true}}
	for _, kind := range []domain.QuestionType{domain.QuestionTypePG, "unknown"} {
		content := domain.DefaultQuestionInstructions()
		content[kind] = "<p> </p>"
		if _, err := New(m, nil, "").SaveQuestionInstructions(context.Background(), "admin", 0, content); err == nil || m.config.Version != 0 {
			t.Fatal("invalid content saved", err)
		}
	}
	m.readErr = errors.New("database unavailable")
	if _, err := New(m, nil, "").QuestionInstructions(context.Background()); err == nil {
		t.Fatal("DB outage hidden by defaults")
	}
}

func TestQuestionInstructionsAuditUsesReadableTarget(t *testing.T) {
	contexts, err := New(nil, nil, "").AuditContexts(context.Background(), []domain.AuditEvent{{ID: "a", Action: "question_instructions_update"}})
	if err != nil || contexts["a"].TargetLabel != "Config · Petunjuk jenis soal" {
		t.Fatal(contexts, err)
	}
}
