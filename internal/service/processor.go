package service

import (
	"bytes"
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/jung-kurt/gofpdf"
	"github.com/xuri/excelize/v2"
	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

type Processor struct {
	OutputDir string
}

func NewProcessor(outputDir string) *Processor {
	return &Processor{OutputDir: outputDir}
}

func (p *Processor) GenerateContabilTXT(ctx context.Context, path string) (string, string, error) {
	headerRow := findHeaderRow(path)
	rows, err := readTable(path, headerRow)
	if err != nil {
		return "", "", fmt.Errorf("erro leitura: %w", err)
	}
	if len(rows) == 0 {
		return "", "", errors.New("arquivo sem linhas válidas")
	}

	synonyms := map[string][]string{
		"CODIGO":      {"CONTAANALITICA", "CODIGODACONTA", "CONTA", "CODIGO"},
		"REDUZIDO":    {"CODIGOREDUZIDO", "REDUZIDO", "RED"},
		"DESCRICAO":   {"DESCRICAOCONTA", "DESCRICAO", "NOME", "HISTORICO", "NOMEDACONTA"},
		"GRAU":        {"NIVEL", "GRAU", "CLASSIFICACAO"},
		"REFERENCIAL": {"PLANOREFERENCIAL", "REFERENCIAL", "REF"},
		"ANS":         {"PLANOANS", "ANS"},
		"CNPJ":        {"CNPJ", "CPF", "CNPJCPFCLIENTEFORNECEDOR"},
	}
	layout := []struct {
		key  string
		size int
		kind string
		maps string
	}{
		{"ESPACO_FIXO_1", 5, "ALFANUMERICO", ""},
		{"CODIGO", 36, "ALFANUMERICO", "CODIGO"},
		{"REDUZIDO", 10, "ALFANUMERICO", "REDUZIDO"},
		{"DESCRICAO", 40, "ALFANUMERICO", "DESCRICAO"},
		{"GRAU", 2, "NUMERICO", "GRAU"},
		{"ESPACO_FIXO_2", 2, "ALFANUMERICO", ""},
		{"REFERENCIAL", 40, "ALFANUMERICO", "REFERENCIAL"},
		{"ANS", 18, "ALFANUMERICO", "ANS"},
		{"CNPJ", 18, "ALFANUMERICO", "CNPJ"},
	}

	headers := rows[0].Headers
	normalizedCols := map[string]string{}
	for _, header := range headers {
		normalizedCols[normalizeHeader(header)] = header
	}

	var lines []string
	for _, row := range rows {
		if row.empty() {
			continue
		}
		var b strings.Builder
		for _, field := range layout {
			value := ""
			if field.maps != "" {
				for _, possible := range synonyms[field.maps] {
					if col, ok := normalizedCols[possible]; ok {
						value = row.Values[col]
						break
					}
				}
			}
			b.WriteString(formatFieldStrict(value, field.kind, field.size))
		}
		lines = append(lines, b.String())
	}
	if len(lines) == 0 {
		return "", "", errors.New("nenhum registro exportável encontrado")
	}
	filename := fmt.Sprintf("PLANO_EXPORTADO_%s.txt", time.Now().Format("150405"))
	outPath := filepath.Join(p.OutputDir, filename)
	content := strings.Join(lines, "\r\n")
	encoded, err := encodeWindows1252(content)
	if err != nil {
		return "", "", err
	}
	return filename, "text/plain; charset=windows-1252", os.WriteFile(outPath, encoded, 0o644)
}

func (p *Processor) GeneratePGDAS(ctx context.Context, paths []string) (string, string, error) {
	columns := []string{"Nome Empresarial", "CNPJ", "Período", "Arquivo", "Nº", "Tipo", "Descrição", "Valor"}
	var rows [][]any
	for _, path := range paths {
		extracted, err := extractRowsPGDAS(ctx, path)
		if err != nil {
			return "", "", err
		}
		rows = append(rows, extracted...)
	}
	if len(rows) == 0 {
		return "", "", errors.New("erro PGDAS ou nenhum dado encontrado")
	}
	filename := fmt.Sprintf("Relatorio_PGDAS_%s.xlsx", time.Now().Format("150405"))
	return filename, excelContentType, writeXLSX(filepath.Join(p.OutputDir, filename), "Dados", columns, rows, "#0EA5E9", true)
}

func (p *Processor) GeneratePlanoContas(ctx context.Context, paths []string) (string, string, error) {
	columns := []string{"NIVEL", "CONTA ANALITICA", "DESCRIÇÃO CONTA"}
	var rows [][]any
	for _, path := range paths {
		extracted, err := extractPlanoContas(ctx, path)
		if err != nil {
			return "", "", err
		}
		rows = append(rows, extracted...)
	}
	if len(rows) == 0 {
		return "", "", errors.New("erro Plano de Contas: nenhum dado extraído")
	}
	filename := fmt.Sprintf("Plano_Contas_%s.xlsx", time.Now().Format("150405"))
	return filename, excelContentType, writeXLSX(filepath.Join(p.OutputDir, filename), "Dados", columns, rows, "#22C55E", false)
}

func (p *Processor) GenerateBalancete(ctx context.Context, paths []string) (string, string, error) {
	columns := []string{"COD_EMPRESA", "CNPJ", "PERIODO", "CONTA_ANALITICA", "CONTA_REDUZIDA", "DESCRIÇÃO", "SALDO_ANTERIOR", "D/C_ANT", "DEBITO", "CREDITO", "SALDO_FINAL", "D/C_FINAL"}
	var rows [][]any
	for _, path := range paths {
		extracted, err := extractBalancete(ctx, path)
		if err != nil {
			return "", "", err
		}
		rows = append(rows, extracted...)
	}
	if len(rows) == 0 {
		return "", "", errors.New("não foi possível extrair dados válidos")
	}
	filename := fmt.Sprintf("Balancete_Consolidado_%s.xlsx", time.Now().Format("150405"))
	return filename, excelContentType, writeXLSX(filepath.Join(p.OutputDir, filename), "Dados", columns, rows, "#A855F7", true)
}

func (p *Processor) GenerateLayoutContasPDF(ctx context.Context, path string) (string, string, error) {
	rows, err := readRawRows(path)
	if err != nil {
		return "", "", err
	}
	if len(rows) == 0 {
		return "", "", errors.New("arquivo vazio")
	}

	company := "RELATÓRIO IMPORTADO"
	for i := 0; i < min(5, len(rows)); i++ {
		joined := strings.TrimSpace(strings.Join(rows[i], " "))
		upper := strings.ToUpper(joined)
		if len(joined) > 5 && !strings.Contains(upper, "FOLHA") && !strings.Contains(upper, "PÁGINA") && !strings.Contains(upper, "DATA") {
			company = trimRunes(joined, 50)
			break
		}
	}

	colConta, colDesc, colNivel, startRow := -1, -1, -1, 0
	for i := 0; i < min(30, len(rows)); i++ {
		hasConta, hasDesc := false, false
		for _, value := range rows[i] {
			upper := strings.ToUpper(value)
			if strings.Contains(upper, "CONTA") || strings.Contains(upper, "CODIGO") || strings.Contains(upper, "CÓDIGO") || strings.Contains(upper, "CLASSIFICA") {
				hasConta = true
			}
			if strings.Contains(upper, "DESCRI") || strings.Contains(upper, "NOME") || strings.Contains(upper, "HISTORICO") {
				hasDesc = true
			}
		}
		if hasConta && hasDesc {
			startRow = i + 1
			for idx, value := range rows[i] {
				upper := strings.ToUpper(value)
				if colConta == -1 && (strings.Contains(upper, "CONTA") || strings.Contains(upper, "CODIGO") || strings.Contains(upper, "CÓDIGO") || strings.Contains(upper, "CLASSIFICA")) {
					colConta = idx
				} else if colDesc == -1 && (strings.Contains(upper, "DESCRI") || strings.Contains(upper, "NOME") || strings.Contains(upper, "HISTORICO")) {
					colDesc = idx
				} else if colNivel == -1 && (strings.Contains(upper, "NIVEL") || strings.Contains(upper, "GRAU")) {
					colNivel = idx
				}
			}
			break
		}
	}
	if colConta == -1 || colDesc == -1 {
		return "", "", errors.New("colunas não identificadas")
	}

	filename := fmt.Sprintf("Relatorio_Plano_%s.pdf", time.Now().Format("150405"))
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.SetMargins(10, 12, 10)
	pdf.SetAutoPageBreak(true, 15)
	pdf.SetHeaderFunc(func() {
		pdf.SetFont("Arial", "B", 12)
		pdf.CellFormat(0, 10, "RELATÓRIO DE PLANO DE CONTAS", "", 1, "C", false, 0, "")
		pdf.Ln(3)
		pdf.SetFont("Arial", "B", 9)
		pdf.SetFillColor(240, 240, 240)
		pdf.CellFormat(15, 8, "Nível", "1", 0, "C", true, 0, "")
		pdf.CellFormat(40, 8, "Conta Analítica", "1", 0, "L", true, 0, "")
		pdf.CellFormat(20, 8, "Reduz.", "1", 0, "C", true, 0, "")
		pdf.CellFormat(0, 8, "Descrição", "1", 1, "L", true, 0, "")
	})
	pdf.SetFooterFunc(func() {
		pdf.SetY(-15)
		pdf.SetFont("Arial", "I", 8)
		pdf.CellFormat(0, 10, fmt.Sprintf("Página %d", pdf.PageNo()), "", 0, "C", false, 0, "")
	})
	pdf.AddPage()
	pdf.SetFont("Arial", "", 10)
	pdf.CellFormat(0, 5, "Empresa: "+toLatin1(company), "", 1, "L", false, 0, "")
	pdf.Ln(4)
	pdf.SetFont("Arial", "", 8)

	for i := startRow; i < len(rows); i++ {
		conta := getCell(rows[i], colConta)
		desc := getCell(rows[i], colDesc)
		if strings.TrimSpace(conta) == "" || strings.Contains(strings.ToLower(conta), "nan") {
			continue
		}
		upperConta := strings.ToUpper(conta)
		if strings.Contains(upperConta, "CONTA") || strings.Contains(upperConta, "CODIGO") {
			continue
		}
		nivel := "1"
		if colNivel != -1 {
			if parsed := parseIntString(getCell(rows[i], colNivel)); parsed > 0 {
				nivel = strconv.Itoa(parsed)
			}
		} else {
			nivel = strconv.Itoa(strings.Count(conta, ".") + 1)
		}
		indent := 0
		if parsed, err := strconv.Atoi(nivel); err == nil {
			indent = max(0, parsed-1) * 2
		}
		desc = strings.Repeat(">", indent) + " " + desc
		pdf.CellFormat(15, 6, trimRunes(nivel, 5), "1", 0, "C", false, 0, "")
		pdf.CellFormat(40, 6, toLatin1(trimRunes(conta, 25)), "1", 0, "L", false, 0, "")
		pdf.CellFormat(20, 6, "", "1", 0, "C", false, 0, "")
		pdf.CellFormat(0, 6, toLatin1(trimRunes(desc, 65)), "1", 1, "L", false, 0, "")
	}
	return filename, "application/pdf", pdf.OutputFileAndClose(filepath.Join(p.OutputDir, filename))
}

func (p *Processor) GenerateFolha(ctx context.Context, paths []string) (string, string, error) {
	columns := []string{"ARQUIVO", "CNPJ", "NOME_EMPRESA", "SETOR", "PERIODO", "TIPO_SUGERIDO", "CODIGO", "EVENTO", "REFERENCIA", "VALOR"}
	var rows [][]any
	for _, path := range paths {
		ext := strings.ToLower(filepath.Ext(path))
		var extracted [][]any
		var err error
		if ext == ".pdf" {
			extracted, err = extractFolhaPDF(ctx, path)
		} else if ext == ".csv" || ext == ".xlsx" || ext == ".xls" {
			extracted, err = extractFolhaTable(path)
		}
		if err != nil {
			return "", "", err
		}
		rows = append(rows, extracted...)
	}
	if len(rows) == 0 {
		return "", "", errors.New("nenhum dado de Folha encontrado")
	}
	filename := fmt.Sprintf("Relatorio_Folha_%s.xlsx", time.Now().Format("150405"))
	return filename, excelContentType, writeXLSX(filepath.Join(p.OutputDir, filename), "Dados", columns, rows, "#4F46E5", true)
}

const excelContentType = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"

type tableRow struct {
	Headers []string
	Values  map[string]string
}

func (r tableRow) empty() bool {
	for _, value := range r.Values {
		if strings.TrimSpace(value) != "" {
			return false
		}
	}
	return true
}

func findHeaderRow(path string) int {
	rows, err := readRawRows(path)
	if err != nil {
		return 0
	}
	for i := 0; i < min(20, len(rows)); i++ {
		row := strings.ToUpper(strings.Join(rows[i], " "))
		if (strings.Contains(row, "CONTA") && strings.Contains(row, "DESCRI")) || (strings.Contains(row, "CONTA") && strings.Contains(row, "NIVEL")) {
			return i
		}
	}
	return 0
}

func readTable(path string, headerRow int) ([]tableRow, error) {
	raw, err := readRawRows(path)
	if err != nil {
		return nil, err
	}
	if len(raw) <= headerRow {
		return nil, nil
	}
	headers := make([]string, len(raw[headerRow]))
	for i, header := range raw[headerRow] {
		headers[i] = strings.TrimSpace(header)
		if headers[i] == "" {
			headers[i] = fmt.Sprintf("COL_%d", i+1)
		}
	}
	rows := make([]tableRow, 0, len(raw)-headerRow-1)
	for _, rawRow := range raw[headerRow+1:] {
		values := map[string]string{}
		for i, header := range headers {
			values[header] = getCell(rawRow, i)
		}
		rows = append(rows, tableRow{Headers: headers, Values: values})
	}
	return rows, nil
}

func readRawRows(path string) ([][]string, error) {
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".xlsx":
		f, err := excelize.OpenFile(path)
		if err != nil {
			return nil, err
		}
		defer f.Close()
		sheets := f.GetSheetList()
		if len(sheets) == 0 {
			return nil, nil
		}
		return f.GetRows(sheets[0])
	case ".csv", ".txt":
		return readCSVAuto(path)
	case ".xls":
		return nil, errors.New("arquivos .xls antigos não são suportados no backend Go; salve como .xlsx ou .csv")
	default:
		return nil, fmt.Errorf("extensão não suportada: %s", ext)
	}
}

