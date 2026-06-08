export function escapeHtml(value) {
  return String(value ?? "").replace(
    /[&<>"']/g,
    (char) =>
      ({
        "&": "&amp;",
        "<": "&lt;",
        ">": "&gt;",
        '"': "&quot;",
        "'": "&#039;",
      })[char],
  );
}

function attrString(attrs = {}) {
  return Object.entries(attrs)
    .filter(
      ([, value]) => value !== false && value !== undefined && value !== null,
    )
    .map(([key, value]) =>
      value === true
        ? escapeHtml(key)
        : `${escapeHtml(key)}="${escapeHtml(value)}"`,
    )
    .join(" ");
}

export function Icon(name) {
  const paths = {
    activity: '<path d="M3 12h4l2-7 4 14 2-7h6"/>',
    archive: '<path d="M3 7h18"/><path d="M5 7v12h14V7"/><path d="M9 11h6"/>',
    arrowRight: '<path d="M5 12h14"/><path d="m13 6 6 6-6 6"/>',
    barChart:
      '<path d="M4 19V5"/><path d="M4 19h16"/><path d="M8 16V9"/><path d="M13 16V6"/><path d="M18 16v-4"/>',
    check: '<path d="m5 12 4 4L19 6"/>',
    chevronDown: '<path d="m6 9 6 6 6-6"/>',
    close: '<path d="M18 6 6 18"/><path d="m6 6 12 12"/>',
    database:
      '<ellipse cx="12" cy="5" rx="8" ry="3"/><path d="M4 5v6c0 1.7 3.6 3 8 3s8-1.3 8-3V5"/><path d="M4 11v6c0 1.7 3.6 3 8 3s8-1.3 8-3v-6"/>',
    download:
      '<path d="M12 3v12"/><path d="m7 10 5 5 5-5"/><path d="M5 21h14"/>',
    file: '<path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/><path d="M14 2v6h6"/>',
    filePlus:
      '<path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/><path d="M14 2v6h6"/><path d="M12 18v-6"/><path d="M9 15h6"/>',
    files:
      '<path d="M16 6H8a2 2 0 0 0-2 2v12"/><path d="M10 2h6l4 4v10a2 2 0 0 1-2 2h-8a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2z"/><path d="M16 2v4h4"/>',
    filter: '<path d="M3 5h18"/><path d="M6 12h12"/><path d="M10 19h4"/>',
    home: '<path d="m3 11 9-8 9 8"/><path d="M5 10v10h14V10"/><path d="M9 20v-6h6v6"/>',
    info: '<circle cx="12" cy="12" r="9"/><path d="M12 11v5"/><path d="M12 8h.01"/>',
    menu: '<path d="M4 6h16"/><path d="M4 12h16"/><path d="M4 18h16"/>',
    refresh: '<path d="M20 12a8 8 0 1 1-2.34-5.66"/><path d="M20 4v6h-6"/>',
    search: '<circle cx="11" cy="11" r="7"/><path d="m20 20-3.5-3.5"/>',
    settings:
      '<path d="M12 15.5A3.5 3.5 0 1 0 12 8a3.5 3.5 0 0 0 0 7.5z"/><path d="M19.4 15a1.7 1.7 0 0 0 .34 1.88l.06.06a2 2 0 1 1-2.83 2.83l-.06-.06A1.7 1.7 0 0 0 15 19.4a1.7 1.7 0 0 0-1 .6 1.7 1.7 0 0 0-.4 1.1V21a2 2 0 1 1-4 0v-.09A1.7 1.7 0 0 0 8.6 19a1.7 1.7 0 0 0-1.88.34l-.06.06a2 2 0 1 1-2.83-2.83l.06-.06A1.7 1.7 0 0 0 4.6 15a1.7 1.7 0 0 0-.6-1 1.7 1.7 0 0 0-1.1-.4H3a2 2 0 1 1 0-4h.09A1.7 1.7 0 0 0 5 8.6a1.7 1.7 0 0 0-.34-1.88l-.06-.06a2 2 0 1 1 2.83-2.83l.06.06A1.7 1.7 0 0 0 9 4.6a1.7 1.7 0 0 0 1-.6 1.7 1.7 0 0 0 .4-1.1V3a2 2 0 1 1 4 0v.09A1.7 1.7 0 0 0 15.4 5a1.7 1.7 0 0 0 1.88-.34l.06-.06a2 2 0 1 1 2.83 2.83l-.06.06A1.7 1.7 0 0 0 19.4 9c.36.2.65.5.85.86.2.35.3.75.3 1.14s-.1.79-.3 1.14c-.2.36-.49.66-.85.86z"/>',
    shield: '<path d="M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10z"/>',
    upload: '<path d="M12 15V3"/><path d="m7 8 5-5 5 5"/><path d="M5 21h14"/>',
    warning:
      '<path d="m12 3 10 18H2L12 3z"/><path d="M12 9v5"/><path d="M12 17h.01"/>',
  };
  return `<svg class="icon" viewBox="0 0 24 24" aria-hidden="true" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">${paths[name] || paths.file}</svg>`;
}

export function Button({
  id,
  label,
  icon,
  variant = "primary",
  type = "button",
  className = "",
  disabled = false,
  href = "",
  attrs = {},
}) {
  const classes = ["button", variant !== "primary" ? variant : "", className]
    .filter(Boolean)
    .join(" ");
  const body = `${icon ? Icon(icon) : ""}<span>${escapeHtml(label)}</span>`;
  const fullAttrs = attrString({
    id,
    class: classes,
    type,
    disabled,
    ...attrs,
  });
  if (href) {
    return `<a ${attrString({ id, href, class: classes, ...attrs })}>${body}</a>`;
  }
  return `<button ${fullAttrs}>${body}</button>`;
}

export function Input({
  id,
  label,
  type = "text",
  value = "",
  placeholder = "",
  attrs = {},
}) {
  return `<label class="field" for="${escapeHtml(id)}"><span>${escapeHtml(label)}</span><input class="input" id="${escapeHtml(id)}" type="${escapeHtml(type)}" value="${escapeHtml(value)}" placeholder="${escapeHtml(placeholder)}" ${attrString(attrs)}></label>`;
}

export function Select({ id, label, options = [], value = "", attrs = {} }) {
  const optionHtml = options
    .map((option) => {
      const optionValue = typeof option === "string" ? option : option.value;
      const optionLabel = typeof option === "string" ? option : option.label;
      return `<option value="${escapeHtml(optionValue)}" ${optionValue === value ? "selected" : ""}>${escapeHtml(optionLabel)}</option>`;
    })
    .join("");
  return `<label class="field" for="${escapeHtml(id)}"><span>${escapeHtml(label)}</span><select class="select" id="${escapeHtml(id)}" ${attrString(attrs)}>${optionHtml}</select></label>`;
}

export function Textarea({
  id,
  label,
  value = "",
  placeholder = "",
  attrs = {},
}) {
  return `<label class="field" for="${escapeHtml(id)}"><span>${escapeHtml(label)}</span><textarea class="textarea" id="${escapeHtml(id)}" placeholder="${escapeHtml(placeholder)}" ${attrString(attrs)}>${escapeHtml(value)}</textarea></label>`;
}

export function Card({
  title = "",
  subtitle = "",
  actions = "",
  body = "",
  className = "",
}) {
  const header =
    title || subtitle || actions
      ? `<div class="card-header"><div>${title ? `<h2>${escapeHtml(title)}</h2>` : ""}${subtitle ? `<p>${escapeHtml(subtitle)}</p>` : ""}</div>${actions}</div>`
      : "";
  return `<section class="card ${escapeHtml(className)}">${header}<div class="card-body">${body}</div></section>`;
}

export function Badge(label, tone = "") {
  return `<span class="badge ${escapeHtml(tone)}">${escapeHtml(label)}</span>`;
}

export function Alert({ title, message, tone = "info", icon = "info" }) {
  return `<div class="alert ${escapeHtml(tone)}">${Icon(icon)}<div><strong>${escapeHtml(title)}</strong><span>${escapeHtml(message)}</span></div></div>`;
}

export function ProgressBar(value = 0) {
  const normalized = Math.max(0, Math.min(100, Number(value) || 0));
  return `<div class="progress" role="progressbar" aria-valuemin="0" aria-valuemax="100" aria-valuenow="${normalized}"><span style="width:${normalized}%"></span></div>`;
}

export function LoadingState(message = "Carregando dados") {
  return `<div class="state loading-state"><span class="spinner"></span><strong>${escapeHtml(message)}</strong></div>`;
}

export function EmptyState({
  title = "Nenhum registro encontrado",
  message = "Quando houver dados, eles aparecem aqui.",
  icon = "archive",
} = {}) {
  return `<div class="state empty-state">${Icon(icon)}<strong>${escapeHtml(title)}</strong><span>${escapeHtml(message)}</span></div>`;
}

export function ErrorState({
  title = "Não foi possível carregar",
  message = "Tente novamente em instantes.",
  icon = "warning",
} = {}) {
  return `<div class="state error-state">${Icon(icon)}<strong>${escapeHtml(title)}</strong><span>${escapeHtml(message)}</span></div>`;
}

export function Tabs(items = [], active = "") {
  return `<div class="tabs" role="tablist">${items.map((item) => `<button class="tab ${item.value === active ? "active" : ""}" type="button" data-tab="${escapeHtml(item.value)}">${escapeHtml(item.label)}</button>`).join("")}</div>`;
}

export function FileUploader({
  id,
  title,
  message,
  accept = "",
  multiple = false,
  icon = "upload",
}) {
  return `<div class="file-uploader" id="${escapeHtml(id)}Drop"><input id="${escapeHtml(id)}" type="file" accept="${escapeHtml(accept)}" ${multiple ? "multiple" : ""}><div class="file-uploader-content">${Icon(icon)}<strong>${escapeHtml(title)}</strong><span>${escapeHtml(message)}</span><small>${escapeHtml(accept.replaceAll(",", ", ") || "Arquivo")}</small></div></div>`;
}

export function DataTable({
  columns = [],
  rows = [],
  emptyMessage = "Nenhum arquivo encontrado",
}) {
  if (!rows.length) {
    return `<div class="table-shell">${EmptyState({ title: emptyMessage, message: "Use o upload ou atualize a listagem.", icon: "archive" })}</div>`;
  }
  const head = columns
    .map((column) => `<th>${escapeHtml(column.label)}</th>`)
    .join("");
  const body = rows
    .map(
      (row) =>
        `<tr>${columns
          .map((column) => {
            const value = column.render
              ? column.render(row)
              : escapeHtml(row[column.key] ?? "");
            return `<td>${value}</td>`;
          })
          .join("")}</tr>`,
    )
    .join("");
  return `<div class="table-shell"><div class="table-scroll"><table class="data-table"><thead><tr>${head}</tr></thead><tbody>${body}</tbody></table></div></div>`;
}

export const Table = DataTable;

export function Modal({ id = "modal", title = "", body = "", footer = "" }) {
  return `<div class="modal-backdrop" id="${escapeHtml(id)}"><div class="modal" role="dialog" aria-modal="true"><div class="modal-header"><h2>${escapeHtml(title)}</h2>${Button({ label: "Fechar", icon: "close", variant: "secondary", className: "icon-only", attrs: { "data-modal-close": id } })}</div><div class="modal-body">${body}</div><div class="modal-footer">${footer}</div></div></div>`;
}

export function Dialog(options) {
  return Modal(options);
}

export function ConfirmDialog({
  id = "confirmDialog",
  title,
  message,
  confirmLabel = "Confirmar",
  cancelLabel = "Cancelar",
}) {
  return Modal({
    id,
    title,
    body: `<p>${escapeHtml(message)}</p>`,
    footer: `${Button({ label: cancelLabel, variant: "secondary", attrs: { "data-modal-close": id } })}${Button({ label: confirmLabel, icon: "check", attrs: { "data-confirm": id } })}`,
  });
}

export function Dropdown({ id, label, items = [] }) {
  return `<div class="dropdown" id="${escapeHtml(id)}"><button class="button secondary" type="button" data-dropdown="${escapeHtml(id)}"><span>${escapeHtml(label)}</span>${Icon("chevronDown")}</button><div class="dropdown-menu">${items.map((item) => `<button type="button" data-action="${escapeHtml(item.action)}">${escapeHtml(item.label)}</button>`).join("")}</div></div>`;
}

export function Sidebar({ tools = [], currentPath = "/" }) {
  const primary = tools.filter((tool) => tool.group !== "Sistema");
  const system = tools.filter((tool) => tool.group === "Sistema");
  const section = (title, items) =>
    `<div class="nav-section">${escapeHtml(title)}</div><nav class="nav">${items.map((tool) => `<a class="nav-link ${tool.path === currentPath ? "active" : ""}" href="${escapeHtml(tool.path)}"><span class="nav-icon">${Icon(tool.icon)}</span><span><strong>${escapeHtml(tool.title)}</strong><small>${escapeHtml(tool.caption || tool.group || "")}</small></span>${tool.badge ? Badge(tool.badge, "info") : ""}</a>`).join("")}</nav>`;
  return `<aside class="sidebar" id="sidebar"><div class="brand"><span class="brand-mark">MC</span><span><strong>MaisCont PRO</strong><small>Operação fiscal</small></span></div>${section("Ferramentas", primary)}${section("Sistema", system)}<div class="sidebar-footer"><span>Go + PostgreSQL</span><span>Ambiente isolado por dominio</span></div></aside>`;
}

export function Topbar({ title, subtitle, eyebrow = "", actions = "" }) {
  return `<header class="topbar"><button class="button secondary mobile-menu icon-only" type="button" id="menuButton" aria-label="Abrir menu">${Icon("menu")}</button><div><p class="page-eyebrow">${escapeHtml(eyebrow)}</p><h1 class="page-title">${escapeHtml(title)}</h1><p class="page-subtitle">${escapeHtml(subtitle)}</p></div><div class="topbar-actions">${actions}</div></header>`;
}

export function PageHeader({ title, subtitle, eyebrow = "", actions = "" }) {
  return `<div class="page-header"><div><p class="page-eyebrow">${escapeHtml(eyebrow)}</p><h1 class="page-title">${escapeHtml(title)}</h1><p class="page-subtitle">${escapeHtml(subtitle)}</p></div>${actions}</div>`;
}

export function Toast(message, tone = "success") {
  const root = document.getElementById("toast-root");
  if (!root) return;
  const node = document.createElement("div");
  node.className = `toast ${tone}`;
  node.textContent = message;
  root.appendChild(node);
  window.setTimeout(() => node.remove(), 4200);
}
