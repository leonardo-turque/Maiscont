package conversion

import (
	"context"
	"encoding/csv"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/jung-kurt/gofpdf"
	"github.com/xuri/excelize/v2"
)

type Stats struct {
	Rows    int
	Columns int
	Preview [][]string
}

type sheetData struct {
	Name string
	Rows [][]string
}

func hasLibreOffice() bool {
	if _, err := exec.LookPath("libreoffice"); err == nil {
		return true
	}
	if _, err := exec.LookPath("soffice"); err == nil {
		return true
	}
	return false
}

func convertSpreadsheetWithLibreOffice(ctx context.Context, inputPath, outputPath string) (string, error) {
	bin := "libreoffice"
	if _, err := exec.LookPath(bin); err != nil {
		bin = "soffice"
	}
	tmpDir, err := os.MkdirTemp(filepath.Dir(outputPath), "lo-*")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(tmpDir)

	cmd := exec.CommandContext(ctx, bin, "--headless", "--nologo", "--nofirststartwizard", "--convert-to", "pdf", "--outdir", tmpDir, inputPath)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("LibreOffice falhou ao converter a planilha: %s", strings.TrimSpace(string(out)))
	}

	matches, _ := filepath.Glob(filepath.Join(tmpDir, "*.pdf"))
	if len(matches) == 0 {
		return "", fmt.Errorf("LibreOffice não gerou PDF")
	}
	sort.Strings(matches)
	if err := os.Rename(matches[0], outputPath); err != nil {
		data, readErr := os.ReadFile(matches[0])
		if readErr != nil {
			return "", err
		}
		if writeErr := os.WriteFile(outputPath, data, 0o644); writeErr != nil {
			return "", writeErr
		}
	}
	return "PDF gerado pelo LibreOffice headless para preservar melhor layout, abas e formatação.", nil
}

func renderSpreadsheetPDF(inputPath, outputPath string, opts SpreadsheetOptions) (Stats, string, error) {
	sheets, err := readSheets(inputPath)
	if err != nil {
		return Stats{}, "", err
	}
	if len(sheets) == 0 {
		return Stats{}, "", fmt.Errorf("a planilha não possui dados")
	}

	stats := statsFromSheets(sheets)

	orientation := strings.ToUpper(strings.TrimSpace(opts.Orientation))
	if orientation != "P" && orientation != "L" {
		if stats.Columns > 6 {
			orientation = "L"
		} else {
			orientation = "P"
		}
	}

	pdf := gofpdf.New(orientation, "mm", "A4", "")
	pdf.SetMargins(8, 10, 8)
	pdf.SetAutoPageBreak(true, 12)
	pdf.SetTitle("Conversão de planilha para PDF", false)
	pdf.SetCreator("MaisCont PRO", false)

	for sheetIndex, sheet := range sheets {
		if sheetIndex > 0 {
			pdf.AddPage()
		} else {
			pdf.AddPage()
		}
		renderSheet(pdf, sheet)
	}

	if err := pdf.OutputFileAndClose(outputPath); err != nil {
		return Stats{}, "", err
	}
	warning := "PDF gerado pelo renderizador interno. Para preservar 100% do layout original de planilhas complexas, use o container com LibreOffice disponível."
	return stats, warning, nil
}

func spreadsheetStats(path string) (Stats, error) {
	sheets, err := readSheets(path)
	if err != nil {
		return Stats{}, err
	}
	return statsFromSheets(sheets), nil
}

func statsFromSheets(sheets []sheetData) Stats {
	stats := Stats{}
	for _, sheet := range sheets {
		stats.Rows += len(sheet.Rows)
		for _, row := range sheet.Rows {
			if len(row) > stats.Columns {
				stats.Columns = len(row)
			}
			if len(stats.Preview) < 8 {
				cp := append([]string{}, row...)
				stats.Preview = append(stats.Preview, cp)
			}
		}
	}
	return stats
}

