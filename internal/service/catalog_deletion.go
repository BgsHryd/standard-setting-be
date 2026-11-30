package service

import (
	"context"
	"errors"
	"strings"
)

var ErrInvalidCatalogItemDeletion = errors.New("pilih minimal satu ID butir yang valid dan unik")

type catalogItemDeleter interface {
	DeleteUnallocatedItems(context.Context, []string) error
}

func (s *Service) DeleteCatalogItems(ctx context.Context, actor string, ids []string) error {
	if len(ids) == 0 {
		return ErrInvalidCatalogItemDeletion
	}
	seen := make(map[string]bool, len(ids))
	for _, id := range ids {
		if id == "" || id != strings.TrimSpace(id) || seen[id] {
			return ErrInvalidCatalogItemDeletion
		}
		seen[id] = true
	}
	st, ok := s.store.(catalogItemDeleter)
	if !ok {
		return errors.New("penyimpanan penghapusan butir tidak tersedia")
	}
	return s.store.WithTransaction(ctx, func(tx context.Context) error {
		if err := st.DeleteUnallocatedItems(tx, ids); err != nil {
			return err
		}
		for _, id := range ids {
			if err := s.recordAudit(tx, actor, id, "", "catalog_item_delete"); err != nil {
				return err
			}
		}
		return nil
	})
}
