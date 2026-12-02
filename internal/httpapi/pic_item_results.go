package httpapi

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"standard-setting/backend/internal/domain"
	"standard-setting/backend/internal/service"
)

type picMonitoringItem struct {
	domain.Item
	Measure         *float64 `json:"measure,omitempty"`
	MeasureCategory string   `json:"measureCategory,omitempty"`
	PValue          *float64 `json:"pValue,omitempty"`
}

func picItemsWithMetadata(items []domain.Item) []picMonitoringItem {
	out := make([]picMonitoringItem, 0, len(items))
	for _, item := range items {
		out = append(out, picMonitoringItem{
			Item: item, Measure: item.Measure, MeasureCategory: item.MeasureCategory, PValue: item.PValue,
		})
	}
	return out
}

func picMonitoringResponse(monitoring service.Monitoring) any {
	showPValue := monitoring.Subject.PValueVisibleToPanelists()
	monitoring.Subject.ShowPValue = &showPValue
	return struct {
		service.Monitoring
		Items []picMonitoringItem `json:"items"`
	}{monitoring, picItemsWithMetadata(monitoring.Items)}
}

func (h *Handler) registerPICItemResultRoutes(pic fiber.Router) {
	pic.Get("/item-results", h.picItemResults)
}
func (h *Handler) picItemResults(c *fiber.Ctx) error {
	if err := h.requireService(c); err != nil {
		return err
	}
	claims := getClaims(c)
	if (c.Query("projectId") != "" && c.Query("projectId") != claims.ProjectID) || (c.Query("subjectCode") != "" && c.Query("subjectCode") != claims.SubjectCode) {
		return errorResponse(c, 403, "proyek/mapel di luar penugasan PIC")
	}
	number, err := strconv.Atoi(c.Query("round", "0"))
	if err != nil || number < 0 {
		return errorResponse(c, 422, "putaran harus angka positif atau 0 untuk putaran terbaru")
	}
	result, err := h.service.PICItemResults(c.UserContext(), claims.Subject, number)
	if err != nil {
		return coreError(c, err, 422)
	}
	return success(c, result)
}