func readCSVAuto(path string) ([][]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	text := decodeMaybeLatin1(data)
	sep := detectSeparator(text)
	reader := csv.NewReader(strings.NewReader(text))
	reader.Comma = sep
	reader.FieldsPerRecord = -1
	reader.LazyQuotes = true
	return reader.ReadAll()
}

func decodeMaybeLatin1(data []byte) string {
	if utf8.Valid(data) {
		return string(data)
	}
	runes := make([]rune, len(data))
	for i, b := range data {
		runes[i] = rune(b)
	}
	return string(runes)
}

func detectSeparator(text string) rune {
	sample := text
	if idx := strings.IndexByte(text, '\n'); idx > -1 {
		sample = text[:idx]
	}
	candidates := []rune{';', ',', '\t', '|'}
	best := ','
	bestCount := -1
	for _, candidate := range candidates {
		count := strings.Count(sample, string(candidate))
		if count > bestCount {
			best = candidate
			bestCount = count
		}
	}
	return best
}

func extractPDFText(ctx context.Context, path string, layout bool) (string, error) {
	args := []string{"-enc", "UTF-8"}
	if layout {
		args = append(args, "-layout")
	}
	args = append(args, path, "-")
	cmd := exec.CommandContext(ctx, "pdftotext", args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		if errors.Is(err, exec.ErrNotFound) {
			return "", errors.New("pdftotext não encontrado; instale poppler-utils no sistema")
		}
		return "", fmt.Errorf("falha ao ler PDF: %s", strings.TrimSpace(stderr.String()))
	}
	return string(out), nil
}

