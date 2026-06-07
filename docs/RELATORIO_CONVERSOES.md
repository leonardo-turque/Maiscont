# Relatorio de Conversoes

## Bibliotecas e ferramentas escolhidas

- `github.com/xuri/excelize/v2`: leitura e escrita de XLSX.
- `github.com/jung-kurt/gofpdf`: renderizacao interna de PDF para fallback e fixtures de teste.
- LibreOffice headless: conversao principal de planilha para PDF dentro do container.
- Poppler `pdftotext`: extracao de texto com layout em PDF para detectar tabelas.

## Planilha para PDF

Endpoint:

```txt
POST /api/v1/conversions/spreadsheet-to-pdf
```

Entrada:

- Campo multipart: `file`
- Formatos aceitos: `.xlsx`, `.xls`, `.csv`, `.ods`
- Opcoes: `orientation` (`auto`, `P`, `L`) e `fitToWidth` (`true`/`false`)

Saida:

- PDF em `/api/v1/conversions/{id}/download`
- Status em `/api/v1/conversions/{id}/status`

Estrategia:

- No container, o sistema tenta LibreOffice headless primeiro para preservar melhor layout, abas e formatacao.
- Para XLSX/CSV, se LibreOffice falhar, o sistema usa renderizador interno com `gofpdf`.
- O renderizador interno calcula colunas, orientacao automatica e imprime cabecalho/linhas com bordas.
- Para `.xls` e `.ods`, o caminho confiavel e LibreOffice.

Limitacoes:

- A orientacao de pagina em LibreOffice segue preferencialmente a configuracao da planilha original.
- O fallback interno preserva dados e estrutura basica, mas nao garante fidelidade total de estilos complexos.
- Planilhas muito largas podem exigir revisao manual do PDF.

## PDF para planilha

Endpoint:

```txt
POST /api/v1/conversions/pdf-to-spreadsheet
```

Entrada:

- Campo multipart: `file`
- Formato aceito: `.pdf`
- Opcao: `output` (`xlsx` ou `csv`)

Saida:

- XLSX/CSV em `/api/v1/conversions/{id}/download`
- Status em `/api/v1/conversions/{id}/status`
- Previa de linhas extraidas no JSON quando ha tabela detectada

Estrategia:

- `pdftotext -layout` extrai texto respeitando espacamento.
- Linhas com duas ou mais colunas sao agrupadas em blocos de tabela.
- Blocos separados viram abas diferentes no XLSX quando detectados.
- CSV recebe as tabelas achatadas, separadas por linha em branco.

Limitacoes:

- PDF escaneado/imagem nao possui texto extraivel; o sistema retorna erro claro sobre necessidade de OCR.
- Tabelas com colunas grudadas, layout irregular ou muitos elementos visuais podem exigir conferencia manual.
- OCR nao foi implementado nesta entrega.

## API e seguranca

- Upload multipart com `http.MaxBytesReader`.
- Limite configuravel por `MAX_UPLOAD_MB`.
- Timeout configuravel por `CONVERSION_TIMEOUT_SECONDS`.
- Arquivos temporarios de upload sao removidos apos o processamento.
- Downloads usam IDs de conversao e arquivo persistido no volume de outputs.
- Erros sao retornados em JSON com mensagens claras.

## Arquivos de exemplo

Pasta:

```txt
testdata/conversions/
```

Arquivos:

- `sample-simple.xlsx`
- `sample-multiple-sheets.xlsx`
- `sample-wide-table.xlsx`
- `sample.csv`
- `sample-table.pdf`
- `sample-scanned-warning.pdf`
- `invalid.txt`

## Testes implementados

- XLSX simples para PDF.
- XLSX com multiplas abas para PDF.
- CSV para PDF.
- Planilha larga para PDF.
- PDF com tabela para XLSX.
- PDF com tabela para CSV.
- PDF sem tabela retorna erro util.
- PDF escaneado retorna aviso util.
- Arquivo invalido e recusado.
- Upload grande respeita `MAX_UPLOAD_MB`.

## Como testar manualmente

Planilha para PDF:

```bash
curl -fsS \
  -F "file=@testdata/conversions/sample-simple.xlsx" \
  -F "orientation=auto" \
  -F "fitToWidth=true" \
  http://127.0.0.1:8088/api/v1/conversions/spreadsheet-to-pdf
```

PDF para XLSX:

```bash
curl -fsS \
  -F "file=@testdata/conversions/sample-table.pdf" \
  -F "output=xlsx" \
  http://127.0.0.1:8088/api/v1/conversions/pdf-to-spreadsheet
```

PDF escaneado:

```bash
curl -i \
  -F "file=@testdata/conversions/sample-scanned-warning.pdf" \
  -F "output=xlsx" \
  http://127.0.0.1:8088/api/v1/conversions/pdf-to-spreadsheet
```

Resultado esperado: HTTP 400 com mensagem informando ausencia de texto extraivel/OCR.

## Casos aprovados

- Tabelas simples em PDF com texto extraivel.
- Planilhas XLSX/CSV simples.
- Planilhas XLSX com multiplas abas.
- Planilhas largas com aviso de layout quando usar fallback interno.
- Recusa de formato invalido.

## Casos nao suportados

- OCR de PDF escaneado.
- Garantia de 100% de fidelidade visual para planilhas com estilos muito complexos.
- PDF com tabela sem separacao textual detectavel pelo Poppler.
