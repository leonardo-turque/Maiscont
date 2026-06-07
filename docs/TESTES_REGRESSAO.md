# Testes de Regressão

Use este roteiro para confirmar que o sistema novo faz o mesmo que o legado.

## Ambiente

Docker:

```bash
cp .env.example .env
docker compose up -d --build
curl http://127.0.0.1:8088/health
curl http://127.0.0.1:8088/ready
```

VPS atual:

```bash
curl http://127.0.0.1:8091/health
curl http://127.0.0.1:8091/ready
```

## Testes backend

```bash
go test ./...
```

Ou via container:

```bash
docker run --rm -v "$PWD":/src -w /src golang:1.22-bookworm sh -c 'apt-get update && apt-get install -y poppler-utils && go test ./...'
```

Frontend estatico:

```bash
find web/frontend/src -name '*.js' -print0 | xargs -0 -n1 node --check
```

## Testes por tela

### Dashboard

1. Abrir `/`.
2. Confirmar cards/atalhos para PGDAS, Balancete, Plano de Contas, Relatório Plano, Exportador TXT e Folha.
3. Clicar em cada atalho.

### PGDAS

1. Abrir `/pgdas`.
2. Enviar um ou mais PDFs PGDAS.
3. Confirmar loading.
4. Confirmar mensagem de sucesso.
5. Confirmar arquivo `Relatorio_PGDAS_*.xlsx` na lista.
6. Baixar o arquivo.
7. Conferir colunas: `Nome Empresarial`, `CNPJ`, `Período`, `Arquivo`, `Nº`, `Tipo`, `Descrição`, `Valor`.

### Balancete

1. Abrir `/balancete`.
2. Enviar PDFs de balancete.
3. Confirmar `Balancete_Consolidado_*.xlsx`.
4. Conferir débitos, créditos, saldo anterior/final e D/C.

### Plano de Contas

1. Abrir `/plano-contas`.
2. Enviar PDF de plano de contas.
3. Confirmar `Plano_Contas_*.xlsx`.
4. Conferir nível, conta analítica e descrição.

### Relatório Plano

1. Abrir `/layout-contas`.
2. Enviar CSV/XLSX com colunas de conta e descrição.
3. Confirmar `Relatorio_Plano_*.pdf`.
4. Abrir o PDF.

### Exportador TXT

1. Abrir `/exportador`.
2. Enviar CSV/XLSX de plano contábil.
3. Confirmar `PLANO_EXPORTADO_*.txt`.
4. Conferir tamanho posicional e zeros/espaços.

### Folha & RH

1. Abrir `/folha`.
2. Enviar PDF/CSV/XLSX de folha.
3. Confirmar `Relatorio_Folha_*.xlsx`.
4. Conferir rubricas, tipo sugerido, referência e valores.

### Conversões

Planilha para PDF:

1. Abrir `/conversoes`.
2. Selecionar `testdata/conversions/sample-simple.xlsx`.
3. Manter orientação automática e ajuste de largura ativo.
4. Clicar em `Gerar PDF`.
5. Confirmar mensagem de sucesso, histórico e botão de download.

PDF para planilha:

1. Abrir `/conversoes`.
2. Selecionar `testdata/conversions/sample-table.pdf`.
3. Escolher XLSX.
4. Clicar em `Extrair tabela`.
5. Confirmar prévia, histórico e download.

PDF escaneado:

1. Enviar `testdata/conversions/sample-scanned-warning.pdf`.
2. Confirmar erro claro sobre ausência de texto extraível/OCR.

## Testes de erro

- Enviar formulário sem arquivo.
- Enviar extensão inválida.
- Enviar PDF que não possui dados esperados.
- Enviar PDF escaneado para conversão em planilha.
- Tentar baixar arquivo inexistente.
- Desligar temporariamente o banco em ambiente de teste e validar `/ready` como indisponível.

## Testes de persistência

1. Gerar um arquivo.
2. Rodar `docker compose restart`.
3. Confirmar que o arquivo continua listado.
4. Confirmar que o volume `maiscont_app_outputs` não foi removido.

## Testes de deploy

1. Fazer push para branch principal no GitHub.
2. Confirmar execução do workflow.
3. Confirmar health check final.
4. Confirmar que `.env` no VPS não foi sobrescrito.
5. Confirmar que volumes continuam existindo.