func extractRowsPGDAS(ctx context.Context, path string) ([][]any, error) {
	text, err := extractPDFText(ctx, path, false)
	if err != nil {
		return nil, err
	}
	textLinear := regexp.MustCompile(`\n+`).ReplaceAllString(text, "\n")
	info := map[string]string{
		"Nome Empresarial": "Não encontrado",
		"CNPJ":             "Não encontrado",
		"Período":          "Não encontrado",
		"Arquivo":          filepath.Base(path),
	}
	if m := regexp.MustCompile(`\d{2}\.\d{3}\.\d{3}/\d{4}-\d{2}`).FindString(text); m != "" {
		info["CNPJ"] = m
	}
	if m := regexp.MustCompile(`(?im)Nome empresarial:\s*(.*)`).FindStringSubmatch(text); len(m) > 1 {
		info["Nome Empresarial"] = strings.TrimSpace(m[1])
	}
	if m := regexp.MustCompile(`Período de Apuração:\s*(\d{2}/\d{2}/\d{4})`).FindStringSubmatch(text); len(m) > 1 {
		info["Período"] = strings.TrimSpace(m[1])
	}
	receitaTotal := 0.0
	debitoTotal := 0.0
	if m := regexp.MustCompile(`(?is)Receita Bruta Auferida.*?([\d\.]+,\d{2})`).FindStringSubmatch(textLinear); len(m) > 1 {
		receitaTotal = cleanCurrencyGeneral(m[1])
	} else if m := regexp.MustCompile(`(?is)Receita Bruta do PA \(RPA\) Competência.*?([\d\.]+,\d{2})`).FindStringSubmatch(textLinear); len(m) > 1 {
		receitaTotal = cleanCurrencyGeneral(m[1])
	}
	if m := regexp.MustCompile(`(?is)2\.8\)\s*Total Geral da Empresa(.*)`).FindStringSubmatch(textLinear); len(m) > 1 {
		vals := regexp.MustCompile(`([\d\.]+,\d{2})`).FindAllString(m[1], -1)
		if len(vals) > 0 {
			debitoTotal = cleanCurrencyGeneral(vals[len(vals)-1])
		}
	} else if m := regexp.MustCompile(`(?is)Valor Total do Débito Declarado.*?([\d\.]+,\d{2})`).FindStringSubmatch(textLinear); len(m) > 1 {
		val := cleanCurrencyGeneral(m[1])
		if math.Abs(val-receitaTotal) > 0.009 {
			debitoTotal = val
		}
	}

	rows := [][]any{
		{info["Nome Empresarial"], info["CNPJ"], info["Período"], info["Arquivo"], "Geral", "Receita Total", "Receita Bruta Acumulada", receitaTotal},
		{info["Nome Empresarial"], info["CNPJ"], info["Período"], info["Arquivo"], "Geral", "Imposto Total", "Débito Total Declarado", debitoTotal},
	}
	parts := strings.Split(textLinear, "Valor do Débito por Tributo para a Atividade (R$):")
	for idx, part := range parts[1:] {
		desc := before(part, "Receita Bruta Informada")
		desc = strings.TrimSpace(regexp.MustCompile(`\s+`).ReplaceAllString(desc, " "))
		section := cutAtAny(part, []string{"Parcela", "Valor do Débito", "Totais do Estabelecimento"})
		rec := 0.0
		if m := regexp.MustCompile(`R\$\s*([\d\.]+,\d{2})`).FindStringSubmatch(section); len(m) > 1 {
			rec = cleanCurrencyGeneral(m[1])
		}
		vals := regexp.MustCompile(`([\d\.]+,\d{2})`).FindAllString(section, -1)
		imp := 0.0
		if len(vals) > 0 {
			imp = cleanCurrencyGeneral(vals[len(vals)-1])
		}
		if desc != "" {
			n := strconv.Itoa(idx + 1)
			rows = append(rows, []any{info["Nome Empresarial"], info["CNPJ"], info["Período"], info["Arquivo"], n, "Receita Ativ.", desc, rec})
			rows = append(rows, []any{info["Nome Empresarial"], info["CNPJ"], info["Período"], info["Arquivo"], n, "Imposto Ativ.", desc, imp})
		}
	}
	return rows, nil
}

