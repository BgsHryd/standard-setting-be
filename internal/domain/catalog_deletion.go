package domain

import "errors"

var ErrCatalogItemsNotDeletable = errors.New("ada butir pilihan yang sudah terkait proyek, terkunci, atau tidak tersedia")

func (item Item) CanDeleteFromCatalog() bool {
	return item.UsageStatus == ItemAvailable && !item.ReadOnly &&
		item.ProjectID == "" && item.ProjectName == "" && len(item.ProjectHistory) == 0 &&
		item.FinalResult == nil
}
