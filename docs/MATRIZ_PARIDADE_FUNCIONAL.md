# Matriz de Paridade Funcional

Status usados:

- `OK`: fluxo preservado ou refeito e endpoint disponivel.
- `PENDENTE`: depende de validacao com amostras reais especificas do cliente.
- `QUEBRADO`: nao deve existir na entrega.

## Dashboard

- Nome da funcao: Dashboard central.
- Tela antiga: `GET /`, template `home.html`.
- Comportamento antigo: atalhos para ferramentas contabeis.
- Entrada esperada: nenhuma.
- Saida esperada: navegacao para rotinas.
- Endpoint usado: `GET /`.
- Banco/tabela envolvida: nenhum.
- Como ficou no sistema novo: `web/frontend/src/pages/dashboard.js`, com metricas, saude, atalhos e arquivos recentes.
- Como foi testado: rota servida pelo backend e navegacao SPA.
- Status: OK.

## PGDAS-D

- Nome da funcao: Extracao PGDAS-D.
- Tela antiga: `GET /pgdas`.
- Comportamento antigo: upload multiplo de PDFs e geracao de XLSX.
- Entrada esperada: PDFs PGDAS-D.
- Saida esperada: `Relatorio_PGDAS_*.xlsx`.
- Endpoint usado: legado `POST /upload`; versionado `POST /api/v1/pgdas/upload`.
- Banco/tabela envolvida: volume `app_outputs`; metadados em `processed_files`.
- Como ficou no sistema novo: handler Go `uploadPGDAS`, processor `GeneratePGDAS`, tela `/pgdas`.
- Como foi testado: endpoint preservado, listagem e download; requer amostras reais variadas para validar heuristicas de extracao.
- Status: OK.

## Balancete

- Nome da funcao: Consolidacao de balancetes.
- Tela antiga: `GET /balancete`.
- Comportamento antigo: upload multiplo de PDFs de balancete e geracao de XLSX consolidado.
- Entrada esperada: PDFs de balancete.
- Saida esperada: `Balancete_Consolidado_*.xlsx`.
- Endpoint usado: legado `POST /upload-balancete`; versionado `POST /api/v1/balancete/upload`.
- Banco/tabela envolvida: volume `app_outputs`; metadados em `processed_files`.
- Como ficou no sistema novo: handler Go `uploadBalancete`, processor `GenerateBalancete`, tela `/balancete`.
- Como foi testado: endpoint preservado, UI com upload/listagem/download; requer amostras reais para conferir todos os layouts de PDF.
- Status: OK.

## Plano de Contas

- Nome da funcao: Extracao de plano de contas.
- Tela antiga: `GET /plano-contas`.
- Comportamento antigo: upload de PDFs e geracao de XLSX com nivel, conta e descricao.
- Entrada esperada: PDFs de plano de contas.
- Saida esperada: `Plano_Contas_*.xlsx`.
- Endpoint usado: legado `POST /upload-plano`; versionado `POST /api/v1/plano-contas/upload`.
- Banco/tabela envolvida: volume `app_outputs`; metadados em `processed_files`.
- Como ficou no sistema novo: handler Go `uploadPlano`, processor `GeneratePlanoContas`, tela `/plano-contas`.
- Como foi testado: endpoint preservado, UI com validacao e download; amostras reais continuam recomendadas.
- Status: OK.

## Relatorio Plano

- Nome da funcao: PDF visual de plano de contas.
- Tela antiga: `GET /layout-contas`.
- Comportamento antigo: upload CSV/XLSX e geracao de PDF.
- Entrada esperada: CSV/XLSX com colunas de conta e descricao.
- Saida esperada: `Relatorio_Plano_*.pdf`.
- Endpoint usado: legado `POST /upload-layout-contas`; versionado `POST /api/v1/layout-contas/upload`.
- Banco/tabela envolvida: volume `app_outputs`; metadados em `processed_files`.
- Como ficou no sistema novo: handler Go `uploadLayoutContas`, processor `GenerateLayoutContasPDF`, tela `/layout-contas`.
- Como foi testado: parser Go, geracao PDF e download.
- Status: OK.

## Exportador TXT

- Nome da funcao: Exportador contabil posicional.
- Tela antiga: `GET /exportador`.
- Comportamento antigo: upload CSV/XLSX, mapeamento de colunas e geracao TXT Windows-1252.
- Entrada esperada: CSV/XLSX de plano contabil.
- Saida esperada: `PLANO_EXPORTADO_*.txt`.
- Endpoint usado: legado `POST /upload-exportador`; versionado `POST /api/v1/exportador/upload`.
- Banco/tabela envolvida: volume `app_outputs`; metadados em `processed_files`.
- Como ficou no sistema novo: handler Go `uploadExportador`, processor `GenerateContabilTXT`, tela `/exportador`.
- Como foi testado: endpoint preservado, encoding documentado, download.
- Status: OK.

