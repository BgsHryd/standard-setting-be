package httpapi

import (
	"github.com/gofiber/fiber/v2"
	"standard-setting/backend/internal/domain"
	"standard-setting/backend/internal/service"
)

type panelistItemDTO struct {
	domain.Item
	KJ              *string  `json:"kj,omitempty"`
	SimulationKey   *string  `json:"simulationKey,omitempty"`
	Measure         *float64 `json:"measure,omitempty"`
	MeasureCategory string   `json:"measureCategory,omitempty"`
	PValue          *float64 `json:"pValue,omitempty"`
}

func panelistFormView(form service.PanelistForm) any {
	showPValue := form.Subject.PValueVisibleToPanelists()
	form.Subject.ShowPValue = &showPValue
	items := make([]panelistItemDTO, len(form.Items))
	for i, item := range form.Items {
		items[i].Item = item
		if form.Subject.ShowKJ {
			key := item.KJ
			items[i].KJ = &key
		}
		// Simulation is authorized independently of the PIC's KJ display toggle.
		if form.ShowExamples[item.QuestionType] && (item.QuestionType == domain.QuestionTypeComplexMCMA || item.QuestionType == domain.QuestionTypeComplexBS) {
			key := item.KJ
			items[i].SimulationKey = &key
		}
		if form.Subject.ShowMeasure {
			items[i].Measure = item.Measure
			items[i].MeasureCategory = item.MeasureCategory
		}
		if showPValue {
			items[i].PValue = item.PValue
		}
	}
	return struct {
		service.PanelistForm
		Items []panelistItemDTO `json:"items"`
	}{form, items}
}

func (h *Handler) setPanelistDisplay(c *fiber.Ctx) error {
	if err := h.requireService(c); err != nil {
		return err
	}
	var request struct {
		ShowKJ         *bool `json:"showKJ"`
		ShowMeasure    *bool `json:"showMeasure"`
		ShowPValue     *bool `json:"showPValue"`
		ShowWrightMap  *bool `json:"showWrightMap"`
		ProjectVersion *int  `json:"projectVersion"`
	}
	if err := c.BodyParser(&request); err != nil || request.ShowKJ == nil || request.ShowMeasure == nil || request.ProjectVersion == nil || *request.ProjectVersion < 0 {
		return errorResponse(c, 422, "showKJ, showMeasure, dan projectVersion wajib diisi dengan nilai yang valid")
	}
	result, err := h.service.SetPanelistDisplay(c.UserContext(), getClaims(c).Subject, service.PanelistDisplayInput{
		ShowKJ:         *request.ShowKJ,
		ShowMeasure:    *request.ShowMeasure,
		ShowPValue:     request.ShowPValue,
		ShowWrightMap:  request.ShowWrightMap,
		ProjectVersion: *request.ProjectVersion,
	})
	if err != nil {
		return coreError(c, err, 422)
	}
	return success(c, result)
}