func readSheets(path string) ([]sheetData, error) {
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".csv":
		rows, err := readCSV(path)
		if err != nil {
			return nil, err
		}
		return []sheetData{{Name: "CSV", Rows: rows}}, nil
	case ".xlsx":
		f, err := excelize.OpenFile(path)
		if err != nil {
			return nil, err
		}
		defer f.Close()
		var sheets []sheetData
		for _, name := range f.GetSheetList() {
			rows, err := f.GetRows(name)
			if err != nil {
				return nil, err
			}
			if len(rows) == 0 {
				continue
			}
			sheets = append(sheets, sheetData{Name: name, Rows: rows})
		}
		return sheets, nil
	case ".xls", ".ods":
		return nil, fmt.Errorf("formato %s requer LibreOffice headless no ambiente de execução", ext)
	default:
		return nil, fmt.Errorf("formato inválido: envie .xlsx, .xls, .csv ou .ods")
	}
}

func readCSV(path string) ([][]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	text := string(data)
	sep := ','
	if strings.Count(firstLine(text), ";") > strings.Count(firstLine(text), ",") {
		sep = ';'
	}
	reader := csv.NewReader(strings.NewReader(text))
	reader.Comma = sep
	reader.FieldsPerRecord = -1
	reader.LazyQuotes = true
	return reader.ReadAll()
}

func renderSheet(pdf *gofpdf.Fpdf, sheet sheetData) {
	pageW, _ := pdf.GetPageSize()
	left, _, right, _ := pdf.GetMargins()
	usable := pageW - left - right
	maxCols := 1
	for _, row := range sheet.Rows {
		if len(row) > maxCols {
			maxCols = len(row)
		}
	}
	colW := usable / float64(maxCols)
	if colW < 16 {
		colW = 16
	}
	if colW > 48 {
		colW = 48
	}

	pdf.SetFont("Arial", "B", 13)
	pdf.CellFormat(0, 8, sanitizePDFText(sheet.Name), "", 1, "L", false, 0, "")
	pdf.SetFont("Arial", "", 7)

	headerRendered := false
	for rowIndex, row := range sheet.Rows {
		if rowIndex == 0 {
			pdf.SetFillColor(31, 41, 55)
			pdf.SetTextColor(255, 255, 255)
			pdf.SetFont("Arial", "B", 7)
			headerRendered = true
		} else if headerRendered {
			pdf.SetFillColor(255, 255, 255)
			pdf.SetTextColor(17, 24, 39)
			pdf.SetFont("Arial", "", 7)
		}
		for col := 0; col < maxCols; col++ {
			value := ""
			if col < len(row) {
				value = row[col]
			}
			align := "L"
			if _, err := strconv.ParseFloat(strings.ReplaceAll(strings.ReplaceAll(value, ".", ""), ",", "."), 64); err == nil && strings.TrimSpace(value) != "" {
				align = "R"
			}
			pdf.CellFormat(colW, 6, sanitizePDFText(truncate(value, 42)), "1", 0, align, rowIndex == 0, 0, "")
		}
		pdf.Ln(-1)
	}
}

func sanitizePDFText(value string) string {
	value = strings.ReplaceAll(value, "\n", " ")
	value = strings.ReplaceAll(value, "\r", " ")
	var b strings.Builder
	for _, r := range value {
		if r <= 255 {
			b.WriteRune(r)
		} else {
			b.WriteRune('?')
		}
	}
	return b.String()
}

func truncate(value string, limit int) string {
	r := []rune(strings.TrimSpace(value))
	if len(r) <= limit {
		return string(r)
	}
	if limit <= 1 {
		return string(r[:limit])
	}
	if limit <= 3 {
		return string(r[:limit])
	}
	return string(r[:limit-3]) + "..."
}

func firstLine(text string) string {
	if idx := strings.IndexByte(text, '\n'); idx >= 0 {
		return text[:idx]
	}
	return text
}
