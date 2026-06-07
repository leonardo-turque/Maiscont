# Matriz de Paridade Funcional

Status usados:

- `preservado`: fluxo mantido no novo sistema.
- `refeito`: funcionalidade reimplementada com tecnologia nova.
- `alterado`: mudança documentada.
- `pendente`: exige validação com amostras reais.
- `não aplicável`: não existia no legado.

## Dashboard Central

- Nome da funcionalidade: Dashboard central.
- Onde aparece no sistema antigo: `templates/home.html`, rota `GET /`.
- Como funciona hoje: mostra atalhos para ferramentas contábeis.
- Telas que usam: `/`.
- Endpoints que usa: nenhum obrigatório.
- Tabelas/dados: nenhum.
- Permissões: não existiam.
- Mensagens: boas-vindas e atalhos.
- Estados: tela estática.
- Novo sistema: `web/frontend/index.html` e `assets/app.js`.
- Status: preservado/refeito.
- Como testar: acessar `/` e abrir cada ferramenta.

## PGDAS-D

- Onde aparece no sistema antigo: `templates/pgdas.html`, rota `GET /pgdas`.
- Como funciona hoje: aceita múltiplos PDFs, extrai nome empresarial, CNPJ, período, receita e débito, gera XLSX.
- Telas que usam: `/pgdas`.
- Endpoints: legado `POST /upload`, novo `POST /api/v1/pgdas/upload`.
- Tabelas/dados: arquivos gerados; metadados em `processed_files` no novo sistema.
- Permissões: não existiam.
- Mensagens: loading de processamento, sucesso, erro de extração, lista vazia.
- Estados: loading, sucesso, erro, vazio.
- Novo sistema: processor Go `GeneratePGDAS`, frontend preserva upload/listagem/download.
- Status: preservado/refeito; pendente validar com PDFs reais variados.
- Como testar: subir PDFs PGDAS, confirmar XLSX `Relatorio_PGDAS_*.xlsx` e download.

## Balancete

- Onde aparece no sistema antigo: `templates/balancete.html`, rota `GET /balancete`.
- Como funciona hoje: aceita múltiplos PDFs de balancete e consolida em XLSX.
- Telas que usam: `/balancete`.
- Endpoints: legado `POST /upload-balancete`, novo `POST /api/v1/balancete/upload`.
- Tabelas/dados: arquivos gerados; metadados em `processed_files`.
- Permissões: não existiam.
- Mensagens: loading, sucesso, erro, diretório vazio.
- Estados: loading, sucesso, erro, vazio.
- Novo sistema: processor Go `GenerateBalancete`.
- Status: preservado/refeito; pendente validar com modelos reais.
- Como testar: enviar balancete PDF e conferir colunas `COD_EMPRESA`, `CNPJ`, `PERIODO`, saldos e D/C.

## Plano de Contas

- Onde aparece no sistema antigo: `templates/plano_contas.html`, rota `GET /plano-contas`.
- Como funciona hoje: aceita PDFs e gera XLSX com nível, conta analítica e descrição.
- Telas que usam: `/plano-contas`.
- Endpoints: legado `POST /upload-plano`, novo `POST /api/v1/plano-contas/upload`.
- Tabelas/dados: arquivos gerados; metadados em `processed_files`.
- Permissões: não existiam.
- Mensagens: loading, sucesso, erro, vazio.
- Estados: loading, sucesso, erro, vazio.
- Novo sistema: processor Go `GeneratePlanoContas`.
- Status: preservado/refeito; pendente validar PDFs reais.
- Como testar: enviar PDF de plano e conferir XLSX `Plano_Contas_*.xlsx`.

## Relatório Plano

- Onde aparece no sistema antigo: `templates/layout_contas.html`, rota `GET /layout-contas`.
- Como funciona hoje: aceita CSV/XLSX e gera PDF visual do plano de contas.
- Telas que usam: `/layout-contas`.
- Endpoints: legado `POST /upload-layout-contas`, novo `POST /api/v1/layout-contas/upload`.
- Tabelas/dados: arquivos gerados; metadados em `processed_files`.
- Permissões: não existiam.
- Mensagens: loading, PDF gerado, erro de colunas, vazio.
- Estados: loading, sucesso, erro, vazio.
- Novo sistema: processor Go `GenerateLayoutContasPDF`.
- Status: preservado/refeito.
- Como testar: enviar CSV/XLSX com colunas de conta e descrição; baixar `Relatorio_Plano_*.pdf`.

