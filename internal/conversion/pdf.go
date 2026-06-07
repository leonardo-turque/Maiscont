package conversion

import (
	"context"
	"encoding/csv"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/xuri/excelize/v2"
)

func extractPDFTables(ctx context.Context, inputPath, outputPath, output string) (Stats, string, error) {
	text, err := extractPDFText(ctx, inputPath)
	if err != nil {
		return Stats{}, "", err
	}
	if len(strings.TrimSpace(text)) < 8 {
		return Stats{}, "", fmt.Errorf("o PDF não possui texto extraível; provavelmente é escaneado/imagem e precisa de OCR")
	}

	tables := parseTables(text)
	if len(tables) == 0 {
		return Stats{}, "", fmt.Errorf("não foi possível detectar uma tabela estruturada no PDF")
	}
	stats := statsFromTables(tables)
	maxCols := stats.Columns
	if maxCols < 2 {
		return Stats{}, "", fmt.Errorf("o PDF possui texto, mas não possui colunas suficientes para gerar planilha útil")
	}

	if output == "csv" {
		if err := writeCSV(outputPath, flattenTables(tables)); err != nil {
			return Stats{}, "", err
		}
	} else {
		if err := writeXLSXTables(outputPath, tables); err != nil {
			return Stats{}, "", err
		}
	}

	warning := "Extração baseada em texto e espaçamento do PDF. PDFs escaneados exigem OCR e tabelas muito complexas podem precisar de conferência manual."
	if len(tables) > 1 && output == "xlsx" {
		warning += " Foram criadas abas separadas para os blocos de tabela detectados."
	}
	return stats, warning, nil
}

func extractPDFText(ctx context.Context, inputPath string) (string, error) {
	if _, err := exec.LookPath("pdftotext"); err != nil {
		return "", fmt.Errorf("pdftotext não encontrado; instale poppler-utils")
	}
	cmd := exec.CommandContext(ctx, "pdftotext", "-layout", "-enc", "UTF-8", inputPath, "-")
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("falha ao extrair texto do PDF: %s", strings.TrimSpace(string(out)))
	}
	if !utf8.Valid(out) {
		return string(out), nil
	}
	return string(out), nil
}

func parseTables(text string) [][][]string {
	var tables [][][]string
	var current [][]string
	blankStreak := 0
	flush := func() {
		if len(current) >= 2 {
			tables = append(tables, normalizeRows(current))
		}
		current = nil
		blankStreak = 0
	}

	for _, raw := range strings.Split(strings.ReplaceAll(text, "\f", "\n\n"), "\n") {
		line := strings.TrimSpace(raw)
		if line == "" {
			blankStreak++
			if blankStreak >= 2 {
				flush()
			}
			continue
		}
		blankStreak = 0
		cols := parseLineColumns(line)
		if len(cols) < 2 {
			flush()
			continue
		}
		current = append(current, cols)
	}
	flush()
	return tables
}

func parseTableRows(text string) [][]string {
	return flattenTables(parseTables(text))
}

func parseLineColumns(line string) []string {
	splitter := regexp.MustCompile(`\s{2,}`)
	cols := splitter.Split(line, -1)
	if len(cols) == 1 {
		if !looksLikeDelimitedRow(line) {
			return []string{line}
		}
		cols = strings.Fields(line)
	}
	clean := make([]string, 0, len(cols))
	for _, col := range cols {
		col = strings.TrimSpace(col)
		if col != "" {
			clean = append(clean, col)
		}
	}
	return clean
}

func looksLikeDelimitedRow(line string) bool {
	if strings.ContainsAny(line, "\t;|") {
		return true
	}
	for _, r := range line {
		if r >= '0' && r <= '9' {
			return true
		}
	}
	return false
}

func normalizeRows(rows [][]string) [][]string {
	maxCols := 0
	for _, row := range rows {
		if len(row) > maxCols {
			maxCols = len(row)
		}
	}
	if maxCols == 0 {
		return rows
	}
	out := make([][]string, 0, len(rows))
	for _, row := range rows {
		cp := append([]string{}, row...)
		for len(cp) < maxCols {
			cp = append(cp, "")
		}
		out = append(out, cp)
	}
	return out
}

func writeCSV(path string, rows [][]string) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()
	writer := csv.NewWriter(file)
	defer writer.Flush()
	return writer.WriteAll(rows)
}

func writeXLSX(path string, rows [][]string) error {
	return writeXLSXTables(path, [][][]string{rows})
}

func writeXLSXTables(path string, tables [][][]string) error {
	f := excelize.NewFile()
	defer f.Close()
	headerStyle, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true, Color: "FFFFFF"},
		Fill: excelize.Fill{Type: "pattern", Color: []string{"1F2937"}, Pattern: 1},
	})

	firstSheet := f.GetSheetName(0)
	for tableIdx, rows := range tables {
		sheet := fmt.Sprintf("Tabela %d", tableIdx+1)
		if tableIdx == 0 {
			if firstSheet == "" {
				firstSheet = "Sheet1"
			}
			_ = f.SetSheetName(firstSheet, sheet)
		} else {
			_, _ = f.NewSheet(sheet)
		}
		for rowIdx, row := range rows {
			for colIdx, value := range row {
				cell, _ := excelize.CoordinatesToCellName(colIdx+1, rowIdx+1)
				_ = f.SetCellValue(sheet, cell, value)
				if rowIdx == 0 {
					_ = f.SetCellStyle(sheet, cell, cell, headerStyle)
				}
			}
		}
		for colIdx := 1; colIdx <= maxColumns(rows); colIdx++ {
			col, _ := excelize.ColumnNumberToName(colIdx)
			_ = f.SetColWidth(sheet, col, col, 18)
		}
		_ = f.SetPanes(sheet, &excelize.Panes{
			Freeze:      true,
			Split:       false,
			XSplit:      0,
			YSplit:      1,
			TopLeftCell: "A2",
			ActivePane:  "bottomLeft",
		})
	}
	return f.SaveAs(path)
}

func flattenTables(tables [][][]string) [][]string {
	var rows [][]string
	for tableIdx, table := range tables {
		if tableIdx > 0 {
			rows = append(rows, []string{})
		}
		rows = append(rows, table...)
	}
	return rows
}

func statsFromTables(tables [][][]string) Stats {
	stats := Stats{}
	for _, table := range tables {
		stats.Rows += len(table)
		for _, row := range table {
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

func maxColumns(rows [][]string) int {
	maxCols := 0
	for _, row := range rows {
		if len(row) > maxCols {
			maxCols = len(row)
		}
	}
	return maxCols
}
