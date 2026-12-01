package store

import (
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"standard-setting/backend/internal/domain"
)

// InsertCatalogItems is deliberately insert-only: an import must never replace
// an existing item, even when another writer adds that ID after validation.
func (m *Mongo) InsertCatalogItems(ctx context.Context, items []domain.Item) error {
	documents := make([]any, len(items))
	for i, item := range items {
		documents[i] = item
	}
	_, err := m.items.InsertMany(ctx, documents)
	return err
}

func (m *Mongo) UpdateCatalogItemMetadata(ctx context.Context, updates []domain.ItemMetadataUpdate) error {
	now := time.Now().UTC()
	writes := make([]mongo.WriteModel, 0, len(updates))
	for _, update := range updates {
		set := bson.M{"updatedAt": now}
		if update.KJ != "" {
			set["kj"] = update.KJ
		}
		if update.Measure != nil {
			set["measure"] = *update.Measure
		}
		if update.MeasureCategory != "" {
			set["measureCategory"] = update.MeasureCategory
		}
		if update.PValue != nil {
			set["pValue"] = *update.PValue
		}
		writes = append(writes, mongo.NewUpdateOneModel().
			SetFilter(bson.M{"_id": update.ItemID}).
			SetUpdate(bson.M{"$set": set}).
			SetUpsert(false))
	}
	result, err := m.items.BulkWrite(ctx, writes)
	if err != nil {
		return err
	}
	if result.MatchedCount != int64(len(updates)) {
		return errors.New("ID butir berubah setelah diperiksa. Periksa file kembali")
	}
	return nil
}