func extractPlanoContas(ctx context.Context, path string) ([][]any, error) {
	text, err := extractPDFText(ctx, path, false)
	if err != nil {
		return nil, err
	}
	var rows [][]any
	re := regexp.MustCompile(`^(\d+(?:\.\d+)*)\s+(?:-|–)?\s*(.*)`)
	for _, raw := range strings.Split(text, "\n") {
		line := strings.TrimSpace(raw)
		upper := strings.ToUpper(line)
		if line == "" || strings.Contains(upper, "DATA:") || strings.Contains(upper, "FOLHA:") || strings.Contains(upper, "PÁGINA:") || strings.Contains(upper, "EMPRESA:") || strings.Contains(upper, "CNPJ:") {
			continue
		}
		m := re.FindStringSubmatch(line)
		if len(m) < 3 {
			continue
		}
		conta := strings.TrimSpace(m[1])
		desc := strings.TrimSpace(m[2])
		if len(conta) < 1 || len(desc) < 2 || strings.Contains(conta, "/") {
			continue
		}
		rows = append(rows, []any{strings.Count(conta, ".") + 1, conta, desc})
	}
	return rows, nil
}

func extractBalancete(ctx context.Context, path string) ([][]any, error) {
	text, err := extractPDFText(ctx, path, false)
	if err != nil {
		return nil, err
	}
	lines := strings.Split(text, "\n")
	empresa, cnpj := findCompanyNameRobust(lines)
	periodo := ""
	for i := 0; i < min(30, len(lines)); i++ {
		upper := strings.ToUpper(lines[i])
		if strings.Contains(upper, "PERIODO:") || strings.Contains(upper, "MÊS/ANO:") || strings.Contains(upper, "COMPETÊNCIA:") {
			if m := regexp.MustCompile(`[:\s]((?:\d{2}/\d{4})|(?:[A-Za-zÀ-ÿ]+\s+a\s+[A-Za-zÀ-ÿ]+/\d{4}))`).FindStringSubmatch(lines[i]); len(m) > 1 {
				periodo = m[1]
			}
		}
	}

	valueRe := regexp.MustCompile(`(\d{1,3}(?:[.,]\d{3})*[.,]\d{2}\s*[DC]?)`)
	var rows [][]any
	for _, raw := range lines {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		matches := valueRe.FindAllStringIndex(line, -1)
		values := valueRe.FindAllString(line, -1)
		if len(matches) == 0 {
			continue
		}
		descText := strings.TrimSpace(line[:matches[0][0]])
		if len(descText) < 3 {
			continue
		}
		codAna, codRed, desc := parseAccountLine(descText)
		if codAna == "" && len(descText) < 5 {
			continue
		}
		if len(values) > 4 {
			values = values[len(values)-4:]
		}
		vAnt, dcAnt, vDeb, vCred, vFin, dcFin := 0.0, "", 0.0, 0.0, 0.0, ""
		if len(values) == 4 {
			vAnt, dcAnt = getValDC(values[0])
			vDeb, _ = getValDC(values[1])
			vCred, _ = getValDC(values[2])
			vFin, dcFin = getValDC(values[3])
		} else if len(values) == 3 {
			vDeb, _ = getValDC(values[0])
			vCred, _ = getValDC(values[1])
			vFin, dcFin = getValDC(values[2])
		}
		rows = append(rows, []any{empresa, cnpj, periodo, codAna, codRed, desc, vAnt, dcAnt, vDeb, vCred, vFin, dcFin})
	}
	return rows, nil
}

