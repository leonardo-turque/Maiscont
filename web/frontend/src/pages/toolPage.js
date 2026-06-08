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
  Toast,
  escapeHtml,
} from "../components/ui/index.js";

export function renderToolPage({ tool, files, filesState, uploadState }) {
  const matching = (files || []).filter((file) =>
    String(file.name || "").includes(tool.filter),
  );
  return `
    <div class="tool-layout">
      ${Card({
        title: tool.title,
        subtitle: tool.desc,
        body: `
          <div class="tool-summary">
            <span class="tool-symbol large">${Icon(tool.icon)}</span>
            <div>
              <strong>Entrada aceita</strong>
              <p>${escapeHtml(tool.acceptLabel)} ${tool.multiple ? "com seleção multipla." : "em arquivo unico."}</p>
            </div>
          </div>
          ${FileUploader({
            id: "legacyFileInput",
            title: "Solte os arquivos aqui",
            message: "Clique ou arraste para iniciar o processamento",
            accept: tool.accept,
            multiple: tool.multiple,
            icon: "upload",
          })}
          <div class="selected-files" id="selectedFiles">${renderSelectedFiles(uploadState.files)}</div>
          <div class="conversion-status">
            ${uploadState.status === "uploading" ? ProgressBar(uploadState.progress) : ""}
            ${uploadState.status === "error" ? ErrorState({ title: "Falha no processamento", message: uploadState.message, icon: "warning" }) : ""}
            ${uploadState.status === "success" ? Alert({ title: "Arquivo gerado", message: uploadState.message, tone: "info", icon: "check" }) : ""}
          </div>
          <div class="button-row">
            ${Button({ id: "processLegacy", label: uploadState.status === "uploading" ? "Processando" : "Processar arquivos", icon: "upload", disabled: uploadState.status === "uploading" })}
            ${Button({ id: "clearLegacy", label: "Limpar seleção", icon: "close", variant: "secondary", disabled: uploadState.status === "uploading" })}
          </div>
          ${Alert({
            title: "Sem loading infinito",
            message:
              "Toda chamada possui timeout e retorna mensagem visivel se o servidor nao responder.",
            tone: "info",
            icon: "info",
          })}
        `,
      })}

      ${Card({
        title: "Resultados desta rotina",
        subtitle: "Arquivos gerados e prontos para download.",
        actions: Button({
          id: "refreshFiles",
          label: "Atualizar",
          icon: "refresh",
          variant: "secondary",
        }),
        body: renderFilesTable(matching, filesState),
      })}
    </div>
  `;
}

export function attachToolPage({ tool, state, actions }) {
  const input = document.getElementById("legacyFileInput");
  const drop = document.getElementById("legacyFileInputDrop");
  const processButton = document.getElementById("processLegacy");
  const clearButton = document.getElementById("clearLegacy");
  const refreshButton = document.getElementById("refreshFiles");

  if (drop && input) {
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
    drop.addEventListener("drop", (event) => {
      actions.setLegacyFiles(Array.from(event.dataTransfer.files || []));
    });
    input.addEventListener("change", (event) => {
      actions.setLegacyFiles(Array.from(event.target.files || []));
    });
  }

  if (processButton) {
    processButton.addEventListener("click", () => {
      if (!state.upload.files.length) {
        Toast("Selecione ao menos um arquivo antes de processar.", "error");
        return;
      }
      actions.uploadLegacy(tool);
    });
  }
  if (clearButton) {
    clearButton.addEventListener("click", () => actions.setLegacyFiles([]));
  }
  if (refreshButton) {
    refreshButton.addEventListener("click", actions.loadFiles);
  }
}

function renderFilesTable(rows, state) {
  if (state === "loading") {
    return LoadingState("Carregando resultados");
  }
  if (state === "error") {
    return ErrorState({
      title: "Lista indisponivel",
      message: "Nao foi possivel buscar os arquivos gerados.",
      icon: "warning",
    });
  }
  if (!rows.length) {
    return EmptyState({
      title: "Nenhum resultado desta rotina",
      message: "Depois do processamento, o arquivo aparece aqui.",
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
      { label: "Data", render: (row) => escapeHtml(row.date || "-") },
      {
        label: "Tipo",
        render: (row) => Badge(row.kind || extension(row.name)),
      },
      {
        label: "Download",
        render: (row) =>
          Button({
            href: `/download/${encodeURIComponent(row.name)}`,
            label: "Baixar",
            icon: "download",
            variant: "secondary",
            attrs: { download: true },
          }),
      },
    ],
    rows,
    emptyMessage: "Nenhum arquivo desta rotina",
  });
}

function renderSelectedFiles(files = []) {
  if (!files.length) {
    return '<span class="visually-muted">Nenhum arquivo selecionado.</span>';
  }
  return `<ul>${files.map((file) => `<li>${Icon("file")}<span>${escapeHtml(file.name)}</span><small>${formatBytes(file.size)}</small></li>`).join("")}</ul>`;
}

function extension(name = "") {
  const parts = String(name).split(".");
  return parts.length > 1 ? parts.pop().toUpperCase() : "arquivo";
}

function formatBytes(value) {
  const size = Number(value) || 0;
  if (size < 1024) return `${size} B`;
  if (size < 1024 * 1024) return `${(size / 1024).toFixed(1)} KB`;
  return `${(size / 1024 / 1024).toFixed(1)} MB`;
}
