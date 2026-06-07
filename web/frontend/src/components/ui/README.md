# UI Components

O frontend atual é uma aplicação estática sem etapa de build. Os componentes visuais equivalentes estão implementados por classes e estruturas em:

- `web/frontend/index.html`
- `web/frontend/assets/styles.css`
- `web/frontend/assets/app.js`

Mapa do mini design system:

- Button: `.button`, `.icon-button`
- Input: `<input type="file">` dentro de `.dropzone`
- Select: reservado para evolução; não existia no legado
- Modal: reservado para evolução; não existia no legado
- Table: `.table-wrap`, `table`, `th`, `td`
- Card: `.panel`, `.tool-card`
- Badge: `.api-status`
- Alert/Toast: `.toast`
- Sidebar: `.sidebar`, `.nav`
- Topbar: `.topbar`
- PageHeader: `.eyebrow`, `h1`
- LoadingState: linhas de tabela e toast de processamento
- EmptyState: linhas vazias nas tabelas
- ErrorState: toast e mensagens de tabela

Esta pasta existe para documentar e organizar a evolução futura para componentes reais caso o frontend seja migrado para Vite/React/Vue/Svelte. O runtime de produção não depende de arquivos desta pasta.
