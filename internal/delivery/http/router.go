package http

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"

	appmiddleware "maiscont/internal/middleware"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
)

func (h *Handler) Routes() http.Handler {
	r := chi.NewRouter()
	r.Use(chimiddleware.RequestID)
	r.Use(chimiddleware.RealIP)
	r.Use(chimiddleware.Recoverer)
	r.Use(appmiddleware.SecurityHeaders)
	r.Use(appmiddleware.CORS(h.cfg.CORSAllowedOrigins))

	r.Get("/health", h.health)
	r.Get("/ready", h.ready)

	r.Route("/api/v1", func(api chi.Router) {
		api.Get("/files", h.listFiles)
		api.Get("/files/{filename}/download", h.downloadFile)
		api.Post("/exportador/upload", h.uploadExportador)
		api.Post("/pgdas/upload", h.uploadPGDAS)
		api.Post("/plano-contas/upload", h.uploadPlano)
		api.Post("/balancete/upload", h.uploadBalancete)
		api.Post("/layout-contas/upload", h.uploadLayoutContas)
		api.Post("/folha/upload", h.uploadFolha)
	})

	// Compatibility routes preserved from the Flask app.
	r.Get("/list-files", h.listFiles)
	r.Get("/download/{filename}", h.downloadFile)
	r.Post("/upload-exportador", h.uploadExportador)
	r.Post("/upload", h.uploadPGDAS)
	r.Post("/upload-plano", h.uploadPlano)
	r.Post("/upload-balancete", h.uploadBalancete)
	r.Post("/upload-layout-contas", h.uploadLayoutContas)
	r.Post("/upload-folha", h.uploadFolha)

	r.Handle("/assets/*", http.StripPrefix("/assets/", http.FileServer(http.Dir(filepath.Join(h.cfg.FrontendDir, "assets")))))
	r.NotFound(h.frontend)
	r.Get("/", h.frontend)
	r.Get("/pgdas", h.frontend)
	r.Get("/balancete", h.frontend)
	r.Get("/plano-contas", h.frontend)
	r.Get("/layout-contas", h.frontend)
	r.Get("/folha", h.frontend)
	r.Get("/exportador", h.frontend)
	return r
}

func (h *Handler) frontend(w http.ResponseWriter, r *http.Request) {
	path := filepath.Join(h.cfg.FrontendDir, "index.html")
	if _, err := os.Stat(path); err != nil {
		http.Error(w, "frontend not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	http.ServeFile(w, r, path)
}

func filenameParam(r *http.Request) string {
	return strings.TrimSpace(chi.URLParam(r, "filename"))
}
