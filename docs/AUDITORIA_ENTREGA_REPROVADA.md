# Auditoria da Entrega Reprovada

## O que foi prometido

- Migrar o backend principal para Go.
- Remover Supabase e Python do fluxo principal.
- Manter as telas e funções antigas.
- Entregar Docker, Podman, PostgreSQL proprio, deploy em VPS e workflow.
- Melhorar o visual para um produto profissional.
- Criar conversao de planilha para PDF e PDF para planilha.

## O que foi realmente feito antes desta correcao

- Backend Go, PostgreSQL, Docker/Podman, migrations, health/readiness e deploy foram criados.
- Rotas antigas foram preservadas.
- Frontend estatico foi criado, mas com layout simples demais.
- A camada visual continuou parecida com uma tela administrativa basica.
- Conversoes existiam de forma inicial, sem uma experiencia visual dedicada e sem cobertura suficiente.

## O que nao mudou no visual

- A estrutura de paginas ainda era proxima da versao anterior.
- Upload, tabelas e cards nao tinham acabamento suficiente.
- Nao havia design system real em `web/frontend/src`.
- A tela de conversao nao existia com fluxo proprio, preview, historico e avisos.

## Telas que continuavam ruins

- Dashboard: pouca hierarquia visual e pouca informacao operacional.
- Ferramentas antigas: upload simples, tabela basica e feedback fraco.
- Conversoes: nao havia uma tela profissional dedicada.

## Componentes refeitos nesta correcao

- Button
- Input
- Select
- Textarea
- Modal/Dialog/ConfirmDialog
- Table/DataTable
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

## Funcoes que exigiam revisao

- Upload/listagem/download das rotinas antigas.
- Validacao de extensao antes do upload.
- Estado de loading com timeout.
- Mensagens de erro visiveis.
- Planilha para PDF com fallback e aviso.
- PDF para planilha com deteccao de tabela e recusa clara de PDF escaneado.

## Conversoes que estavam ruins

- Planilha para PDF nao documentava estrategia nem limitacoes de preservacao.
- PDF para planilha nao devolvia preview para a interface.
- PDFs escaneados precisavam de erro claro para evitar planilha inutil.
- Faltavam fixtures e testes cobrindo casos basicos e negativos.

## Causa tecnica dos problemas

- O frontend anterior era uma SPA pequena sem separacao entre layout, componentes e paginas.
- As conversoes estavam acopladas ao fluxo inicial e sem relatorio tecnico.
- A validacao visual nao tinha evidencia documentada.
- A matriz de paridade misturava preservacao real com itens ainda pendentes de amostras reais.

## Plano objetivo de correcao aplicado

- Criar `web/frontend/src/components/ui`, `layouts`, `pages` e `styles` com arquivos usados em producao.
- Remover `web/frontend/assets/app.js` e `web/frontend/assets/styles.css` da versao antiga.
- Adicionar tela `/conversoes` com upload, opcoes, progresso, sucesso, erro, preview e historico.
- Manter endpoints antigos e acrescentar endpoints versionados de conversao.
- Implementar testes de conversao e fixtures em `testdata/conversions`.
- Atualizar Docker/Containerfile com LibreOffice e Poppler.
- Atualizar workflow para testar Go, conversores e sintaxe do frontend novo.
- Criar relatorios visual e tecnico de conversoes.
