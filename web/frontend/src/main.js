import { AppLayout } from './layouts/AppLayout.js';
import { Toast } from './components/ui/index.js';
import { renderDashboard } from './pages/dashboard.js';
import { attachToolPage, renderToolPage } from './pages/toolPage.js';
import { attachConversionsPage, renderConversionsPage } from './pages/conversionsPage.js';

const tools = [
  { path: '/', icon: 'home', title: 'Dashboard', caption: 'Visao geral', group: 'Sistema', eyebrow: 'Painel', subtitle: 'Visao consolidada das rotinas e arquivos gerados.' },
  { path: '/pgdas', icon: 'file', title: 'PGDAS-D', caption: 'Simples Nacional', group: 'Fiscal', desc: 'Extrai receitas, debitos e periodo de PDFs PGDAS-D.', endpoint: '/upload', field: 'files', multiple: true, accept: '.pdf', acceptLabel: 'PDF', filter: 'PGDAS', output: 'XLSX', accent: 'cyan' },
  { path: '/balancete', icon: 'barChart', title: 'Balancetes', caption: 'Consolidacao', group: 'Contabil', desc: 'Converte balancetes analiticos em planilha consolidada.', endpoint: '/upload-balancete', field: 'files', multiple: true, accept: '.pdf', acceptLabel: 'PDF', filter: 'Balancete', output: 'XLSX', accent: 'green' },
  { path: '/plano-contas', icon: 'database', title: 'Plano de Contas', caption: 'Mapeamento', group: 'Contabil', desc: 'Mapeia contas analiticas, niveis e descricoes a partir de PDF.', endpoint: '/upload-plano', field: 'files', multiple: true, accept: '.pdf', acceptLabel: 'PDF', filter: 'Plano_Contas', output: 'XLSX', accent: 'blue' },
  { path: '/layout-contas', icon: 'files', title: 'Relatorio Plano', caption: 'PDF final', group: 'Relatorios', desc: 'Gera PDF visual do plano de contas a partir de CSV ou XLSX.', endpoint: '/upload-layout-contas', field: 'files', multiple: false, accept: '.csv,.xlsx', acceptLabel: 'CSV ou XLSX', filter: 'Relatorio_Plano', output: 'PDF', accent: 'amber' },
  { path: '/exportador', icon: 'archive', title: 'Exportador TXT', caption: 'Layout fixo', group: 'Exportacao', desc: 'Gera layout posicional contabil com campos fixos.', endpoint: '/upload-exportador', field: 'file', multiple: false, accept: '.csv,.xlsx', acceptLabel: 'CSV ou XLSX', filter: 'EXPORTADO', output: 'TXT', accent: 'teal' },
  { path: '/folha', icon: 'activity', title: 'Folha & RH', caption: 'Eventos', group: 'RH', desc: 'Extrai eventos de folha de PDFs, CSV ou XLSX.', endpoint: '/upload-folha', field: 'files', multiple: true, accept: '.pdf,.csv,.xlsx', acceptLabel: 'PDF, CSV ou XLSX', filter: 'Relatorio_Folha', output: 'XLSX', accent: 'indigo' },
  { path: '/conversoes', icon: 'refresh', title: 'Conversoes', caption: 'Arquivos', group: 'Conversao', desc: 'Converte planilhas para PDF e PDFs com tabela para planilha.', badge: 'novo', output: 'PDF/XLSX', accent: 'red' }
];

const routes = {
  '/': { path: '/', title: 'Dashboard', eyebrow: 'MaisCont PRO', subtitle: 'Rotinas contabeis preservadas com interface nova e backend Go.' },
  '/pgdas': { path: '/pgdas', title: 'PGDAS-D', eyebrow: 'Fiscal', subtitle: 'Upload multiplo de PDFs PGDAS-D e geracao de planilha XLSX.' },
  '/balancete': { path: '/balancete', title: 'Balancetes', eyebrow: 'Contabil', subtitle: 'Consolide balancetes analiticos em uma planilha padronizada.' },
  '/plano-contas': { path: '/plano-contas', title: 'Plano de Contas', eyebrow: 'Contabil', subtitle: 'Extraia contas analiticas, niveis e descricoes a partir de PDFs.' },
  '/layout-contas': { path: '/layout-contas', title: 'Relatorio Plano', eyebrow: 'Relatorios', subtitle: 'Gere PDF visual do plano de contas a partir de CSV ou XLSX.' },
  '/exportador': { path: '/exportador', title: 'Exportador TXT', eyebrow: 'Exportacao', subtitle: 'Transforme CSV/XLSX em arquivo TXT contabil de largura fixa.' },
  '/folha': { path: '/folha', title: 'Folha & RH', eyebrow: 'RH', subtitle: 'Extraia eventos de folha a partir de PDF, CSV ou XLSX.' },
  '/conversoes': { path: '/conversoes', title: 'Conversoes de arquivos', eyebrow: 'Conversao', subtitle: 'Planilha para PDF e PDF com tabela para XLSX ou CSV.' },
  '/conversions': { path: '/conversoes', title: 'Conversoes de arquivos', eyebrow: 'Conversao', subtitle: 'Planilha para PDF e PDF com tabela para XLSX ou CSV.' }
};

