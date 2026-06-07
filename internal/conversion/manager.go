package conversion

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const (
	StatusProcessing = "processing"
	StatusCompleted  = "completed"
	StatusFailed     = "failed"
)

type Job struct {
	ID          string     `json:"id"`
	Type        string     `json:"type"`
	Status      string     `json:"status"`
	Filename    string     `json:"filename,omitempty"`
	DownloadURL string     `json:"downloadUrl,omitempty"`
	Message     string     `json:"message,omitempty"`
	Warning     string     `json:"warning,omitempty"`
	Rows        int        `json:"rows,omitempty"`
	Columns     int        `json:"columns,omitempty"`
	Preview     [][]string `json:"preview,omitempty"`
	CreatedAt   time.Time  `json:"createdAt"`
	CompletedAt time.Time  `json:"completedAt,omitempty"`
	path        string
	contentType string
}

type SpreadsheetOptions struct {
	Orientation string
	FitToWidth  bool
}

type PDFOptions struct {
	Output string
}

type Manager struct {
	outputDir string
	mu        sync.RWMutex
	jobs      map[string]*Job
}

func NewManager(outputDir string) *Manager {
	_ = os.MkdirAll(outputDir, 0o755)
	return &Manager{
		outputDir: outputDir,
		jobs:      map[string]*Job{},
	}
}

func (m *Manager) SpreadsheetToPDF(ctx context.Context, inputPath, originalName string, opts SpreadsheetOptions) (*Job, error) {
	ext := strings.ToLower(filepath.Ext(originalName))
	if !containsExt(ext, []string{".xlsx", ".xls", ".csv", ".ods"}) {
		return nil, fmt.Errorf("formato inválido: envie .xlsx, .xls, .csv ou .ods")
	}

	job := m.newJob("spreadsheet-to-pdf")
	job.Filename = fmt.Sprintf("Conversao_Planilha_%s.pdf", time.Now().Format("20060102_150405"))
	job.path = filepath.Join(m.outputDir, job.Filename)
	job.contentType = "application/pdf"
	m.save(job)

	var stats Stats
	var warning string
	var err error

	if preStats, readErr := spreadsheetStats(inputPath); readErr == nil {
		stats = preStats
	}

	if hasLibreOffice() {
		warning, err = convertSpreadsheetWithLibreOffice(ctx, inputPath, job.path)
		if err != nil && ext != ".xls" && ext != ".ods" {
			fallbackStats, fallbackWarning, fallbackErr := renderSpreadsheetPDF(inputPath, job.path, opts)
			if fallbackErr == nil {
				stats = fallbackStats
				warning = fmt.Sprintf("%s Renderizador interno usado porque o LibreOffice retornou erro: %s", fallbackWarning, err.Error())
				err = nil
			}
		}
	} else {
		stats, warning, err = renderSpreadsheetPDF(inputPath, job.path, opts)
	}

	if err != nil {
		m.fail(job, err.Error())
		return job, err
	}
	if stats.Rows > 0 {
		job.Rows = stats.Rows
		job.Columns = stats.Columns
		job.Preview = stats.Preview
	}
	job.Warning = warning
	m.complete(job)
	return job, nil
}

func (m *Manager) PDFToSpreadsheet(ctx context.Context, inputPath, originalName string, opts PDFOptions) (*Job, error) {
	ext := strings.ToLower(filepath.Ext(originalName))
	if ext != ".pdf" {
		return nil, fmt.Errorf("formato inválido: envie um PDF")
	}
	output := strings.ToLower(strings.TrimSpace(opts.Output))
	if output == "" {
		output = "xlsx"
	}
	if output != "xlsx" && output != "csv" {
		return nil, fmt.Errorf("saída inválida: use xlsx ou csv")
	}

	job := m.newJob("pdf-to-spreadsheet")
	if output == "csv" {
		job.Filename = fmt.Sprintf("Conversao_PDF_%s.csv", time.Now().Format("20060102_150405"))
		job.contentType = "text/csv; charset=utf-8"
	} else {
		job.Filename = fmt.Sprintf("Conversao_PDF_%s.xlsx", time.Now().Format("20060102_150405"))
		job.contentType = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
	}
	job.path = filepath.Join(m.outputDir, job.Filename)
	m.save(job)

	stats, warning, err := extractPDFTables(ctx, inputPath, job.path, output)
	if err != nil {
		m.fail(job, err.Error())
		return job, err
	}
	job.Rows = stats.Rows
	job.Columns = stats.Columns
	job.Preview = stats.Preview
	job.Warning = warning
	m.complete(job)
	return job, nil
}

func (m *Manager) Get(id string) (*Job, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	job, ok := m.jobs[id]
	if !ok {
		return nil, false
	}
	copy := *job
	return &copy, true
}

func (m *Manager) Open(id string) (*os.File, os.FileInfo, string, error) {
	m.mu.RLock()
	job, ok := m.jobs[id]
	m.mu.RUnlock()
	if !ok {
		return nil, nil, "", errors.New("conversão não encontrada")
	}
	if job.Status != StatusCompleted {
		return nil, nil, "", errors.New("conversão ainda não concluída")
	}
	file, err := os.Open(job.path)
	if err != nil {
		return nil, nil, "", err
	}
	info, err := file.Stat()
	if err != nil {
		_ = file.Close()
		return nil, nil, "", err
	}
	return file, info, job.contentType, nil
}

func (m *Manager) newJob(kind string) *Job {
	id := randomID()
	return &Job{
		ID:        id,
		Type:      kind,
		Status:    StatusProcessing,
		CreatedAt: time.Now(),
	}
}

func (m *Manager) save(job *Job) {
	m.mu.Lock()
	defer m.mu.Unlock()
	job.DownloadURL = "/api/v1/conversions/" + job.ID + "/download"
	m.jobs[job.ID] = job
}

func (m *Manager) complete(job *Job) {
	m.mu.Lock()
	defer m.mu.Unlock()
	job.Status = StatusCompleted
	job.CompletedAt = time.Now()
	job.DownloadURL = "/api/v1/conversions/" + job.ID + "/download"
}

func (m *Manager) fail(job *Job, message string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	job.Status = StatusFailed
	job.Message = message
	job.CompletedAt = time.Now()
}

func randomID() string {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(b[:])
}

func containsExt(ext string, allowed []string) bool {
	for _, item := range allowed {
		if ext == item {
			return true
		}
	}
	return false
}