func extractFolhaPDF(ctx context.Context, path string) ([][]any, error) {
	text, err := extractPDFText(ctx, path, true)
	if err != nil {
		return nil, err
	}
	filename := filepath.Base(path)
	lines := strings.Split(text, "\n")
	empresa := "EMPRESA NÃO IDENTIFICADA"
	cnpj := "NÃO INFORMADO"
	setor := "GERAL"
	periodo := ""
	if m := regexp.MustCompile(`\d{2}\.\d{3}\.\d{3}/\d{4}-\d{2}`).FindString(text); m != "" {
		cnpj = m
	}
	if m := regexp.MustCompile(`(?i)(?:SETOR|DEPTO)(?:[.:])\s*([^-\n]+)(?:-\s*SETOR[^-\n]+)?(?:-\s*SEÇÃO[^-\n]+)?-\s*([^\n]+)`).FindStringSubmatch(text); len(m) > 2 {
		setor = strings.TrimSpace(m[2])
	} else if m := regexp.MustCompile(`(?i)(?:SETOR|DEPTO|LOCAL|DEPARTAMENTO):\s*([^\n]+)`).FindStringSubmatch(text); len(m) > 1 {
		setor = strings.TrimSpace(m[1])
	}
	for i := 0; i < min(15, len(lines)); i++ {
		line := strings.TrimSpace(lines[i])
		upper := strings.ToUpper(line)
		if strings.Contains(upper, "EMPRESA:") {
			empresa = strings.TrimSpace(after(line, ":"))
		} else if strings.Contains(upper, "CNPJ:") && len(line) > 20 {
			parts := strings.Split(line, "CNPJ:")
			if len(parts) > 0 && len(strings.TrimSpace(parts[0])) > 3 {
				empresa = strings.TrimSpace(parts[0])
			}
		}
		if strings.Contains(upper, "COMPETÊNCIA:") || strings.Contains(upper, "MÊS:") {
			periodo = strings.TrimSpace(after(line, ":"))
		}
	}
	if strings.Contains(empresa, "EMPRESA NÃO") {
		for i := 0; i < min(10, len(lines)); i++ {
			if regexp.MustCompile(`^\d+\s*-\s*[A-Z]`).MatchString(strings.TrimSpace(lines[i])) {
				empresa = strings.TrimSpace(lines[i])
				break
			}
		}
		if m := regexp.MustCompile(`(?im)^\d{4}-(.+?(?:LTDA|S/A|ME|EPP|SS|S\.A\.))`).FindStringSubmatch(text); len(m) > 1 {
			empresa = strings.TrimSpace(m[1])
		}
	}
	empresa = strings.TrimSpace(strings.ReplaceAll(strings.ReplaceAll(empresa, cnpj, ""), "CNPJ:", ""))

	itemRe := regexp.MustCompile(`(\d{1,4})\s+([A-Za-zÀ-ÿ0-9\s\.\-\/()%]+?)\s+([\d.,]+)(?:\s+([\d.,]+))?`)
	var rows [][]any
	for _, raw := range lines {
		line := raw
		trimmed := strings.TrimSpace(line)
		upper := strings.ToUpper(trimmed)
		if trimmed == "" || strings.Contains(upper, "TOTAIS DA FOLHA") || strings.Contains(upper, "TRANSPORTADOR AUTÔNOMO") || strings.Contains(upper, "SALÁRIO EDUCAÇÃO") {
			continue
		}
		if strings.HasPrefix(upper, "PROVENTOS") || strings.HasPrefix(upper, "DESCONTOS") || strings.HasPrefix(upper, "INFORMATIVA") || strings.HasPrefix(upper, "BASES") {
			continue
		}
		if strings.Contains(upper, "RUBRICA") || strings.Contains(upper, "TOTAL:") || strings.Contains(upper, "PÁGINA:") {
			continue
		}
		for _, m := range itemRe.FindAllStringSubmatchIndex(line, -1) {
			codigo := line[m[2]:m[3]]
			descricao := strings.TrimSpace(line[m[4]:m[5]])
			g3 := line[m[6]:m[7]]
			g4 := ""
			if m[8] >= 0 {
				g4 = line[m[8]:m[9]]
			}
			referencia := ""
			valorStr := g3
			if g4 != "" {
				referencia = g3
				valorStr = g4
			}
			if len(descricao) < 2 || strings.Contains(valorStr, ":") || strings.Contains(valorStr, "/") {
				continue
			}
			tipo := "PROVENTO"
			if m[0] > 35 {
				tipo = "DESCONTO"
			}
			upperDesc := strings.ToUpper(descricao)
			if strings.Contains(upperDesc, "BASE") || strings.Contains(upperDesc, "LÍQUIDO") {
				tipo = "INFORMATIVA"
			} else if strings.Contains(upperDesc, "F.G.T.S.") || strings.Contains(upperDesc, "FGTS") {
				if m[0] > 35 {
					tipo = "DESCONTO"
				} else {
					tipo = "INFORMATIVA"
				}
			}
			rows = append(rows, []any{filename, cnpj, empresa, setor, periodo, tipo, codigo, descricao, referencia, cleanCurrencyGeneral(valorStr)})
		}
	}
	return rows, nil
}