const state = {
  health: 'checking',
  files: [],
  filesState: 'idle',
  upload: {
    files: [],
    status: 'idle',
    progress: 0,
    message: ''
  },
  conversion: {
    spreadsheet: {
      file: null,
      status: 'idle',
      progress: 0,
      message: '',
      job: null,
      orientation: 'auto',
      fitToWidth: true
    },
    pdf: {
      file: null,
      status: 'idle',
      progress: 0,
      message: '',
      job: null,
      output: 'xlsx'
    },
    history: []
  }
};

const root = document.getElementById('root');

const actions = {
  async loadFiles() {
    state.filesState = 'loading';
    renderContent();
    try {
      state.files = await fetchJSON('/list-files');
      state.filesState = 'ready';
    } catch (error) {
      state.filesState = 'error';
      Toast(error.message || 'Nao foi possivel listar arquivos.', 'error');
    }
    renderContent();
  },

  setLegacyFiles(files) {
    const tool = currentTool();
    const selected = files.filter(file => accepted(file.name, tool.accept));
    if (selected.length !== files.length) {
      Toast(`Formato invalido. Use ${tool.acceptLabel}.`, 'error');
    }
    state.upload.files = tool.multiple ? selected : selected.slice(0, 1);
    state.upload.status = 'idle';
    state.upload.progress = 0;
    state.upload.message = '';
    renderContent();
  },

  async uploadLegacy(tool) {
    const files = state.upload.files;
    if (!files.length) return;
    state.upload.status = 'uploading';
    state.upload.progress = 28;
    state.upload.message = '';
    renderContent();

    try {
      const form = new FormData();
      files.forEach(file => form.append(tool.field, file));
      const payload = await fetchJSON(tool.endpoint, { method: 'POST', body: form, timeout: 180000 });
      if (!payload.success) {
        throw new Error(payload.error || 'Falha no processamento.');
      }
      state.upload.status = 'success';
      state.upload.progress = 100;
      state.upload.message = payload.filename;
      state.upload.files = [];
      Toast(`Arquivo gerado: ${payload.filename}`, 'success');
      await actions.loadFiles();
    } catch (error) {
      state.upload.status = 'error';
      state.upload.progress = 0;
      state.upload.message = error.message || 'Erro ao processar arquivo.';
      Toast(state.upload.message, 'error');
      renderContent();
    }
  },

  setConversionFile(kind, file) {
    const target = state.conversion[kind];
    const accept = kind === 'spreadsheet' ? '.xlsx,.xls,.csv,.ods' : '.pdf';
    if (file && !accepted(file.name, accept)) {
      Toast(kind === 'spreadsheet' ? 'Envie XLSX, XLS, CSV ou ODS.' : 'Envie um PDF valido.', 'error');
      return;
    }
    target.file = file;
    target.status = 'idle';
    target.progress = 0;
    target.message = '';
    target.job = null;
    renderContent();
  },

  async convertSpreadsheet() {
    const target = state.conversion.spreadsheet;
    target.orientation = document.getElementById('spreadsheetOrientation')?.value || 'auto';
    target.fitToWidth = (document.getElementById('spreadsheetFit')?.value || 'true') === 'true';
    target.status = 'processing';
    target.progress = 35;
    target.message = '';
    renderContent();

    const form = new FormData();
    form.append('file', target.file);
    form.append('orientation', target.orientation);
    form.append('fitToWidth', String(target.fitToWidth));
    await runConversion('/api/v1/conversions/spreadsheet-to-pdf', form, target);
  },

  async convertPDF() {
    const target = state.conversion.pdf;
    target.output = document.getElementById('pdfOutput')?.value || 'xlsx';
    target.status = 'processing';
    target.progress = 35;
    target.message = '';
    renderContent();

    const form = new FormData();
    form.append('file', target.file);
    form.append('output', target.output);
    await runConversion('/api/v1/conversions/pdf-to-spreadsheet', form, target);
  },

  async checkConversion(id) {
    try {
      const job = await fetchJSON(`/api/v1/conversions/${encodeURIComponent(id)}/status`);
      upsertHistory(job);
      Toast('Status atualizado.', 'success');
      renderContent();
    } catch (error) {
      Toast(error.message || 'Nao foi possivel consultar status.', 'error');
    }
  },

  clearConversionHistory() {
    state.conversion.history = [];
    renderContent();
  }
};

