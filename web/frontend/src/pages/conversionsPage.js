import {
  Alert,
  Badge,
  Button,
  Card,
  DataTable,
  EmptyState,
  ErrorState,
  FileUploader,
  Icon,
  LoadingState,
  ProgressBar,
  Select,
  Toast,
  escapeHtml,
} from "../components/ui/index.js";

export function renderConversionsPage({ conversion }) {
  return `
    <div class="conversion-grid">
      ${renderSpreadsheetCard(conversion.spreadsheet)}
      ${renderPDFCard(conversion.pdf)}
    </div>

    <div class="section-title spaced">
      <div>
        <h2>Historico recente de conversoes</h2>
        <p>Status e downloads dos jobs criados nesta sessao.</p>
      </div>
      ${Button({ id: "clearConversionHistory", label: "Limpar historico", icon: "close", variant: "secondary" })}
    </div>
    ${renderHistory(conversion.history)}
  `;
}

export function attachConversionsPage({ state, actions }) {
  bindUploader("spreadsheetInput", (files) =>
    actions.setConversionFile("spreadsheet", files[0] || null),
  );
  bindUploader("pdfInput", (files) =>
    actions.setConversionFile("pdf", files[0] || null),
  );

  const spreadsheetButton = document.getElementById("runSpreadsheetConversion");
  const pdfButton = document.getElementById("runPDFConversion");
  const clearButton = document.getElementById("clearConversionHistory");

  if (spreadsheetButton) {
    spreadsheetButton.addEventListener("click", () => {
      if (!state.conversion.spreadsheet.file) {
        Toast("Selecione uma planilha para converter.", "error");
        return;
      }
      actions.convertSpreadsheet();
    });
  }
  if (pdfButton) {
    pdfButton.addEventListener("click", () => {
      if (!state.conversion.pdf.file) {
        Toast("Selecione um PDF para converter.", "error");
        return;
      }
      actions.convertPDF();
    });
  }
  if (clearButton) {
    clearButton.addEventListener("click", actions.clearConversionHistory);
  }

  document.querySelectorAll("[data-check-conversion]").forEach((button) => {
    button.addEventListener("click", () =>
      actions.checkConversion(button.dataset.checkConversion),
    );
  });
}

function renderSpreadsheetCard(state) {
  return Card({
    title: "Planilha para PDF",
    subtitle: "Converte XLSX, XLS, CSV ou ODS para PDF baixavel.",
    body: `
      ${FileUploader({
        id: "spreadsheetInput",
        title: "Enviar planilha",
        message: "Preserva dados, abas e formatacao basica quando viavel",
        accept: ".xlsx,.xls,.csv,.ods",
        multiple: false,
        icon: "filePlus",
      })}
      ${renderSelected(state.file)}
      <div class="form-grid">
        ${Select({
          id: "spreadsheetOrientation",
          label: "Orientacao",
          value: state.orientation,
          options: [
            { value: "auto", label: "Automatica" },
            { value: "P", label: "Retrato" },
            { value: "L", label: "Paisagem" },
          ],
        })}
        ${Select({
          id: "spreadsheetFit",
          label: "Ajuste de largura",
          value: state.fitToWidth ? "true" : "false",
          options: [
            { value: "true", label: "Ajustar quando viavel" },
            { value: "false", label: "Manter largura original" },
          ],
        })}
      </div>
      ${renderConversionState(state)}
      <div class="button-row">
        ${Button({ id: "runSpreadsheetConversion", label: state.status === "processing" ? "Convertendo" : "Gerar PDF", icon: "arrowRight", disabled: state.status === "processing" })}
      </div>
    `,
  });
}

function renderPDFCard(state) {
  return Card({
    title: "PDF para planilha",
    subtitle: "Extrai tabelas com texto para XLSX ou CSV.",
    body: `
      ${FileUploader({
        id: "pdfInput",
        title: "Enviar PDF",
        message: "PDFs escaneados retornam aviso sobre OCR",
        accept: ".pdf",
        multiple: false,
        icon: "files",
      })}
      ${renderSelected(state.file)}
      <div class="form-grid single">
        ${Select({
          id: "pdfOutput",
          label: "Formato de saida",
          value: state.output,
          options: [
            { value: "xlsx", label: "XLSX com abas" },
            { value: "csv", label: "CSV simples" },
          ],
        })}
      </div>
      ${Alert({
        title: "Limite tecnico claro",
        message:
          "PDF imagem ou escaneado precisa de OCR e nao gera planilha falsa.",
        tone: "warning",
        icon: "warning",
      })}
      ${renderConversionState(state)}
      ${renderPreview(state.job)}
      <div class="button-row">
        ${Button({ id: "runPDFConversion", label: state.status === "processing" ? "Extraindo" : "Extrair tabela", icon: "arrowRight", disabled: state.status === "processing" })}
      </div>
    `,
  });
}

