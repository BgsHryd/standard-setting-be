package httpapi

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"standard-setting/backend/internal/auth"
	"standard-setting/backend/internal/domain"
	"standard-setting/backend/internal/service"
)

type passCurveStore struct{ service.Store }

func (passCurveStore) GetProject(context.Context, string) (domain.Project, error) {
	return domain.Project{
		Subjects: []domain.ProjectSubject{{Code: "MAT"}, {Code: "IPA"}},
		PassConversion: &domain.PassConversion{Percentages: map[string]map[string]float64{
			"MAT": {"62": 68},
			"IPA": {"62": 0},
		}},
	}, nil
}

func TestPassCurveScopeAndAggregate(t *testing.T) {
	h := &Handler{service: service.New(passCurveStore{}, nil, "")}
	for _, tc := range []struct {
		role   domain.Role
		path   string
		status int
	}{
		{domain.RolePanelist, "/projects/own/pass-curve?subjectCode=MAT", 200},
		{domain.RolePanelist, "/projects/own/pass-curve?subjectCode=IPA", 403},
		{domain.RolePICMapel, "/projects/other/pass-curve?subjectCode=MAT", 403},
		{domain.RoleUserMonitoring, "/projects/other/pass-curve?subjectCode=MAT", 403},
		{domain.RoleUserMonitoring, "/projects/own/pass-curve?subjectCode=MAT", 200},
		{domain.RoleAdmin, "/projects/other/pass-curve?subjectCode=MAT", 200},
	} {
		app := fiber.New()
		app.Get("/projects/:id/pass-curve", func(c *fiber.Ctx) error {
			c.Locals("claims", &auth.Claims{Role: tc.role, ProjectID: "own", SubjectCode: "MAT"})
			return h.projectPassCurve(c)
		})
		res, err := app.Test(httptest.NewRequest("GET", tc.path, nil))
		if err != nil {
			t.Fatal(err)
		}
		if res.StatusCode != tc.status {
			res.Body.Close()
			t.Fatalf("%s %s: got %d, want %d", tc.role, tc.path, res.StatusCode, tc.status)
		}
		if tc.status == 200 {
			var body struct {
				Data []domain.PassCurvePoint `json:"data"`
			}
			err = json.NewDecoder(res.Body).Decode(&body)
			if err != nil || len(body.Data) != 1 || body.Data[0].Score != 62 || body.Data[0].Below != 32 {
				t.Errorf("unexpected aggregate: %+v, %v", body, err)
			}
		}
		res.Body.Close()
	}
}