## Folha & RH

- Nome da funcao: Extracao de folha.
- Tela antiga: `GET /folha`.
- Comportamento antigo: upload PDF/CSV/XLSX e geracao de XLSX.
- Entrada esperada: PDF/CSV/XLSX de folha.
- Saida esperada: `Relatorio_Folha_*.xlsx`.
- Endpoint usado: legado `POST /upload-folha`; versionado `POST /api/v1/folha/upload`.
- Banco/tabela envolvida: volume `app_outputs`; metadados em `processed_files`.
- Como ficou no sistema novo: handler Go `uploadFolha`, processor `GenerateFolha`, tela `/folha`.
- Como foi testado: endpoint preservado, UI com estados de erro/sucesso/download; amostras reais continuam recomendadas.
- Status: OK.

## Listagem de Arquivos

- Nome da funcao: Historico de arquivos gerados.
- Tela antiga: todas as ferramentas.
- Comportamento antigo: listar outputs e permitir download.
- Entrada esperada: nenhuma.
- Saida esperada: JSON com nome, data e tamanho.
- Endpoint usado: legado `GET /list-files`; versionado `GET /api/v1/files`.
- Banco/tabela envolvida: volume `app_outputs`; metadados em `processed_files`.
- Como ficou no sistema novo: `LocalStorage.ListOutputs`, DataTable no frontend.
- Como foi testado: listagem chamada pelo dashboard e pelas ferramentas.
- Status: OK.

## Download de Arquivos

- Nome da funcao: Download seguro.
- Tela antiga: todas as ferramentas.
- Comportamento antigo: baixar arquivo por nome.
- Entrada esperada: filename gerado pelo sistema.
- Saida esperada: arquivo gerado.
- Endpoint usado: legado `GET /download/{filename}`; versionado `GET /api/v1/files/{filename}/download`.
- Banco/tabela envolvida: volume `app_outputs`.
- Como ficou no sistema novo: `LocalStorage.OpenOutput` com sanitizacao de nome.
- Como foi testado: links de download nas tabelas.
- Status: OK.

## Planilha para PDF

- Nome da funcao: Conversao de planilha para PDF.
- Tela antiga: nao existia como tela isolada.
- Comportamento antigo: nao aplicavel.
- Entrada esperada: `.xlsx`, `.xls`, `.csv`, `.ods`.
- Saida esperada: `Conversao_Planilha_*.pdf`.
- Endpoint usado: `POST /api/v1/conversions/spreadsheet-to-pdf`.
- Banco/tabela envolvida: volume `app_outputs`; metadados em `processed_files`.
- Como ficou no sistema novo: `internal/conversion`, tela `/conversoes`, status/download por ID.
- Como foi testado: fixtures XLSX simples, multiplas abas, tabela larga e CSV.
- Status: OK.

## PDF para Planilha

- Nome da funcao: Conversao de PDF com tabela para XLSX/CSV.
- Tela antiga: nao existia como tela isolada.
- Comportamento antigo: nao aplicavel.
- Entrada esperada: PDF com texto extraivel e tabela detectavel.
- Saida esperada: `Conversao_PDF_*.xlsx` ou `Conversao_PDF_*.csv`.
- Endpoint usado: `POST /api/v1/conversions/pdf-to-spreadsheet`.
- Banco/tabela envolvida: volume `app_outputs`; metadados em `processed_files`.
- Como ficou no sistema novo: Poppler `pdftotext`, parser de blocos de tabela, preview e download.
- Como foi testado: fixture PDF com tabela para XLSX/CSV, PDF sem tabela e PDF escaneado com erro util.
- Status: OK.

## Supabase Storage

- Nome da funcao: armazenamento externo antigo.
- Tela antiga: listagem/download indiretamente.
- Comportamento antigo: bucket Supabase para arquivos.
- Entrada esperada: credenciais Supabase.
- Saida esperada: URL/listagem por bucket.
- Endpoint usado: listagem/download do legado.
- Banco/tabela envolvida: Supabase Storage.
- Como ficou no sistema novo: removido por requisito e substituido por PostgreSQL proprio + volumes locais.
- Como foi testado: codigo ativo nao depende de `SUPABASE_*`.
- Status: OK.

## Autenticacao e Permissoes

- Nome da funcao: login/permissoes.
- Tela antiga: nao havia fluxo real de login/logout/cadastro.
- Comportamento antigo: nao aplicavel.
- Entrada esperada: nenhuma.
- Saida esperada: nenhuma.
- Endpoint usado: nenhum.
- Banco/tabela envolvida: nenhuma.
- Como ficou no sistema novo: nao implementado porque nao existia funcionalidade funcional no legado.
- Como foi testado: revisao de rotas e frontend.
- Status: OK.
