package store

import (
	"context"
	"errors"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"standard-setting/backend/internal/domain"
)

// Called within the catalog transaction. Allocation also writes the item
// documents, so a concurrent allocation conflicts with deleting those items.
func (m *Mongo) DeleteUnallocatedItems(ctx context.Context, ids []string) error {
	idFilter := bson.M{"$in": ids}
	err := m.projects.FindOne(ctx, bson.M{"subjects.itemIds": idFilter},
		options.FindOne().SetProjection(bson.M{"_id": 1})).Err()
	if err == nil {
		return domain.ErrCatalogItemsNotDeletable
	}
	if !errors.Is(err, mongo.ErrNoDocuments) {
		return err
	}
	filter := bson.M{"_id": idFilter}
	cursor, err := m.items.Find(ctx, filter)
	if err != nil {
		return err
	}
	defer cursor.Close(ctx)
	var items []domain.Item
	if err := cursor.All(ctx, &items); err != nil {
		return err
	}
	if len(items) != len(ids) {
		return domain.ErrCatalogItemsNotDeletable
	}
	for _, item := range items {
		if !item.CanDeleteFromCatalog() {
			return domain.ErrCatalogItemsNotDeletable
		}
	}
	result, err := m.items.DeleteMany(ctx, filter)
	if err != nil {
		return err
	}
	if result.DeletedCount != int64(len(ids)) {
		return domain.ErrCatalogItemsNotDeletable
	}
	return nil
}
