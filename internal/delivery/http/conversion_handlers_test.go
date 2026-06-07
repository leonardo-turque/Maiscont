package http

import (
	"bytes"
	"mime/multipart"
	nethttp "net/http"
	"net/http/httptest"
	"testing"

	"maiscont/internal/config"
)

func TestConversionUploadRespectsSizeLimit(t *testing.T) {
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("file", "large.xlsx")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write(bytes.Repeat([]byte("x"), 2048)); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}

	handler := NewHandler(Dependencies{
		Config: config.Config{
			MaxUploadBytes:    256,
			ConversionTimeout: 0,
		},
	})
	req := httptest.NewRequest(nethttp.MethodPost, "/api/v1/conversions/spreadsheet-to-pdf", &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	rec := httptest.NewRecorder()

	handler.conversionSpreadsheetToPDF(rec, req)

	if rec.Code != nethttp.StatusBadRequest {
		t.Fatalf("expected %d, got %d: %s", nethttp.StatusBadRequest, rec.Code, rec.Body.String())
	}
}
