package httpapi

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"standard-setting/backend/internal/auth"
	"standard-setting/backend/internal/domain"
	"standard-setting/backend/internal/service"
)

type wrightHTTPStore struct {
	service.Store
	user    domain.User
	project domain.Project
	current *domain.WrightMap
}

func (st *wrightHTTPStore) FindByID(context.Context, string) (domain.User, error) {
	return st.user, nil
}
func (st *wrightHTTPStore) GetProject(context.Context, string) (domain.Project, error) {
	return st.project, nil
}
func (st *wrightHTTPStore) WithTransaction(ctx context.Context, run func(context.Context) error) error {
	return run(ctx)
}
func (st *wrightHTTPStore) SaveProject(_ context.Context, project domain.Project) error {
	st.project = project
	return nil
}
func (st *wrightHTTPStore) TouchProject(context.Context, string) error { return nil }
func (st *wrightHTTPStore) GetWrightMap(context.Context, string, string) (*domain.WrightMap, error) {
	return st.current, nil
}
func (st *wrightHTTPStore) ReplaceWrightMap(ctx context.Context, p, s string, expected int, v domain.WrightMap, check func(context.Context) error) (*domain.WrightMap, error) {
	if e := check(ctx); e != nil {
		return nil, e
	}
	current := 0
	if st.current != nil {
		current = st.current.Version
	}
	if expected != current {
		return nil, domain.ErrWrightMapConflict
	}
	v.Version = current + 1
	st.current = &v
	return st.current, nil
}
func TestWrightMapHTTP(t *testing.T) {
	admin := domain.User{ID: "admin", Role: domain.RoleAdminSuper, Active: true}
	st := &wrightHTTPStore{
		user: admin,
		project: domain.Project{ID: "p", Status: domain.ProjectActive,
			Subjects: []domain.ProjectSubject{{Code: "MAT", PICUserID: "pic", PanelistUserIDs: []string{"panel"}}}},
	}
	h := &Handler{service: service.New(st, nil, "")}
	app := fiber.New()
	routes := app.Group("", func(c *fiber.Ctx) error {
		c.Locals("claims", &auth.Claims{RegisteredClaims: jwt.RegisteredClaims{Subject: st.user.ID}, Role: st.user.Role})
		return c.Next()
	})
	h.registerWrightMapRoutes(routes)
	const display = "/pic/panelist-display"
	routes.Put(display, h.requireRoles(domain.RolePICMapel), h.setPanelistDisplay)
	request := func(method, path, body string, status int) map[string]any {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		res, e := app.Test(req)
		if e != nil {
			t.Fatal(e)
		}
		defer res.Body.Close()
		var result map[string]any
		if e = json.NewDecoder(res.Body).Decode(&result); e != nil {
			t.Fatal(e)
		}
		if res.StatusCode != status {
			t.Fatalf("%s %s status %d wanted %d: %+v", method, path, res.StatusCode, status, result)
		}
		return result
	}
	path := "/projects/p/wright-maps/MAT"
	if got := request("GET", path, "", 200); got["data"] != nil {
		t.Fatal(got)
	}
	request("PUT", path, `{"fileName":"map.txt","text":"literal <b>x</b>","version":0}`, 200)
	request("PUT", path, `{"fileName":"map.txt","text":"stale","version":0}`, 409)
	request("PUT", path, `{"fileName":"map.txt","text":"x","version":null}`, 422)
	request("PUT", path, `{"fileName":"map.exe","text":"x","version":1}`, 422)
	request("PUT", path, `{"fileName":"map.txt","text":"a\u0000b","version":1}`, 422)
	st.user = domain.User{ID: "panel", Role: domain.RolePanelist, Active: true, ProjectID: "p", SubjectCode: "MAT"}
	request("GET", path, "", 403)

	panelist := st.user
	pic := domain.User{ID: "pic", Role: domain.RolePICMapel, Active: true, ProjectID: "p", SubjectCode: "MAT"}
	st.user = pic
	hidden := request("PUT", display, `{"showKJ":true,"showMeasure":false,"showWrightMap":false,"projectVersion":0}`, 200)
	request("GET", path, "", 200)
	st.user = admin
	request("GET", path, "", 200)
	st.user = panelist
	request("GET", path, "", 403)
	if hidden["data"].(map[string]any)["showWrightMap"] != false {
		t.Fatal("PIC did not receive the persisted hidden setting")
	}

	st.user = pic
	request("PUT", display, `{"showKJ":false,"showMeasure":true,"projectVersion":1}`, 200)
	st.user = panelist
	request("GET", path, "", 403)

	st.user = pic
	shown := request("PUT", display, `{"showKJ":false,"showMeasure":true,"showWrightMap":true,"projectVersion":2}`, 200)
	if shown["data"].(map[string]any)["showWrightMap"] != true {
		t.Fatal("PIC did not receive the persisted visible setting")
	}
	st.user = panelist
	request("GET", path, "", 200)
	request("GET", "/projects/another/wright-maps/MAT", "", 403)
	request("GET", "/projects/p/wright-maps/BIN", "", 403)
	request("PUT", path, `{"fileName":"map.txt","text":"x","version":1}`, 403)
	st.user.Active = false
	request("GET", path, "", 403)
}