function renderConversionState(state) {
  if (state.status === "idle") return "";
  if (state.status === "processing") {
    return `<div class="conversion-status">${ProgressBar(state.progress || 35)}${LoadingState("Processando conversao")}</div>`;
  }
  if (state.status === "error") {
    return `<div class="conversion-status">${ErrorState({ title: "Conversao nao concluida", message: state.message, icon: "warning" })}</div>`;
  }
  if (state.status === "success" && state.job) {
    return `<div class="conversion-status">${Alert({ title: "Conversao concluida", message: state.job.warning || state.message || "Arquivo pronto para download.", tone: state.job.warning ? "warning" : "info", icon: state.job.warning ? "warning" : "check" })}${Button({ href: state.job.downloadUrl, label: "Baixar arquivo", icon: "download", variant: "secondary", attrs: { download: true } })}</div>`;
  }
  return "";
}

function renderHistory(history) {
  if (!history.length) {
    return EmptyState({
      title: "Nenhuma conversao nesta sessao",
      message:
        "Converta uma planilha ou PDF para acompanhar status e downloads.",
      icon: "archive",
    });
  }
  return DataTable({
    columns: [
      {
        label: "Tipo",
        render: (row) =>
          Badge(
            row.type === "pdf-to-spreadsheet"
              ? "PDF para planilha"
              : "Planilha para PDF",
            "info",
          ),
      },
      {
        label: "Arquivo",
        render: (row) =>
          `<div class="file-name">${Icon("file")}<strong>${escapeHtml(row.filename || "-")}</strong></div>`,
      },
      { label: "Status", render: (row) => statusBadge(row.status) },
      { label: "Linhas", render: (row) => escapeHtml(row.rows || "-") },
      {
        label: "Acoes",
        render: (row) =>
          `<div class="table-actions">${Button({ label: "Status", icon: "refresh", variant: "secondary", attrs: { "data-check-conversion": row.id } })}${row.downloadUrl ? Button({ href: row.downloadUrl, label: "Download", icon: "download", variant: "secondary", attrs: { download: true } }) : ""}</div>`,
      },
    ],
    rows: history,
    emptyMessage: "Nenhuma conversao recente",
  });
}

function renderPreview(job) {
  if (!job || !Array.isArray(job.preview) || !job.preview.length) {
    return "";
  }
  const rows = job.preview.slice(1).map((row, index) => ({ index, row }));
  const headers = job.preview[0].map((header, index) => ({
    label: header || `Coluna ${index + 1}`,
    render: (item) => escapeHtml(item.row[index] || ""),
  }));
  return `<div class="preview-block"><div class="preview-title"><strong>Previa extraida</strong><span>${escapeHtml(job.rows || 0)} linhas detectadas</span></div>${DataTable({ columns: headers, rows, emptyMessage: "Sem previa" })}</div>`;
}

function renderSelected(file) {
  if (!file) {
    return '<div class="selected-files compact"><span class="visually-muted">Nenhum arquivo selecionado.</span></div>';
  }
  return `<div class="selected-files compact"><ul><li>${Icon("file")}<span>${escapeHtml(file.name)}</span><small>${formatBytes(file.size)}</small></li></ul></div>`;
}

function bindUploader(id, callback) {
  const input = document.getElementById(id);
  const drop = document.getElementById(`${id}Drop`);
  if (!input || !drop) return;
  ["dragenter", "dragover"].forEach((eventName) => {
    drop.addEventListener(eventName, (event) => {
      event.preventDefault();
      drop.classList.add("dragging");
    });
  });
  ["dragleave", "drop"].forEach((eventName) => {
    drop.addEventListener(eventName, (event) => {
      event.preventDefault();
      drop.classList.remove("dragging");
    });
  });
  drop.addEventListener("drop", (event) =>
    callback(Array.from(event.dataTransfer.files || [])),
  );
  input.addEventListener("change", (event) =>
    callback(Array.from(event.target.files || [])),
  );
}

function statusBadge(status) {
  if (status === "completed") return Badge("concluido", "success");
  if (status === "failed") return Badge("falhou", "warning");
  return Badge("processando", "info");
}

function formatBytes(value) {
  const size = Number(value) || 0;
  if (size < 1024) return `${size} B`;
  if (size < 1024 * 1024) return `${(size / 1024).toFixed(1)} KB`;
  return `${(size / 1024 / 1024).toFixed(1)} MB`;
}
