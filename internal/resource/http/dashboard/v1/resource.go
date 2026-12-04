package v1

import (
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/jwtauth"

	"github.com/web-rabis/reader-workstation-api/internal/manager/auth"
	"github.com/web-rabis/reader-workstation-api/internal/manager/reader"
	"github.com/web-rabis/reader-workstation-api/internal/manager/visit"
)

// Resource - главный dashboard reader-workstation (решение пользователя,
// 2026-12-08): статистика по читателям (reader.IManager.DashboardStatistics)
// и визитам (visit.IManager.DashboardStatistics), отдельно от CRUD-ресурсов
// /api/v1/reader и /api/v1/visits - это чисто отчётный срез, не относящийся
// ни к одному из доменов целиком.
type Resource struct {
	path      string
	authMan   *auth.Manager
	readerMan reader.IManager
	visitMan  visit.IManager
}

func NewDashboardResource(basePath string, authMan *auth.Manager, readerMan reader.IManager, visitMan visit.IManager) *Resource {
	return &Resource{
		path:      basePath,
		authMan:   authMan,
		readerMan: readerMan,
		visitMan:  visitMan,
	}
}

func (res *Resource) Path() string {
	return res.path
}

func (res *Resource) Routes() chi.Router {
	r := chi.NewRouter()

	r.Group(func(r chi.Router) {
		r.Use(jwtauth.Verifier(res.authMan.JWTAuth()))
		r.Use(auth.NewUserAccessCtx(res.authMan.JWTKey()).ChiMiddleware)
		r.Get("/statistics", res.statistics)
	})

	return r
}
