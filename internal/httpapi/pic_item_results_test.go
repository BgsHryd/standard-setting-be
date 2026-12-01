package httpapi

import (
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"standard-setting/backend/internal/auth"
	"standard-setting/backend/internal/domain"
	"standard-setting/backend/internal/service"
)

func TestPICMonitoringIncludesMeasuresWithoutAnswerKey(t *testing.T) {
	measure, pValue := -0.25, 0.0
	item := domain.Item{ID: "MAT-1", KJ: "private", Measure: &measure, PValue: &pValue}
	payload, err := json.Marshal(picMonitoringResponse(service.Monitoring{Items: []domain.Item{item}}))
	if err != nil {
		t.Fatal(err)
	}
	var result struct {
		Items []map[string]any `json:"items"`
	}
	if err := json.Unmarshal(payload, &result); err != nil {
		t.Fatal(err)
	}
	if len(result.Items) != 1 {
		t.Fatalf("missing items in PIC payload: %s", payload)
	}
	fields := result.Items[0]
	if fields["id"] != "MAT-1" || fields["measure"] != measure || fields["pValue"] != pValue || fields["kj"] != nil {
		t.Fatalf("wrong metadata fields in PIC payload: %v", fields)
	}
}

func TestPICItemResultsRejectsInvalidRoundAndScopeOverrides(t *testing.T) {
	h := &Handler{service: service.New(nil, nil, "")}
	app := fiber.New()
	app.Get("/item-results", func(c *fiber.Ctx) error {
		c.Locals("claims", &auth.Claims{ProjectID: "own-project", SubjectCode: "MAT"})
		return h.picItemResults(c)
	})
	for _, tc := range []struct {
		query string
		code  int
	}{
		{"round=abc", 422},
		{"round=-1", 422},
		{"round=1.5", 422},
		{"round=9999999999999999999999999999999999999", 422},
		{"projectId=other", 403},
		{"subjectCode=ENG", 403},
	} {
		t.Run(tc.query, func(t *testing.T) {
			res, err := app.Test(httptest.NewRequest("GET", "/item-results?"+tc.query, nil))
			if err != nil {
				t.Fatal(err)
			}
			defer res.Body.Close()
			if res.StatusCode != tc.code {
				t.Fatalf("got%d want%d", res.StatusCode, tc.code)
			}
		})
	}
}
