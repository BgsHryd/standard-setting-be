package httpapi

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	"standard-setting/backend/internal/domain"
)

func (h *Handler) projectPassCurve(c *fiber.Ctx) error {
	if err := h.requireService(c); err != nil {
		return err
	}
	claims := getClaims(c)
	projectID, subjectCode := c.Params("id"), strings.TrimSpace(c.Query("subjectCode"))
	switch claims.Role {
	case domain.RoleAdminSuper, domain.RoleAdmin:
	case domain.RoleUserMonitoring:
		if claims.ProjectID != projectID {
			return errorResponse(c, 403, "proyek di luar penugasan")
		}
	case domain.RolePICMapel, domain.RolePanelist:
		if claims.ProjectID != projectID || claims.SubjectCode != subjectCode {
			return errorResponse(c, 403, "proyek atau mapel di luar penugasan")
		}
	default:
		return errorResponse(c, 403, "akses ditolak")
	}
	points, err := h.service.ProjectPassCurve(c.UserContext(), projectID, subjectCode)
	if err != nil {
		return coreError(c, err, 404)
	}
	return success(c, points)
}