## Exportador TXT

- Onde aparece no sistema antigo: `templates/exportador.html`, rota `GET /exportador`.
- Como funciona hoje: aceita CSV/XLSX, detecta cabeçalho, mapeia sinônimos e gera TXT posicional.
- Telas que usam: `/exportador`.
- Endpoints: legado `POST /upload-exportador`, novo `POST /api/v1/exportador/upload`.
- Tabelas/dados: arquivos gerados; metadados em `processed_files`.
- Permissões: não existiam.
- Mensagens: loading, sucesso, erro de leitura, vazio.
- Estados: loading, sucesso, erro, vazio.
- Novo sistema: processor Go `GenerateContabilTXT`.
- Status: preservado/refeito.
- Como testar: enviar CSV/XLSX de plano contábil e conferir `PLANO_EXPORTADO_*.txt` em encoding Windows-1252.

## Folha & RH

- Onde aparece no sistema antigo: `templates/folha.html`, rota `GET /folha`.
- Como funciona hoje: aceita PDF/CSV/XLSX, extrai rubricas/eventos e gera XLSX.
- Telas que usam: `/folha`.
- Endpoints: legado `POST /upload-folha`, novo `POST /api/v1/folha/upload`.
- Tabelas/dados: arquivos gerados; metadados em `processed_files`.
- Permissões: não existiam.
- Mensagens: loading, sucesso, erro, vazio.
- Estados: loading, sucesso, erro, vazio.
- Novo sistema: processor Go `GenerateFolha`.
- Status: preservado/refeito; pendente validar com folhas reais.
- Como testar: enviar PDF/CSV/XLSX de folha e conferir colunas `ARQUIVO`, `CNPJ`, `NOME_EMPRESA`, `TIPO_SUGERIDO`, `VALOR`.

## Listagem de Arquivos

- Onde aparece no sistema antigo: todas as páginas de ferramenta.
- Como funciona hoje: chama `/list-files`, filtra por prefixo/nome e mostra tabela.
- Telas que usam: todas as ferramentas.
- Endpoints: legado `GET /list-files`, novo `GET /api/v1/files`.
- Tabelas/dados: `outputs/` no legado; volume `app_outputs` e `processed_files` no novo.
- Permissões: não existiam.
- Mensagens: carregando, vazio, erro silencioso no legado; erro visível no novo.
- Estados: loading, vazio, erro, lista preenchida.
- Novo sistema: `LocalStorage.ListOutputs`.
- Status: preservado/refeito.
- Como testar: gerar arquivo, clicar atualizar, confirmar listagem.

## Download de Arquivos

- Onde aparece no sistema antigo: botões de download/visualizar.
- Como funciona hoje: baixa arquivo por `/download/{filename}`; no legado podia redirecionar para Supabase.
- Telas que usam: todas as ferramentas.
- Endpoints: legado `GET /download/{filename}`, novo `GET /api/v1/files/{filename}/download`.
- Tabelas/dados: volume local.
- Permissões: não existiam.
- Mensagens: erro se arquivo não existe.
- Estados: sucesso ou erro 404.
- Novo sistema: download local seguro com nome sanitizado.
- Status: preservado com remoção documentada do Supabase.
- Como testar: clicar download e abrir arquivo gerado.

## Supabase Storage

- Onde aparece no sistema antigo: `upload_to_supabase`, `/download`, `/list-files`.
- Como funciona hoje: storage externo opcional.
- Telas que usam: todas indiretamente.
- Endpoints: download/listagem.
- Tabelas/dados: bucket Supabase.
- Permissões: chaves por `.env`.
- Mensagens: falhas eram logadas no backend.
- Estados: fallback local.
- Novo sistema: removido; substituído por volume local persistente e PostgreSQL próprio.
- Status: alterado conforme requisito.
- Como testar: `rg -n "supabase|SUPABASE" .` deve retornar apenas documentação histórica, não código ativo.

## Autenticação, Cadastro e Permissões

- Onde aparece no sistema antigo: não havia fluxo real.
- Como funciona hoje: não aplicável.
- Telas que usam: nenhuma.
- Endpoints: nenhum.
- Tabelas/dados: nenhuma.
- Permissões: não existiam.
- Mensagens: não aplicável.
- Estados: não aplicável.
- Novo sistema: não implementado porque não existia comportamento funcional a preservar.
- Status: não aplicável.
- Como testar: confirmar ausência de chamadas de login/logout/cadastro no frontend e backend.
