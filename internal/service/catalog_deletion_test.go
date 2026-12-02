package service

import (
	"errors"
	"testing"

	"go.mongodb.org/mongo-driver/mongo"
	"standard-setting/backend/internal/domain"
)

func TestDeleteCatalogItemsIsAtomicAndProtectsPreviouslyUsedItems(t *testing.T) {
	ctx, s, st, p := fixture(t, false)
	items := []domain.Item{
		{ID: "new-1", UsageStatus: domain.ItemAvailable},
		{ID: "new-2", UsageStatus: domain.ItemAvailable},
		{ID: "allocated", UsageStatus: domain.ItemAllocated, ProjectID: p.ID},
		{ID: "history", UsageStatus: domain.ItemAvailable, ProjectHistory: []domain.ItemProjectUsage{{ProjectID: "previous"}}},
		{ID: "tested", UsageStatus: domain.ItemTested},
		{ID: "locked", UsageStatus: domain.ItemAvailable, ReadOnly: true},
	}
	if err := st.UpsertItems(ctx, items); err != nil {
		t.Fatal(err)
	}
	// The draft fixture references an older item whose catalog status still says available.
	legacy := p.Subjects[0].ItemIDs[0]
	for _, blocked := range []string{"allocated", "history", "tested", "locked", legacy, "missing"} {
		t.Run(blocked, func(t *testing.T) {
			err := s.DeleteCatalogItems(ctx, "admin", []string{"new-1", blocked, "new-2"})
			if !errors.Is(err, domain.ErrCatalogItemsNotDeletable) {
				t.Fatalf("expected a conflict for %s, got %v", blocked, err)
			}
			for _, id := range []string{"new-1", "new-2"} {
				if _, err := st.GetItem(ctx, id); err != nil {
					t.Fatalf("eligible item was removed during a rejected batch: %s: %v", id, err)
				}
			}
		})
	}
	for _, invalid := range [][]string{nil, {" "}, {"new-1", "new-1"}} {
		if err := s.DeleteCatalogItems(ctx, "admin", invalid); !errors.Is(err, ErrInvalidCatalogItemDeletion) {
			t.Fatalf("invalid selection accepted: %v: %v", invalid, err)
		}
	}
	if err := s.DeleteCatalogItems(ctx, "admin", []string{"new-1", "new-2"}); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"new-1", "new-2"} {
		if _, err := st.GetItem(ctx, id); !errors.Is(err, mongo.ErrNoDocuments) {
			t.Fatalf("item still exists: %s: %v", id, err)
		}
	}
	events, err := st.ListAudit(ctx, "", "", "catalog_item_delete")
	if err != nil || len(events) != 2 {
		t.Fatalf("expected exactly two successful deletion audit events, got %v: %v", events, err)
	}
}
