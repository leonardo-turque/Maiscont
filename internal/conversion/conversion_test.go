package conversion

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jung-kurt/gofpdf"
)

func fixture(name string) string {
	return filepath.Join("..", "..", "testdata", "conversions", name)
}

func TestSpreadsheetToPDFXLSXSimple(t *testing.T) {
	out := filepath.Join(t.TempDir(), "simple.pdf")
	stats, warning, err := renderSpreadsheetPDF(fixture("sample-simple.xlsx"), out, SpreadsheetOptions{Orientation: "P"})
	if err != nil {
		t.Fatal(err)
	}
	assertFile(t, out)
	if stats.Rows < 3 || stats.Columns < 3 {
		t.Fatalf("stats too small: %+v", stats)
	}
	if warning == "" {
		t.Fatal("expected renderer warning")
	}
}

func TestSpreadsheetToPDFMultipleSheets(t *testing.T) {
	out := filepath.Join(t.TempDir(), "multi.pdf")
	stats, _, err := renderSpreadsheetPDF(fixture("sample-multiple-sheets.xlsx"), out, SpreadsheetOptions{})
	if err != nil {
		t.Fatal(err)
	}
	assertFile(t, out)
	if stats.Rows < 4 {
		t.Fatalf("expected rows from multiple sheets, got %+v", stats)
	}
}

func TestSpreadsheetToPDFCSV(t *testing.T) {
	out := filepath.Join(t.TempDir(), "csv.pdf")
	stats, _, err := renderSpreadsheetPDF(fixture("sample.csv"), out, SpreadsheetOptions{})
	if err != nil {
		t.Fatal(err)
	}
	assertFile(t, out)
	if stats.Columns != 4 {
		t.Fatalf("expected 4 columns, got %+v", stats)
	}
}

func TestSpreadsheetToPDFWideTable(t *testing.T) {
	out := filepath.Join(t.TempDir(), "wide.pdf")
	stats, _, err := renderSpreadsheetPDF(fixture("sample-wide-table.xlsx"), out, SpreadsheetOptions{})
	if err != nil {
		t.Fatal(err)
	}
	assertFile(t, out)
	if stats.Columns < 10 {
		t.Fatalf("expected wide table, got %+v", stats)
	}
}

func TestPDFTableToXLSX(t *testing.T) {
	requirePDFToText(t)
	out := filepath.Join(t.TempDir(), "table.xlsx")
	stats, warning, err := extractPDFTables(context.Background(), fixture("sample-table.pdf"), out, "xlsx")
	if err != nil {
		t.Fatal(err)
	}
	assertFile(t, out)
	if stats.Rows < 3 || stats.Columns < 3 {
		t.Fatalf("expected table stats, got %+v", stats)
	}
	if warning == "" {
		t.Fatal("expected extraction warning")
	}
}

func TestPDFTableToCSV(t *testing.T) {
	requirePDFToText(t)
	out := filepath.Join(t.TempDir(), "table.csv")
	stats, _, err := extractPDFTables(context.Background(), fixture("sample-table.pdf"), out, "csv")
	if err != nil {
		t.Fatal(err)
	}
	assertFileMin(t, out, 80)
	if stats.Rows < 3 {
		t.Fatalf("expected rows, got %+v", stats)
	}
}

func TestPDFScannedWarning(t *testing.T) {
	requirePDFToText(t)
	out := filepath.Join(t.TempDir(), "blank.xlsx")
	_, _, err := extractPDFTables(context.Background(), fixture("sample-scanned-warning.pdf"), out, "xlsx")
	if err == nil {
		t.Fatal("expected scanned/image warning")
	}
	if !strings.Contains(strings.ToLower(err.Error()), "escaneado") && !strings.Contains(strings.ToLower(err.Error()), "texto") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestPDFWithoutTableReturnsUsefulError(t *testing.T) {
	requirePDFToText(t)
	path := filepath.Join(t.TempDir(), "no-table.pdf")
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.AddPage()
	pdf.SetFont("Arial", "", 12)
	pdf.CellFormat(0, 8, "Documento sem tabela estruturada para extracao", "", 1, "L", false, 0, "")
	if err := pdf.OutputFileAndClose(path); err != nil {
		t.Fatal(err)
	}

	out := filepath.Join(t.TempDir(), "no-table.xlsx")
	_, _, err := extractPDFTables(context.Background(), path, out, "xlsx")
	if err == nil {
		t.Fatal("expected no table error")
	}
	if !strings.Contains(strings.ToLower(err.Error()), "tabela") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestInvalidSpreadsheetExtension(t *testing.T) {
	manager := NewManager(t.TempDir())
	_, err := manager.SpreadsheetToPDF(context.Background(), fixture("invalid.txt"), "invalid.txt", SpreadsheetOptions{})
	if err == nil {
		t.Fatal("expected invalid format error")
	}
}

func assertFile(t *testing.T, path string) {
	t.Helper()
	assertFileMin(t, path, 200)
}

func assertFileMin(t *testing.T, path string, minSize int64) {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Size() < minSize {
		t.Fatalf("file too small: %s size=%d", path, info.Size())
	}
}

func requirePDFToText(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("pdftotext"); err != nil {
		t.Skip("pdftotext not installed")
	}
}
