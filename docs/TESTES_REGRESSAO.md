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
docker run --rm -v "$PWD":/src -w /src golang:1.22-bookworm go test ./...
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

## Testes de erro

- Enviar formulário sem arquivo.
- Enviar extensão inválida.
- Enviar PDF que não possui dados esperados.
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