func extractFolhaTable(path string) ([][]any, error) {
	table, err := readTable(path, 0)
	if err != nil {
		return nil, err
	}
	if len(table) == 0 {
		return nil, nil
	}
	headers := table[0].Headers
	findCol := func(keys ...string) string {
		for _, header := range headers {
			upper := normalizeHeader(header)
			for _, key := range keys {
				if strings.Contains(upper, normalizeHeader(key)) {
					return header
				}
			}
		}
		return ""
	}
	colEvento := findCol("EVENTO", "RUBRICA")
	colDesc := findCol("DESCRI", "NOME")
	colVal := findCol("VALOR CALC")
	if colVal == "" {
		for _, header := range headers {
			if normalizeHeader(header) == "VALOR" {
				colVal = header
				break
			}
		}
	}
	colEmpresa := findCol("EMPRESA")
	colComp := findCol("COMPETENCIA", "PERIODO")
	colCod := findCol("CODIGO")
	colRef := findCol("REF")
	if colVal == "" {
		return nil, nil
	}
	var rows [][]any
	for _, row := range table {
		codigo := row.Values[colCod]
		if codigo == "" {
			codigo = row.Values[colEvento]
		}
		descricao := row.Values[colDesc]
		if descricao == "" {
			descricao = row.Values[colEvento]
		}
		empresa := row.Values[colEmpresa]
		if empresa == "" {
			empresa = "Importado"
		}
		rows = append(rows, []any{filepath.Base(path), "Importado", empresa, "Importado", row.Values[colComp], "IMPORTADO", codigo, descricao, row.Values[colRef], cleanCurrencyGeneral(row.Values[colVal])})
	}
	return rows, nil
}

