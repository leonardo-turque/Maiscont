# Relatorio Visual

## Telas redesenhadas

- `/`: dashboard com painel operacional, metricas, saude da entrega, cards de ferramentas e tabela de arquivos recentes.
- `/pgdas`: upload multiplo de PDFs, estado de selecao, progresso, erros e tabela filtrada de downloads.
- `/balancete`: upload multiplo e resultados filtrados para balancetes.
- `/plano-contas`: upload multiplo e resultados filtrados para plano de contas.
- `/layout-contas`: upload unico CSV/XLSX e resultado PDF.
- `/exportador`: upload unico CSV/XLSX e resultado TXT.
- `/folha`: upload PDF/CSV/XLSX e resultado XLSX.
- `/conversoes`: tela nova para planilha -> PDF e PDF -> XLSX/CSV.

## O que mudou

- O frontend antigo em `web/frontend/assets` foi removido.
- O runtime agora usa ES modules em `web/frontend/src/main.js`.
- A aplicacao foi separada em layout, paginas e componentes.
- Sidebar e topbar ganharam hierarquia fixa, status da API e menu responsivo.
- Upload passou a ter drag and drop, lista de arquivos selecionados, validacao e feedback.
- Tabelas usam componente DataTable com estado vazio e acoes claras.
- Conversoes ganharam cards dedicados, opcoes, progresso, preview e historico de status.

## Componentes criados

Arquivo principal: `web/frontend/src/components/ui/index.js`.

- Button
- Input
- Select
- Textarea
- Modal
- Dialog
- Table
- DataTable
- Card
- Badge
- Alert
- Toast
- Sidebar
- Topbar
- PageHeader
- Tabs
- Dropdown
- FileUploader
- ProgressBar
- LoadingState
- EmptyState
- ErrorState
- ConfirmDialog

## Padrao visual definido

- Tokens em `web/frontend/src/styles/tokens.css`.
- Componentes em `web/frontend/src/styles/components.css`.
- Layout das paginas em `web/frontend/src/styles/app.css`.
- Raio de cards em ate 10px, com controles em 8px ou menos.
- Cores principais: neutros claros, sidebar escura, teal operacional e tons auxiliares para status.
- Desktop/notebook priorizado, com responsividade para telas menores.
- Sem CDNs externas, sem Tailwind runtime e sem dependencias de build.

## Antes e depois

Antes:

- HTML/JS/CSS centralizados em `web/frontend/assets`.
- Pouca separacao de responsabilidades.
- Upload e tabelas com acabamento simples.
- Sem tela profissional de conversoes.

Depois:

- `src/components/ui`, `src/layouts`, `src/pages` e `src/styles` ativos em producao.
- Dashboard, ferramentas e conversoes renderizados pela nova SPA.
- Estados visuais explicitos: loading, vazio, erro, sucesso, progresso e download.
- Nenhum botao essencial fica sem handler.

## Prints

Este ambiente local nao possui browser/Node instalado para gerar screenshots automaticamente antes do deploy. Para validar visualmente:

1. Subir o sistema.
2. Abrir `http://127.0.0.1:8088/`.
3. Validar as telas:
   - `http://127.0.0.1:8088/`
   - `http://127.0.0.1:8088/pgdas`
   - `http://127.0.0.1:8088/balancete`
   - `http://127.0.0.1:8088/plano-contas`
   - `http://127.0.0.1:8088/layout-contas`
   - `http://127.0.0.1:8088/exportador`
   - `http://127.0.0.1:8088/folha`
   - `http://127.0.0.1:8088/conversoes`

Na VPS atual, a porta interna configurada e `127.0.0.1:8091`; com DNS configurado, a validacao deve ser feita pelo dominio `maiscont.zennitex.com.br`.

## Pontos pendentes reais

- Prints automatizados nao foram gerados localmente porque faltam ferramentas de browser neste ambiente.
- A validacao visual final deve ser feita no navegador apos o deploy, principalmente em notebook/desktop.
