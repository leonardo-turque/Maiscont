const tools = [
  { path: '/', icon: 'IN', title: 'Dashboard', desc: 'Visão geral dos módulos.' },
  { path: '/pgdas', icon: 'PG', title: 'PGDAS-D', desc: 'Extrai receitas e débitos de PDFs do Simples Nacional.', endpoint: '/upload', field: 'files', multiple: true, accept: '.pdf', filter: 'PGDAS' },
  { path: '/balancete', icon: 'BA', title: 'Balancetes', desc: 'Converte balancetes analíticos em planilha consolidada.', endpoint: '/upload-balancete', field: 'files', multiple: true, accept: '.pdf', filter: 'Balancete' },
  { path: '/plano-contas', icon: 'PC', title: 'Plano de Contas', desc: 'Mapeia contas analíticas e níveis a partir de PDF.', endpoint: '/upload-plano', field: 'files', multiple: true, accept: '.pdf', filter: 'Plano_Contas' },
  { path: '/layout-contas', icon: 'LP', title: 'Relatório Plano', desc: 'Gera PDF visual do plano de contas a partir de CSV/XLSX.', endpoint: '/upload-layout-contas', field: 'files', multiple: false, accept: '.csv,.xlsx', filter: 'Relatorio_Plano' },
  { path: '/exportador', icon: 'TX', title: 'Exportador TXT', desc: 'Gera layout posicional contábil com campos fixos.', endpoint: '/upload-exportador', field: 'file', multiple: false, accept: '.csv,.xlsx', filter: 'EXPORTADO' },
  { path: '/folha', icon: 'RH', title: 'Folha & RH', desc: 'Extrai eventos de folha de PDFs, CSV ou XLSX.', endpoint: '/upload-folha', field: 'files', multiple: true, accept: '.pdf,.csv,.xlsx', filter: 'Relatorio_Folha' }
];

const nav = document.getElementById('nav');
const app = document.getElementById('app');
const pageTitle = document.getElementById('pageTitle');
const toast = document.getElementById('toast');
const apiStatus = document.getElementById('apiStatus');
const sidebar = document.querySelector('.sidebar');
const menuButton = document.getElementById('menuButton');

menuButton.addEventListener('click', () => sidebar.classList.toggle('open'));

function currentPath() {
  return window.location.pathname.replace(/\/$/, '') || '/';
}

function renderNav() {
  nav.innerHTML = tools.map(tool => `
    <a href="${tool.path}" class="${tool.path === currentPath() ? 'active' : ''}">
      <span class="nav-icon">${tool.icon}</span>
      <span>${tool.title}</span>
    </a>
  `).join('');
}

function showToast(message, type = 'success') {
  toast.textContent = message;
  toast.className = `toast show ${type}`;
  window.setTimeout(() => toast.className = 'toast', 3800);
}

async function checkHealth() {
  try {
    const res = await fetch('/health', { cache: 'no-store' });
    if (!res.ok) throw new Error('offline');
    apiStatus.textContent = 'Online';
    apiStatus.className = 'api-status ok';
  } catch (err) {
    apiStatus.textContent = 'Offline';
    apiStatus.className = 'api-status fail';
  }
}

function renderDashboard() {
  pageTitle.textContent = 'Dashboard';
  app.innerHTML = `
    <div class="panel">
      <h2>Central de conversões</h2>
      <p>Selecione uma ferramenta para processar documentos contábeis e baixar o arquivo gerado. Os resultados ficam no volume local persistente do projeto.</p>
    </div>
    <div class="dashboard-grid">
      ${tools.filter(t => t.path !== '/').map(tool => `
        <article class="tool-card">
          <div class="drop-icon">${tool.icon}</div>
          <h3>${tool.title}</h3>
          <p>${tool.desc}</p>
          <a class="open" href="${tool.path}">Abrir ferramenta</a>
        </article>
      `).join('')}
    </div>
  `;
}

