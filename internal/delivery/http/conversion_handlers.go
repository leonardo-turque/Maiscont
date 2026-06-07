package http

import (
	"context"
	"fmt"
	"net/http"
	"path/filepath"
	"strings"

	"maiscont/internal/conversion"
	"maiscont/internal/repository"
	"maiscont/internal/shared"

	"github.com/go-chi/chi/v5"
)

func (h *Handler) conversionSpreadsheetToPDF(w http.ResponseWriter, r *http.Request) {
	if err := h.parseMultipart(w, r); err != nil {
		shared.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	files := r.MultipartForm.File["file"]
	if len(files) == 0 {
		shared.Error(w, http.StatusBadRequest, "envie uma planilha no campo file")
		return
	}
	uploadPath, cleanup, err := h.storage.SaveUpload(files[0])
	if err != nil {
		shared.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	defer cleanup()

	ctx, cancel := h.conversionContext(r)
	defer cancel()
	job, err := h.converter.SpreadsheetToPDF(ctx, uploadPath, files[0].Filename, conversion.SpreadsheetOptions{
		Orientation: strings.ToUpper(strings.TrimSpace(r.FormValue("orientation"))),
		FitToWidth:  r.FormValue("fitToWidth") != "false",
	})
	if err != nil {
		shared.JSON(w, http.StatusBadRequest, jobOrError(job, err.Error()))
		return
	}
	h.saveConversionMetadata(r, job)
	shared.JSON(w, http.StatusOK, job)
}

func (h *Handler) conversionPDFToSpreadsheet(w http.ResponseWriter, r *http.Request) {
	if err := h.parseMultipart(w, r); err != nil {
		shared.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	files := r.MultipartForm.File["file"]
	if len(files) == 0 {
		shared.Error(w, http.StatusBadRequest, "envie um PDF no campo file")
		return
	}
	uploadPath, cleanup, err := h.storage.SaveUpload(files[0])
	if err != nil {
		shared.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	defer cleanup()

	ctx, cancel := h.conversionContext(r)
	defer cancel()
	job, err := h.converter.PDFToSpreadsheet(ctx, uploadPath, files[0].Filename, conversion.PDFOptions{
		Output: strings.ToLower(strings.TrimSpace(r.FormValue("output"))),
	})
	if err != nil {
		shared.JSON(w, http.StatusBadRequest, jobOrError(job, err.Error()))
		return
	}
	h.saveConversionMetadata(r, job)
	shared.JSON(w, http.StatusOK, job)
}

func (h *Handler) conversionStatus(w http.ResponseWriter, r *http.Request) {
	job, ok := h.converter.Get(chi.URLParam(r, "id"))
	if !ok {
		shared.Error(w, http.StatusNotFound, "conversão não encontrada")
		return
	}
	shared.JSON(w, http.StatusOK, job)
}

func (h *Handler) conversionDownload(w http.ResponseWriter, r *http.Request) {
	file, info, contentType, err := h.converter.Open(chi.URLParam(r, "id"))
	if err != nil {
		shared.Error(w, http.StatusNotFound, err.Error())
		return
	}
	defer file.Close()
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, strings.ReplaceAll(info.Name(), `"`, "")))
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Content-Length", fmt.Sprintf("%d", info.Size()))
	http.ServeContent(w, r, info.Name(), info.ModTime(), file)
}

func (h *Handler) conversionContext(r *http.Request) (context.Context, context.CancelFunc) {
	if h.cfg.ConversionTimeout <= 0 {
		return context.WithCancel(r.Context())
	}
	return context.WithTimeout(r.Context(), h.cfg.ConversionTimeout)
}

func (h *Handler) saveConversionMetadata(r *http.Request, job *conversion.Job) {
	if job == nil || job.Status != conversion.StatusCompleted || h.storage == nil || h.files == nil {
		return
	}
	path := h.storage.OutputPath(job.Filename)
	size, _ := filepathAbsStat(path)
	kind := strings.TrimPrefix(filepath.Ext(job.Filename), ".")
	meta := repository.NewFileMetadata(job.Filename, kind, contentTypeByExtension(job.Filename), path, size)
	if err := h.files.Save(r.Context(), meta); err != nil {
		h.logger.Warn("failed to save conversion metadata", "file", job.Filename, "error", err)
	}
}

func jobOrError(job *conversion.Job, message string) any {
	if job == nil {
		return map[string]any{"error": message}
	}
	job.Message = message
	return job
}