function renderShell() {
  const route = currentRoute();
  root.innerHTML = AppLayout({ tools, route, health: state.health });
  bindShellEvents();
  renderContent();
}

function renderContent() {
  const app = document.getElementById('app');
  if (!app) return;
  const route = currentRoute();
  const tool = currentTool();

  if (route.path === '/') {
    app.innerHTML = renderDashboard({ tools, files: state.files, filesState: state.filesState });
    document.getElementById('refreshFiles')?.addEventListener('click', actions.loadFiles);
    return;
  }

  if (route.path === '/conversoes') {
    app.innerHTML = renderConversionsPage({ conversion: state.conversion });
    attachConversionsPage({ state, actions });
    return;
  }

  app.innerHTML = renderToolPage({ tool, files: state.files, filesState: state.filesState, uploadState: state.upload });
  attachToolPage({ tool, state, actions });
}

function bindShellEvents() {
  document.getElementById('menuButton')?.addEventListener('click', () => toggleSidebar(true));
  document.getElementById('sidebarScrim')?.addEventListener('click', () => toggleSidebar(false));
  document.getElementById('refreshRoute')?.addEventListener('click', () => {
    checkHealth();
    actions.loadFiles();
  });
}

function toggleSidebar(open) {
  document.getElementById('sidebar')?.classList.toggle('open', open);
  document.getElementById('sidebarScrim')?.classList.toggle('open', open);
}

async function runConversion(endpoint, form, target) {
  try {
    const job = await fetchJSON(endpoint, { method: 'POST', body: form, timeout: 180000 });
    if (job.status === 'failed' || job.error) {
      throw new Error(job.message || job.error || 'Conversao nao concluida.');
    }
    target.status = 'success';
    target.progress = 100;
    target.job = job;
    target.message = job.filename || 'Arquivo gerado.';
    upsertHistory(job);
    Toast('Conversao concluida.', 'success');
    await actions.loadFiles();
  } catch (error) {
    target.status = 'error';
    target.progress = 0;
    target.message = error.message || 'Erro na conversao.';
    Toast(target.message, 'error');
    renderContent();
  }
}

function upsertHistory(job) {
  if (!job || !job.id) return;
  const index = state.conversion.history.findIndex(item => item.id === job.id);
  if (index >= 0) {
    state.conversion.history[index] = job;
  } else {
    state.conversion.history.unshift(job);
  }
  state.conversion.history = state.conversion.history.slice(0, 8);
}

async function checkHealth() {
  state.health = 'checking';
  renderShell();
  try {
    await fetchJSON('/health', { timeout: 5000 });
    state.health = 'ok';
  } catch (error) {
    state.health = 'fail';
  }
  renderShell();
}

function currentPath() {
  const path = window.location.pathname.replace(/\/$/, '') || '/';
  return path === '/conversions' ? '/conversoes' : path;
}

function currentRoute() {
  return routes[currentPath()] || routes['/'];
}

function currentTool() {
  return tools.find(tool => tool.path === currentRoute().path) || tools[0];
}

function accepted(name, accept) {
  if (!accept) return true;
  const lower = String(name || '').toLowerCase();
  return accept.split(',').map(item => item.trim().toLowerCase()).some(ext => lower.endsWith(ext));
}

async function fetchJSON(url, options = {}) {
  const timeout = options.timeout || 30000;
  const controller = new AbortController();
  const timer = window.setTimeout(() => controller.abort(), timeout);
  try {
    const response = await fetch(url, {
      ...options,
      signal: controller.signal,
      cache: options.cache || 'no-store'
    });
    const contentType = response.headers.get('content-type') || '';
    const payload = contentType.includes('application/json') ? await response.json() : await response.text();
    if (!response.ok) {
      const message = typeof payload === 'object' ? (payload.error || payload.message) : payload;
      throw new Error(message || `Erro HTTP ${response.status}`);
    }
    return payload;
  } catch (error) {
    if (error.name === 'AbortError') {
      throw new Error('Tempo limite excedido. Verifique o servidor e tente novamente.');
    }
    throw error;
  } finally {
    window.clearTimeout(timer);
  }
}

document.addEventListener('click', event => {
  const link = event.target.closest('a[href^="/"]');
  if (!link || link.hasAttribute('download')) return;
  event.preventDefault();
  window.history.pushState({}, '', link.getAttribute('href'));
  state.upload = { files: [], status: 'idle', progress: 0, message: '' };
  toggleSidebar(false);
  renderShell();
});

window.addEventListener('popstate', renderShell);

renderShell();
actions.loadFiles();
checkHealth();