function renderTool(tool) {
  pageTitle.textContent = tool.title;
  app.innerHTML = `
    <div class="workspace">
      <section class="panel">
        <h2>${tool.title}</h2>
        <p>${tool.desc}</p>
        <div id="dropzone" class="dropzone">
          <input id="fileInput" type="file" ${tool.multiple ? 'multiple' : ''} accept="${tool.accept}">
          <div class="drop-content">
            <div class="drop-icon">${tool.icon}</div>
            <h3>Arraste os arquivos aqui</h3>
            <p class="muted">ou clique para selecionar no computador</p>
          </div>
        </div>
      </section>

      <section class="panel">
        <div class="actions">
          <div>
            <h2>Arquivos processados</h2>
            <p class="muted">Resultados compatíveis com esta ferramenta.</p>
          </div>
          <button id="refreshButton" class="button secondary" type="button">Atualizar</button>
        </div>
        <div class="table-wrap">
          <table>
            <thead>
              <tr>
                <th>Arquivo</th>
                <th>Gerado em</th>
                <th>Ação</th>
              </tr>
            </thead>
            <tbody id="filesBody"></tbody>
          </table>
        </div>
      </section>
    </div>
  `;

  const dropzone = document.getElementById('dropzone');
  const input = document.getElementById('fileInput');
  document.getElementById('refreshButton').addEventListener('click', () => loadFiles(tool));

  ['dragenter', 'dragover'].forEach(eventName => {
    dropzone.addEventListener(eventName, event => {
      event.preventDefault();
      dropzone.classList.add('dragging');
    });
  });
  ['dragleave', 'drop'].forEach(eventName => {
    dropzone.addEventListener(eventName, event => {
      event.preventDefault();
      dropzone.classList.remove('dragging');
    });
  });
  dropzone.addEventListener('drop', event => uploadFiles(tool, event.dataTransfer.files));
  input.addEventListener('change', event => uploadFiles(tool, event.target.files));
  loadFiles(tool);
}

async function uploadFiles(tool, files) {
  if (!files || files.length === 0) return;
  const formData = new FormData();
  Array.from(files).forEach(file => formData.append(tool.field, file));
  const input = document.getElementById('fileInput');
  try {
    showToast('Processando arquivo...', 'success');
    const res = await fetch(tool.endpoint, { method: 'POST', body: formData });
    const payload = await res.json();
    if (!res.ok || !payload.success) {
      throw new Error(payload.error || 'Falha no processamento');
    }
    showToast(`Arquivo gerado: ${payload.filename}`, 'success');
    loadFiles(tool);
  } catch (err) {
    showToast(err.message || 'Erro de comunicação com o servidor', 'error');
  } finally {
    if (input) input.value = '';
  }
}

async function loadFiles(tool) {
  const body = document.getElementById('filesBody');
  if (!body) return;
  body.innerHTML = '<tr><td colspan="3">Carregando...</td></tr>';
  try {
    const res = await fetch('/list-files', { cache: 'no-store' });
    const files = await res.json();
    const filtered = files.filter(file => file.name.includes(tool.filter));
    if (filtered.length === 0) {
      body.innerHTML = '<tr><td colspan="3">Nenhum arquivo processado recentemente.</td></tr>';
      return;
    }
    body.innerHTML = filtered.map(file => `
      <tr>
        <td>${escapeHtml(file.name)}</td>
        <td>${escapeHtml(file.date || '')}</td>
        <td><a class="download" href="/download/${encodeURIComponent(file.name)}">Download</a></td>
      </tr>
    `).join('');
  } catch (err) {
    body.innerHTML = '<tr><td colspan="3">Não foi possível listar os arquivos.</td></tr>';
  }
}

function escapeHtml(value) {
  return String(value).replace(/[&<>"']/g, char => ({
    '&': '&amp;',
    '<': '&lt;',
    '>': '&gt;',
    '"': '&quot;',
    "'": '&#039;'
  })[char]);
}

function route() {
  renderNav();
  const tool = tools.find(item => item.path === currentPath()) || tools[0];
  if (tool.path === '/') renderDashboard();
  else renderTool(tool);
}

window.addEventListener('popstate', route);
document.addEventListener('click', event => {
  const link = event.target.closest('a[href^="/"]');
  if (!link || link.hasAttribute('download') || link.classList.contains('download')) return;
  event.preventDefault();
  history.pushState({}, '', link.getAttribute('href'));
  sidebar.classList.remove('open');
  route();
});

route();
checkHealth();
