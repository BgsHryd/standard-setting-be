package httpapi

import (
	"errors"

	"github.com/gofiber/fiber/v2"
	"standard-setting/backend/internal/domain"
	"standard-setting/backend/internal/service"
)

// The shared domain Item omits these fields from JSON. Only admin endpoints
// explicitly add them. Panelist forms use a separate DTO gated by PIC settings.
type catalogItemDTO struct {
	domain.Item
	KJ              string   `json:"kj"`
	Measure         *float64 `json:"measure"`
	MeasureCategory string   `json:"measureCategory"`
	PValue          *float64 `json:"pValue"`
	CanDelete       bool     `json:"canDelete"`
}

func adminItem(item domain.Item) catalogItemDTO {
	return catalogItemDTO{
		Item: item, KJ: item.KJ, Measure: item.Measure, MeasureCategory: item.MeasureCategory,
		PValue:    item.PValue,
		CanDelete: item.CanDeleteFromCatalog(),
	}
}

func (h *Handler) deleteCatalogItems(c *fiber.Ctx) error {
	if err := h.requireService(c); err != nil {
		return err
	}
	var request struct {
		ItemIDs []string `json:"itemIds"`
	}
	if err := c.BodyParser(&request); err != nil {
		return errorResponse(c, 422, "daftar ID butir tidak valid")
	}
	err := h.service.DeleteCatalogItems(c.UserContext(), getClaims(c).Subject, request.ItemIDs)
	switch {
	case errors.Is(err, service.ErrInvalidCatalogItemDeletion):
		return errorResponse(c, 422, err.Error())
	case errors.Is(err, domain.ErrCatalogItemsNotDeletable):
		return errorResponse(c, 409, err.Error())
	case err != nil:
		return err
	default:
		return success(c, fiber.Map{"deleted": len(request.ItemIDs)})
	}
}

func adminItems(items []domain.Item) []catalogItemDTO {
	result := make([]catalogItemDTO, len(items))
	for i, item := range items {
		result[i] = adminItem(item)
	}
	return result
}
