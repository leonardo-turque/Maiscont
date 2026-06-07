package http

import (
	"context"
	"errors"
	"fmt"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"maiscont/internal/database"
	"maiscont/internal/repository"
	"maiscont/internal/shared"
)

func (h *Handler) health(w http.ResponseWriter, r *http.Request) {
	shared.JSON(w, http.StatusOK, map[string]any{
		"status": "ok",
		"time":   time.Now().UTC().Format(time.RFC3339),
	})
}

func (h *Handler) ready(w http.ResponseWriter, r *http.Request) {
	if err := database.Ping(r.Context(), h.db); err != nil {
		shared.JSON(w, http.StatusServiceUnavailable, map[string]any{
			"status": "not_ready",
			"error":  err.Error(),
		})
		return
	}
	shared.JSON(w, http.StatusOK, map[string]any{"status": "ready"})
}

func (h *Handler) uploadExportador(w http.ResponseWriter, r *http.Request) {
	h.withSingleFile(w, r, "file", func(ctx context.Context, path string) (string, string, error) {
		return h.processor.GenerateContabilTXT(ctx, path)
	})
}

func (h *Handler) uploadPGDAS(w http.ResponseWriter, r *http.Request) {
	h.withManyFiles(w, r, "files", h.processor.GeneratePGDAS)
}

func (h *Handler) uploadPlano(w http.ResponseWriter, r *http.Request) {
	h.withManyFiles(w, r, "files", h.processor.GeneratePlanoContas)
}

func (h *Handler) uploadBalancete(w http.ResponseWriter, r *http.Request) {
	h.withManyFiles(w, r, "files", h.processor.GenerateBalancete)
}

func (h *Handler) uploadLayoutContas(w http.ResponseWriter, r *http.Request) {
	h.withSingleFile(w, r, "files", func(ctx context.Context, path string) (string, string, error) {
		return h.processor.GenerateLayoutContasPDF(ctx, path)
	})
}

func (h *Handler) uploadFolha(w http.ResponseWriter, r *http.Request) {
	h.withManyFiles(w, r, "files", h.processor.GenerateFolha)
}

func (h *Handler) withSingleFile(w http.ResponseWriter, r *http.Request, field string, process func(context.Context, string) (string, string, error)) {
	if err := h.parseMultipart(w, r); err != nil {
		shared.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	var fileHeader *multipart.FileHeader
	if field == "files" {
		files := r.MultipartForm.File[field]
		if len(files) > 0 {
			fileHeader = files[0]
		}
	} else {
		files := r.MultipartForm.File[field]
		if len(files) > 0 {
			fileHeader = files[0]
		}
	}
	if fileHeader == nil {
		shared.Error(w, http.StatusBadRequest, "nenhum arquivo enviado")
		return
	}
	path, cleanup, err := h.storage.SaveUpload(fileHeader)
	if err != nil {
		shared.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	defer cleanup()

	filename, contentType, err := process(r.Context(), path)
	if err != nil {
		shared.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	h.saveMetadata(r.Context(), filename, contentType)
	shared.JSON(w, http.StatusOK, map[string]any{"success": true, "filename": filename})
}

func (h *Handler) withManyFiles(w http.ResponseWriter, r *http.Request, field string, process func(context.Context, []string) (string, string, error)) {
	if err := h.parseMultipart(w, r); err != nil {
		shared.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	files := r.MultipartForm.File[field]
	if len(files) == 0 {
		shared.Error(w, http.StatusBadRequest, "nenhum arquivo enviado")
		return
	}
	paths := make([]string, 0, len(files))
	cleanups := make([]func(), 0, len(files))
	for _, fileHeader := range files {
		path, cleanup, err := h.storage.SaveUpload(fileHeader)
		if err != nil {
			for _, fn := range cleanups {
				fn()
			}
			shared.Error(w, http.StatusBadRequest, err.Error())
			return
		}
		paths = append(paths, path)
		cleanups = append(cleanups, cleanup)
	}
	defer func() {
		for _, fn := range cleanups {
			fn()
		}
	}()

	filename, contentType, err := process(r.Context(), paths)
	if err != nil {
		shared.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	h.saveMetadata(r.Context(), filename, contentType)
	shared.JSON(w, http.StatusOK, map[string]any{"success": true, "filename": filename})
}

func (h *Handler) parseMultipart(w http.ResponseWriter, r *http.Request) error {
	r.Body = http.MaxBytesReader(w, r.Body, h.cfg.MaxUploadBytes)
	if err := r.ParseMultipartForm(h.cfg.MaxUploadBytes); err != nil {
		if errors.Is(err, multipart.ErrMessageTooLarge) {
			return fmt.Errorf("arquivo acima do limite de upload")
		}
		return err
	}
	return nil
}

func (h *Handler) saveMetadata(ctx context.Context, filename, contentType string) {
	path := h.storage.OutputPath(filename)
	size := int64(0)
	if info, err := filepathAbsStat(path); err == nil {
		size = info
	}
	kind := strings.TrimPrefix(filepath.Ext(filename), ".")
	if err := h.files.Save(ctx, repository.NewFileMetadata(filename, kind, contentType, path, size)); err != nil {
		h.logger.Warn("failed to save file metadata", "file", filename, "error", err)
	}
}

func (h *Handler) listFiles(w http.ResponseWriter, r *http.Request) {
	local, err := h.storage.ListOutputs()
	if err != nil {
		shared.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	shared.JSON(w, http.StatusOK, local)
}

func (h *Handler) downloadFile(w http.ResponseWriter, r *http.Request) {
	filename := filenameParam(r)
	file, info, err := h.storage.OpenOutput(filename)
	if err != nil {
		shared.Error(w, http.StatusNotFound, "arquivo não encontrado")
		return
	}
	defer file.Close()
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, strings.ReplaceAll(info.Name(), `"`, "")))
	w.Header().Set("Content-Type", contentTypeByExtension(info.Name()))
	w.Header().Set("Content-Length", fmt.Sprintf("%d", info.Size()))
	http.ServeContent(w, r, info.Name(), info.ModTime(), file)
}

func contentTypeByExtension(name string) string {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".xlsx":
		return "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
	case ".pdf":
		return "application/pdf"
	case ".txt":
		return "text/plain; charset=windows-1252"
	case ".csv":
		return "text/csv; charset=utf-8"
	default:
		return "application/octet-stream"
	}
}

func filepathAbsStat(path string) (int64, error) {
	info, err := os.Stat(path)
	if err != nil {
		return 0, err
	}
	return info.Size(), nil
}
