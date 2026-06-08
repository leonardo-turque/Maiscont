import {
  Alert,
  Badge,
  Button,
  Card,
  DataTable,
  EmptyState,
  Icon,
  LoadingState,
  escapeHtml,
} from "../components/ui/index.js";

export function renderDashboard({ tools, files, filesState }) {
  const workTools = tools.filter(
    (tool) => tool.path !== "/" && tool.path !== "/conversoes",
  );
  const conversionTool = tools.find((tool) => tool.path === "/conversoes");
  const recentRows = (files || []).slice(0, 6);

  return `
    <div class="dashboard-hero">
      <section class="card hero-panel">
        <div class="hero-content">
          <p class="hero-kicker">Central operacional</p>
          <h2>Processamento contábil com uploads claros, histórico e downloads auditáveis.</h2>
          <p>Os módulos antigos foram mantidos e a interface agora separa rotina fiscal, relatórios e conversões críticas em fluxos objetivos.</p>
          <div class="metric-grid">
            <div class="metric"><strong>${workTools.length}</strong><span>rotinas preservadas</span></div>
            <div class="metric"><strong>2</strong><span>conversores novos</span></div>
            <div class="metric"><strong>${recentRows.length}</strong><span>arquivos recentes</span></div>
          </div>
        </div>
      </section>
      <section class="card operations-card">
        <div class="card-header compact"><div><h2>Saude da entrega</h2><p>Checagens visiveis para operação local e VPS.</p></div></div>
        <div class="card-body status-list">
          ${Alert({ title: "Backend Go ativo", message: "Health check e readiness ficam acessiveis no topo do servidor.", tone: "info", icon: "shield" })}
          ${Alert({ title: "Banco isolado", message: "PostgreSQL roda em rede privada do compose, sem porta publica.", tone: "info", icon: "database" })}
          ${Alert({ title: "Conversoes com aviso", message: "PDF escaneado nao gera planilha falsa; o sistema retorna erro claro sobre OCR.", tone: "warning", icon: "warning" })}
        </div>
      </section>
    </div>

    <div class="section-title">
      <div>
        <h2>Ferramentas principais</h2>
        <p>Atalhos para as funções antigas, agora com estados de upload e listagem revisados.</p>
      </div>
      ${conversionTool ? Button({ href: conversionTool.path, label: "Abrir conversoes", icon: "arrowRight", variant: "secondary" }) : ""}
    </div>

    <div class="tool-grid">
      ${workTools
        .map(
          (tool) => `
        <article class="card tool-card accent-${escapeHtml(tool.accent)}">
          <div class="tool-card-head">
            <span class="tool-symbol">${Icon(tool.icon)}</span>
            ${Badge(tool.output, "info")}
          </div>
          <h3>${escapeHtml(tool.title)}</h3>
          <p>${escapeHtml(tool.desc)}</p>
          <div class="tool-meta">
            ${Badge(tool.acceptLabel)}
            ${tool.multiple ? Badge("multiplos arquivos", "success") : Badge("arquivo unico")}
          </div>
          ${Button({ href: tool.path, label: "Abrir ferramenta", icon: "arrowRight" })}
        </article>
      `,
        )
        .join("")}
    </div>

    <div class="section-title spaced">
      <div>
        <h2>Arquivos recentes</h2>
        <p>Ultimos resultados gravados no volume persistente.</p>
      </div>
      ${Button({ id: "refreshFiles", label: "Atualizar lista", icon: "refresh", variant: "secondary" })}
    </div>
    ${renderRecentTable(recentRows, filesState)}
  `;
}

function renderRecentTable(rows, state) {
  if (state === "loading") {
    return LoadingState("Carregando arquivos gerados");
  }
  if (state === "error") {
    return EmptyState({
      title: "Nao foi possivel carregar a lista",
      message: "Verifique se o backend esta online e tente atualizar.",
      icon: "warning",
    });
  }
  if (!rows.length) {
    return EmptyState({
      title: "Nenhum resultado gravado ainda",
      message:
        "Processe um arquivo em qualquer ferramenta para ver o historico aqui.",
      icon: "archive",
    });
  }
  return DataTable({
    columns: [
      {
        label: "Arquivo",
        render: (row) =>
          `<div class="file-name">${Icon("file")}<strong>${escapeHtml(row.name)}</strong></div>`,
      },
      { label: "Gerado em", render: (row) => escapeHtml(row.date || "-") },
      {
        label: "Tamanho",
        render: (row) => formatBytes(row.sizeBytes || row.size_bytes || 0),
      },
      {
        label: "Acao",
        render: (row) =>
          Button({
            href: `/download/${encodeURIComponent(row.name)}`,
            label: "Download",
            icon: "download",
            variant: "secondary",
            attrs: { download: true },
          }),
      },
    ],
    rows,
    emptyMessage: "Nenhum arquivo recente",
  });
}

function formatBytes(value) {
  const size = Number(value) || 0;
  if (size < 1024) return `${size} B`;
  if (size < 1024 * 1024) return `${(size / 1024).toFixed(1)} KB`;
  return `${(size / 1024 / 1024).toFixed(1)} MB`;
}