func writeXLSX(path, sheet string, columns []string, rows [][]any, color string, money bool) error {
	f := excelize.NewFile()
	defer f.Close()
	defaultSheet := f.GetSheetName(0)
	if defaultSheet != sheet {
		_ = f.SetSheetName(defaultSheet, sheet)
	}
	headerStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Color: "FFFFFF"},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{strings.TrimPrefix(color, "#")}, Pattern: 1},
		Border:    []excelize.Border{{Type: "left", Color: "D1D5DB", Style: 1}, {Type: "right", Color: "D1D5DB", Style: 1}, {Type: "top", Color: "D1D5DB", Style: 1}, {Type: "bottom", Color: "D1D5DB", Style: 1}},
		Alignment: &excelize.Alignment{Vertical: "top", WrapText: true},
	})
	moneyStyle, _ := f.NewStyle(&excelize.Style{NumFmt: 4})
	for colIdx, col := range columns {
		cell, _ := excelize.CoordinatesToCellName(colIdx+1, 1)
		_ = f.SetCellValue(sheet, cell, col)
		_ = f.SetCellStyle(sheet, cell, cell, headerStyle)
		width := float64(max(12, min(42, len([]rune(col))+8)))
		colName, _ := excelize.ColumnNumberToName(colIdx + 1)
		_ = f.SetColWidth(sheet, colName, colName, width)
	}
	for rowIdx, row := range rows {
		for colIdx := range columns {
			var value any = ""
			if colIdx < len(row) {
				value = row[colIdx]
			}
			cell, _ := excelize.CoordinatesToCellName(colIdx+1, rowIdx+2)
			_ = f.SetCellValue(sheet, cell, value)
			if money {
				if _, ok := value.(float64); ok {
					_ = f.SetCellStyle(sheet, cell, cell, moneyStyle)
				}
			}
		}
	}
	endCell, _ := excelize.CoordinatesToCellName(len(columns), len(rows)+1)
	_ = f.AutoFilter(sheet, "A1:"+endCell, []excelize.AutoFilterOptions{})
	return f.SaveAs(path)
}

func formatFieldStrict(value, dataType string, size int) string {
	strVal := strings.TrimSpace(value)
	if strings.HasSuffix(strVal, ".0") {
		strVal = strings.TrimSuffix(strVal, ".0")
	}
	strVal = trimRunes(strVal, size)
	kind := normalizeHeader(dataType)
	if kind == "NUMERICO" {
		if strVal == "" {
			return strings.Repeat("0", size)
		}
		var b strings.Builder
		for _, r := range strVal {
			if r >= '0' && r <= '9' {
				b.WriteRune(r)
			}
		}
		return leftPad(trimRunes(b.String(), size), size, "0")
	}
	return rightPad(strVal, size, " ")
}

func cleanCurrencyGeneral(value any) float64 {
	if value == nil {
		return 0
	}
	switch v := value.(type) {
	case int:
		return float64(v)
	case int64:
		return float64(v)
	case float64:
		return v
	case float32:
		return float64(v)
	}
	clean := strings.TrimSpace(fmt.Sprint(value))
	clean = strings.ReplaceAll(clean, "R$", "")
	clean = strings.TrimSpace(clean)
	if strings.Contains(clean, ":") {
		return 0
	}
	if strings.Contains(clean, ",") {
		clean = strings.ReplaceAll(clean, ".", "")
		clean = strings.ReplaceAll(clean, ",", ".")
	}
	parsed, err := strconv.ParseFloat(clean, 64)
	if err != nil {
		return 0
	}
	return parsed
}

func normalizeHeader(header string) string {
	t := norm.NFD.String(header)
	var b strings.Builder
	for _, r := range t {
		if unicode.Is(unicode.Mn, r) {
			continue
		}
		r = unicode.ToUpper(r)
		if (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func encodeWindows1252(content string) ([]byte, error) {
	var out bytes.Buffer
	writer := transform.NewWriter(&out, charmap.Windows1252.NewEncoder())
	if _, err := io.WriteString(writer, content); err != nil {
		return nil, err
	}
	if err := writer.Close(); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

func toLatin1(value string) string {
	var out strings.Builder
	for _, r := range value {
		if r <= 255 {
			out.WriteRune(r)
		} else {
			out.WriteRune('?')
		}
	}
	return out.String()
}

func findCompanyNameRobust(lines []string) (string, string) {
	cnpj := ""
	name := "NOME NAO ENCONTRADO"
	clean := make([]string, 0, len(lines))
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" {
			clean = append(clean, line)
		}
	}
	cnpjRe := regexp.MustCompile(`\d{2}\.\d{3}\.\d{3}/\d{4}-\d{2}`)
	for i, line := range clean {
		if strings.Contains(strings.ToUpper(line), "CNPJ") {
			if m := cnpjRe.FindString(line); m != "" {
				cnpj = m
			}
			if i > 0 {
				prev := clean[i-1]
				if len(prev) > 3 && !strings.Contains(prev, "Página") && !strings.Contains(prev, "Hora") && !strings.Contains(prev, "Emissão") {
					name = prev
				}
			}
		}
	}
	if name != "NOME NAO ENCONTRADO" {
		upper := strings.ToUpper(name)
		for _, sep := range []string{"DATA:", "FOLHA:", "PÁGINA:", "HORA:", "CNPJ:"} {
			if idx := strings.Index(upper, sep); idx >= 0 {
				name = strings.TrimSpace(name[:idx])
				break
			}
		}
	}
	return name, cnpj
}

func parseAccountLine(textLine string) (string, string, string) {
	codRed := ""
	codAna := ""
	if m := regexp.MustCompile(`\((\d+)\)`).FindStringSubmatch(textLine); len(m) > 1 {
		codRed = m[1]
		textLine = strings.ReplaceAll(textLine, m[0], " ")
	}
	textLine = regexp.MustCompile(`^[-–]\s*`).ReplaceAllString(strings.TrimSpace(textLine), "")
	if m := regexp.MustCompile(`^([\d\.]+)`).FindStringSubmatch(textLine); len(m) > 1 {
		possible := m[1]
		if strings.Contains(possible, ".") || len(possible) > 0 {
			codAna = strings.Trim(possible, ".")
			textLine = strings.TrimSpace(textLine[len(possible):])
		}
	}
	desc := regexp.MustCompile(`^[-–.]\s*`).ReplaceAllString(strings.TrimSpace(textLine), "")
	return codAna, codRed, desc
}

func getValDC(raw string) (float64, string) {
	s := strings.ToUpper(strings.TrimSpace(raw))
	ind := ""
	if strings.HasSuffix(s, "D") {
		ind = "D"
	} else if strings.HasSuffix(s, "C") {
		ind = "C"
	}
	s = strings.TrimRight(strings.TrimRight(s, "D"), "C")
	return cleanCurrencyGeneral(s), ind
}

func parseIntString(raw string) int {
	raw = strings.TrimSpace(strings.ReplaceAll(raw, ",", "."))
	if raw == "" {
		return 0
	}
	if f, err := strconv.ParseFloat(raw, 64); err == nil {
		return int(f)
	}
	return 0
}

func contentTypeFor(filename string) string {
	switch strings.ToLower(filepath.Ext(filename)) {
	case ".xlsx":
		return excelContentType
	case ".pdf":
		return "application/pdf"
	case ".txt":
		return "text/plain; charset=windows-1252"
	default:
		return http.DetectContentType([]byte(filename))
	}
}

func getCell(row []string, idx int) string {
	if idx < 0 || idx >= len(row) {
		return ""
	}
	return strings.TrimSpace(row[idx])
}

func trimRunes(value string, size int) string {
	runes := []rune(value)
	if len(runes) <= size {
		return value
	}
	return string(runes[:size])
}

func rightPad(value string, size int, pad string) string {
	for len([]rune(value)) < size {
		value += pad
	}
	return trimRunes(value, size)
}

func leftPad(value string, size int, pad string) string {
	for len([]rune(value)) < size {
		value = pad + value
	}
	return trimRunes(value, size)
}

func before(value, marker string) string {
	if idx := strings.Index(value, marker); idx >= 0 {
		return value[:idx]
	}
	return value
}

func after(value, marker string) string {
	if idx := strings.Index(value, marker); idx >= 0 {
		return value[idx+len(marker):]
	}
	return ""
}

func cutAtAny(value string, markers []string) string {
	best := len(value)
	for _, marker := range markers {
		if idx := strings.Index(value, marker); idx >= 0 && idx < best {
			best = idx
		}
	}
	return value[:best]
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
