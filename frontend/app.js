'use strict';
// Atenção: não definir nada global chamado `go` ou `runtime` — o Wails usa esses nomes.

const $ = (sel, el = document) => el.querySelector(sel);
const esc = (s) => String(s ?? '').replace(/[&<>"']/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]));

// ---------- ícones (traço, 24x24) ----------
const ICON_PATHS = {
  server: '<rect x="3" y="4" width="18" height="7" rx="2"/><rect x="3" y="13" width="18" height="7" rx="2"/><path d="M7 7.5h.01M7 16.5h.01"/>',
  list: '<rect x="3" y="3" width="7" height="7" rx="1.5"/><rect x="14" y="3" width="7" height="7" rx="1.5"/><rect x="3" y="14" width="7" height="7" rx="1.5"/><rect x="14" y="14" width="7" height="7" rx="1.5"/>',
  sliders: '<path d="M4 21v-7M4 10V3M12 21v-9M12 8V3M20 21v-5M20 12V3M1 14h6M9 8h6M17 16h6"/>',
  puzzle: '<path d="M19.4 13.6a2 2 0 0 0 0-3.2V7a1 1 0 0 0-1-1h-3.4a2 2 0 1 0-3.2 0H8.4a1 1 0 0 0-1 1v3.4a2 2 0 1 0 0 3.2V17a1 1 0 0 0 1 1h3.4a2 2 0 1 1 3.2 0h3.4a1 1 0 0 0 1-1z"/>',
  chevron: '<path d="m6 9 6 6 6-6"/>',
  gear: '<circle cx="12" cy="12" r="3"/><path d="M19.4 15a1.7 1.7 0 0 0 .3 1.8l.1.1a2 2 0 1 1-2.8 2.8l-.1-.1a1.7 1.7 0 0 0-1.8-.3 1.7 1.7 0 0 0-1 1.5V21a2 2 0 1 1-4 0v-.1a1.7 1.7 0 0 0-1.1-1.5 1.7 1.7 0 0 0-1.8.3l-.1.1a2 2 0 1 1-2.8-2.8l.1-.1a1.7 1.7 0 0 0 .3-1.8 1.7 1.7 0 0 0-1.5-1H3a2 2 0 1 1 0-4h.1a1.7 1.7 0 0 0 1.5-1.1 1.7 1.7 0 0 0-.3-1.8l-.1-.1a2 2 0 1 1 2.8-2.8l.1.1a1.7 1.7 0 0 0 1.8.3H9a1.7 1.7 0 0 0 1-1.5V3a2 2 0 1 1 4 0v.1a1.7 1.7 0 0 0 1 1.5 1.7 1.7 0 0 0 1.8-.3l.1-.1a2 2 0 1 1 2.8 2.8l-.1.1a1.7 1.7 0 0 0-.3 1.8V9a1.7 1.7 0 0 0 1.5 1H21a2 2 0 1 1 0 4h-.1a1.7 1.7 0 0 0-1.5 1z"/>',
  dino: '<path d="M4 20c1-3 3-4 5-4h3l2 4M9 16c-2-1-3-3-3-5 0-4 3-7 7-7h2l3 2-2 2h-3c-1 0-2 1-2 2v6"/><path d="M17 5h.01"/>',
  play: '<path d="M7 4v16l13-8z"/>',
  stop: '<rect x="6" y="6" width="12" height="12" rx="1.5"/>',
  restart: '<path d="M3 12a9 9 0 1 0 3-6.7L3 8"/><path d="M3 3v5h5"/>',
  download: '<path d="M12 3v12M7 10l5 5 5-5M5 21h14"/>',
  import: '<path d="M4 14v5a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2v-5"/><path d="M12 3v12M8 11l4 4 4-4"/>',
  trash: '<path d="M3 6h18M8 6V4h8v2M19 6l-1 14H6L5 6M10 11v6M14 11v6"/>',
  edit: '<path d="M12 20h9"/><path d="M16.5 3.5a2.1 2.1 0 0 1 3 3L7 19l-4 1 1-4z"/>',
  folder: '<path d="M3 7a2 2 0 0 1 2-2h4l2 2h8a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z"/>',
  globe: '<circle cx="12" cy="12" r="9"/><path d="M3 12h18M12 3a14 14 0 0 1 0 18M12 3a14 14 0 0 0 0 18"/>',
  plug: '<path d="M9 2v6M15 2v6M6 8h12v4a6 6 0 0 1-12 0zM12 18v4"/>',
  terminal: '<path d="m4 17 6-6-6-6M12 19h8"/>',
  users: '<circle cx="9" cy="8" r="4"/><path d="M2 21a7 7 0 0 1 14 0M17 4a4 4 0 0 1 0 8M22 21a7 7 0 0 0-5-6.7"/>',
  copy: '<rect x="8" y="8" width="13" height="13" rx="2"/><path d="M16 8V5a2 2 0 0 0-2-2H5a2 2 0 0 0-2 2v9a2 2 0 0 0 2 2h3"/>',
  plus: '<path d="M12 5v14M5 12h14"/>',
  alert: '<path d="M12 3 2 20h20zM12 10v4M12 17h.01"/>',
  info: '<circle cx="12" cy="12" r="9"/><path d="M12 11v5M12 8h.01"/>',
  back: '<path d="m15 18-6-6 6-6"/>',
  hammer: '<path d="m15 12-8.5 8.5a2.1 2.1 0 0 1-3-3L12 9M17.6 3.6 21 7l-4 4-3.4-3.4z"/>',
  box: '<path d="M21 8 12 3 3 8v8l9 5 9-5zM3 8l9 5 9-5M12 13v8"/>',
  star: '<path d="m12 3 2.8 5.7 6.2.9-4.5 4.4 1 6.2L12 17.3l-5.5 2.9 1-6.2L3 9.6l6.2-.9z"/>',
  pickaxe: '<path d="m13 11-8.6 8.6a1.4 1.4 0 0 1-2-2L11 9"/><path d="M4.5 7.5C9 3 15.5 2.5 21 6c-4-.5-7.5.5-10.5 3.5zM16.5 3c3.5 5.5 3 12-1.5 16.5.5-4-1-7.5-3.5-10.5"/>',
  paw: '<circle cx="5.5" cy="10.5" r="2"/><circle cx="9.5" cy="5.5" r="2"/><circle cx="14.5" cy="5.5" r="2"/><circle cx="18.5" cy="10.5" r="2"/><path d="M12 12c-3 0-6 3.8-6 6.4C6 20 7.2 21 8.7 21c1.2 0 2-.7 3.3-.7s2.1.7 3.3.7c1.5 0 2.7-1 2.7-2.6C18 15.8 15 12 12 12z"/>',
  egg: '<path d="M12 3c-4 0-7 6-7 10.5A7 7 0 0 0 12 21a7 7 0 0 0 7-7.5C19 9 16 3 12 3z"/>',
  user: '<circle cx="12" cy="8" r="4"/><path d="M4 21a8 8 0 0 1 16 0"/>',
  home: '<path d="M3 11 12 3l9 8M5 9.5V21h14V9.5M10 21v-6h4v6"/>',
  shield: '<path d="M12 3 4 6v6c0 5 3.5 8 8 9 4.5-1 8-4 8-9V6z"/>',
  search: '<circle cx="11" cy="11" r="7"/><path d="m21 21-5-5"/>',
  bolt: '<path d="M13 2 4 14h7l-1 8 9-12h-7z"/>',
  code: '<path d="m8 6-6 6 6 6M16 6l6 6-6 6"/>',
  network: '<circle cx="12" cy="5" r="2.5"/><circle cx="5" cy="19" r="2.5"/><circle cx="19" cy="19" r="2.5"/><path d="M12 7.5v4M12 11.5 6.5 17M12 11.5l5.5 5.5"/>',
  link: '<path d="M10 14a4 4 0 0 0 5.7 0l3-3a4 4 0 0 0-5.7-5.7l-1 1"/><path d="M14 10a4 4 0 0 0-5.7 0l-3 3a4 4 0 0 0 5.7 5.7l1-1"/>',
  x: '<path d="M18 6 6 18M6 6l12 12"/>',
  clock: '<circle cx="12" cy="12" r="9"/><path d="M12 7v5l3 2"/>',
  file: '<path d="M14 3H7a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h10a2 2 0 0 0 2-2V8z"/><path d="M14 3v5h5M9 13h6M9 17h4"/>',
  save: '<path d="M5 3h11l5 5v11a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2z"/><path d="M7 3v5h8M7 21v-7h10v7"/>',
};
const icon = (name) => `<svg class="i" viewBox="0 0 24 24">${ICON_PATHS[name] || ''}</svg>`;

// ---------- idioma ----------
// A interface é escrita em português; o dicionário EN (i18n.js) traduz pelo texto original.
let LANG = localStorage.getItem('lang') === 'en' ? 'en' : 'pt-BR';

function tr(text, vars) {
  let r = LANG === 'en' && EN[text] !== undefined ? EN[text] : text;
  if (vars) r = r.replace(/\{(\w+)\}/g, (_, k) => String(vars[k] ?? ''));
  return r;
}

function setLanguage(lang) {
  LANG = lang === 'en' ? 'en' : 'pt-BR';
  localStorage.setItem('lang', LANG);
  document.documentElement.lang = LANG;
  document.querySelectorAll('[data-i18n]').forEach((el) => {
    if (el.dataset.pt === undefined) el.dataset.pt = el.textContent;
    el.textContent = tr(el.dataset.pt);
  });
}

// Tema: "light", "dark" ou "system" (segue o modo do Windows e acompanha a troca ao vivo).
let THEME = localStorage.getItem('theme') || 'light';
const darkQuery = matchMedia('(prefers-color-scheme: dark)');

function applyTheme(theme) {
  THEME = theme === 'dark' || theme === 'system' ? theme : 'light';
  localStorage.setItem('theme', THEME);
  const dark = THEME === 'dark' || (THEME === 'system' && darkQuery.matches);
  if (dark) document.documentElement.dataset.theme = 'dark';
  else delete document.documentElement.dataset.theme;
}
darkQuery.addEventListener('change', () => { if (THEME === 'system') applyTheme('system'); });

// Troca o idioma com o painel aberto, preservando o que estava sendo editado no Config Editor.
async function applyLanguage(lang) {
  setLanguage(lang);
  ce.schema = null;
  renderSidebar();
  if (st.view === 'config-editor' && st.servers.length) {
    const { edits, tab } = ce;
    await openConfigEditor();
    Object.assign(ce, { edits, tab });
    ceRenderAll();
  } else {
    render();
  }
}

// Mapas oficiais do ASA: [nome usado na linha de comando, nome exibido]
const MAPS = [['TheIsland_WP', 'The Island'], ['ScorchedEarth_WP', 'Scorched Earth'], ['TheCenter_WP', 'The Center'],
  ['Aberration_WP', 'Aberration'], ['Extinction_WP', 'Extinction'], ['Ragnarok_WP', 'Ragnarok'], ['Valguero_WP', 'Valguero'],
  ['Astraeos_WP', 'Astraeos'], ['LostColony_WP', 'Lost Colony'], ['Dragontopia_WP', 'Dragontopia'], ['BobsMissions_WP', 'Club ARK']];
const STATE = { stopped: 'PARADO', running: 'RODANDO', stopping: 'PARANDO…', updating: 'ATUALIZANDO…' };

const st = {
  servers: [],
  view: 'servers', // servers | server | form | cluster | config-editor | mod-manager
  selected: null, // id do servidor aberto em "server"
  tab: 'geral', // aba do detalhe: geral | console
  form: null, // { mode: 'new'|'import'|'duplicate', draft, copyFrom }
  appUpdate: null, // resultado de CheckAppUpdate (versão nova no GitHub)
  navOpen: JSON.parse(localStorage.getItem('navOpen') || '{"servermgr":true}'),
  logSeq: 0,
  logTimer: null,
  installRoot: 'C:\\ARKServers', // substituído pelo valor do backend no início
  clusters: [], // ClusterView[] (aba Cluster, formulário e cards)
};

// ---------- utilidades ----------

// Chama um método do backend Go (struct App, exposto pelo Wails).
async function call(method, ...args) {
  try {
    return await window.go.main.App[method](...args);
  } catch (e) {
    throw new Error(typeof e === 'string' ? e : e?.message || String(e));
  }
}

function toast(msg, kind = 'ok') {
  const el = document.createElement('div');
  el.className = `toast ${kind}`;
  el.textContent = msg;
  $('#toasts').append(el);
  setTimeout(() => el.remove(), kind === 'err' ? 7000 : 3500);
}

async function run(fn) {
  try { return await fn(); } catch (e) { toast(e.message, 'err'); }
}

// Modal de confirmação (ou de texto, com input: true). Resolve com true/false ou o texto.
function ask({ title, message = '', ok = 'OK', danger = false, input = false, placeholder = '' }) {
  const dlg = $('#ask-dialog');
  $('#ask-title').textContent = title;
  $('#ask-msg').textContent = message;
  const okBtn = $('#ask-ok');
  okBtn.textContent = ok;
  okBtn.className = `btn ${danger ? 'danger' : 'primary'}`;
  const inp = $('#ask-input');
  inp.hidden = !input;
  inp.value = '';
  inp.placeholder = placeholder;
  dlg.returnValue = '';
  dlg.showModal();
  if (input) inp.focus();
  // Responde no submit (síncrono) e, para o Esc, no close.
  const form = dlg.querySelector('form');
  return new Promise((resolve) => {
    const done = (yes) => {
      form.removeEventListener('submit', onSubmit);
      dlg.removeEventListener('close', onClose);
      resolve(input ? (yes ? inp.value.trim() : '') : yes);
    };
    const onSubmit = (e) => done(e.submitter?.value === 'ok');
    const onClose = () => done(dlg.returnValue === 'ok');
    form.addEventListener('submit', onSubmit);
    dlg.addEventListener('close', onClose);
  });
}

const byId = (id) => st.servers.find((s) => s.id === id);

function uptime(s) {
  if (!s.status.startedAt) return '';
  let sec = Math.floor((Date.now() - new Date(s.status.startedAt)) / 1000);
  const h = Math.floor(sec / 3600); sec %= 3600;
  const m = Math.floor(sec / 60);
  return h ? `${h}h ${m}min` : `${m}min`;
}

function randomPw() {
  const a = new Uint8Array(10);
  crypto.getRandomValues(a);
  return [...a].map((b) => 'abcdefghjkmnpqrstuvwxyzABCDEFGHJKLMNPQRSTUVWXYZ23456789'[b % 55]).join('');
}

// ---------- barra lateral e topo ----------

function renderSidebar() {
  const childActive = (v) => (v === 'servers' ? ['servers', 'server', 'form'].includes(st.view) : st.view === v);
  const groupActive = ['servers', 'server', 'form', 'cluster', 'config-editor', 'mod-manager'].includes(st.view);
  const child = (view, ic, label, badge = '') =>
    `<button class="nav-item nav-child ${childActive(view) ? 'active' : ''}" data-nav="${view}">
      ${icon(ic)}<span class="lbl">${label}</span>${badge}</button>`;
  const running = st.servers.filter((s) => s.status.state === 'running').length;
  const total = st.servers.length;

  $('#sidebar').innerHTML = `
    <div class="brand">
      <img class="brand-logo" src="logo.svg" alt="">
      <div><div class="brand-name">Ark Ascended SM</div><div class="brand-sub">SERVER MANAGER</div></div>
    </div>
    <nav class="nav">
      <div class="nav-group ${st.navOpen.servermgr ? 'open' : ''} ${groupActive ? 'has-active' : ''}">
        <button class="nav-item nav-parent" data-toggle="servermgr">
          ${icon('server')}<span class="lbl">Server Manager</span><svg class="i chev" viewBox="0 0 24 24">${ICON_PATHS.chevron}</svg>
        </button>
        <div class="nav-children">
          ${child('servers', 'list', 'Servers', `<span class="nav-badge">${total}</span>`)}
          ${child('cluster', 'network', 'Cluster', st.clusters.length ? `<span class="nav-badge">${st.clusters.length}</span>` : '')}
          ${child('config-editor', 'sliders', 'Config Editor')}
          ${child('mod-manager', 'puzzle', 'Mod Manager')}
        </div>
      </div>
    </nav>
    <div class="status-card">
      <div class="status-row">
        <span class="status-title">STATUS</span>
        <span class="pill ${running ? 'on' : ''}"><span class="dot"></span>${running ? `${running} ONLINE` : 'OFFLINE'}</span>
      </div>
      <div class="status-bar"><div style="width:${total ? (running / total) * 100 : 0}%"></div></div>
      <button class="nav-item" data-action="panel-config">${icon('gear')}<span class="lbl">${tr('Configurações do painel')}</span></button>
    </div>`;

  $('#topbar').innerHTML = `
    ${st.packaged ? `<div class="tb-warn" title="${tr('O Windows isola os dados de programas abertos de dentro de outro app (como o Claude): servidores cadastrados agora não aparecem quando o painel é aberto normalmente.')}">${icon('alert')}${tr('Aberto de dentro de outro app: feche e abra o painel pelo Explorer ou por um atalho.')}</div>` : ''}
    <div class="tb-pill">${icon('server')}<span><b class="ok">${running}</b> ${tr('ativos')}</span><span class="sep"></span><span><b>${total}</b> ${tr('servidores')}</span></div>
    <span class="spacer"></span>
    ${st.appUpdate?.available ? `<button class="btn primary tb-update" data-action="app-update">${icon('download')}${tr('Atualizar o painel para a {v}', { v: st.appUpdate.latest })}</button>` : ''}
    <span class="tag">ARK: SURVIVAL ASCENDED</span>`;
}

// ---------- navegação ----------

function stopLogPoll() {
  clearInterval(st.logTimer);
  st.logTimer = null;
}

// Selo de estado. Fora de "parado", vira botão que abre o Console do servidor.
// Aviso de versão nova do ARK: servidor desatualizado some da busca do jogo.
function outdatedNote(s) {
  if (!s.outdated || s.status.state === 'updating') return '';
  const msg = s.status.state === 'stopped'
    ? tr('Saiu uma versão nova do ARK: o servidor precisa ser atualizado para aparecer na busca do jogo. Ao clicar em Iniciar, o painel atualiza antes.')
    : tr('Saiu uma versão nova do ARK: o servidor precisa ser atualizado para aparecer na busca do jogo. Clique em Reiniciar para atualizar.');
  return `<div class="card-warn" title="${tr('Versão instalada {a}, versão atual {b}', { a: s.build, b: s.latestBuild })}">${icon('alert')}<span>${msg}</span></div>`;
}

function stateBadge(id, state, extra = '') {
  if (state === 'stopped') return `<span class="badge ${state}">${tr(STATE[state])}${extra}</span>`;
  return `<button type="button" class="badge ${state} badge-link" data-console="${id}" title="${tr('Abrir o Console')}">${tr(STATE[state])}${extra}${icon('terminal')}</button>`;
}

// ---------- atualização do próprio painel (Releases do GitHub) ----------

async function checkAppUpdate(manual) {
  const msg = $('#cfg-update-msg');
  try {
    st.appUpdate = await call('CheckAppUpdate');
  } catch (e) {
    if (manual) msg.textContent = e.message;
    return;
  }
  renderSidebar();
  if (!manual) return;
  const u = st.appUpdate;
  msg.textContent = u.available
    ? tr('Versão {v} disponível. Use o botão Atualizar no topo.', { v: u.latest })
    : u.dev
      ? tr('Este é um build local. A versão mais recente no GitHub é a {v}.', { v: u.latest })
      : tr('Você já está na versão mais recente.');
}

async function installAppUpdate() {
  const u = st.appUpdate;
  if (!u?.available) return;
  const ok = await ask({ title: tr('Atualizar o painel para a {v}?', { v: u.latest }), ok: tr('Atualizar'),
    message: tr('O painel baixa a versão nova do GitHub, fecha e abre de novo sozinho. Servidores rodando continuam rodando e voltam a ser controlados pelo painel novo.') });
  if (!ok) return;
  toast(tr('Baixando a versão {v}…', { v: u.latest }));
  await call('InstallAppUpdate');
}

function navigate(view, extra = {}) {
  stopLogPoll();
  Object.assign(st, { view }, extra);
  renderSidebar();
  render();
  $('main').scrollTop = 0;
}

function render() {
  const main = $('#main');
  switch (st.view) {
    case 'servers': main.innerHTML = serversPageHTML(); renderGrid(); break;
    case 'server': renderServerPage(); break;
    case 'form': main.innerHTML = formPageHTML(); bindForm(); break;
    case 'cluster': run(openClusters); break;
    case 'config-editor': run(openConfigEditor); break;
    case 'mod-manager': run(openModManager); break;
  }
}

async function refresh() {
  st.servers = await call('ListServers');
  renderSidebar();
  if (st.view === 'servers') renderGrid();
  if (st.view === 'server') {
    if (!byId(st.selected)) return navigate('servers');
    renderDetailHead();
  }
  if (st.view === 'cluster') clRenderStates();
  if (st.view === 'config-editor') ceRenderStatus();
  if (st.view === 'mod-manager') mmRenderStatus();
}

// ---------- página Servers ----------

function serversPageHTML() {
  return `<div class="page">
    <div class="page-head">
      <div>
        <h1 class="title">Servers</h1>
        <p class="subtitle">${tr('Crie, importe e gerencie seus servidores de ARK: Survival Ascended.')}</p>
      </div>
      <div class="head-actions">
        <button class="btn" data-action="import">${icon('import')}${tr('Importar existente')}</button>
        <button class="btn go" data-action="start-all">${icon('play')}${tr('Iniciar todos')}</button>
        <button class="btn primary" data-action="new">${icon('plus')}${tr('Novo servidor')}</button>
      </div>
    </div>
    <div id="srv-grid"></div>
  </div>`;
}

function renderGrid() {
  const el = $('#srv-grid');
  if (!el) return;
  if (!st.servers.length) {
    el.className = '';
    el.innerHTML = `<div class="empty">${icon('server')}
      <h3>${tr('Nenhum servidor ainda')}</h3>
      <p>${tr('Crie um servidor novo (o painel instala os arquivos pelo SteamCMD) ou importe uma instalação do ARK: Survival Ascended que já existe no seu PC.')}</p>
      <div class="head-actions">
        <button class="btn" data-action="import">${icon('import')}${tr('Importar existente')}</button>
        <button class="btn primary" data-action="new">${icon('plus')}${tr('Novo servidor')}</button>
      </div></div>`;
    return;
  }
  el.className = 'grid';
  el.innerHTML = st.servers.map(cardHTML).join('');
}

function cardHTML(s) {
  const state = s.status.state;
  const stopped = state === 'stopped';
  const running = state === 'running';
  const mods = s.mods ? s.mods.split(',').length : 0;
  const startStop = running
    ? `<button class="btn" data-action="stop" data-id="${s.id}">${icon('stop')}${tr('Parar')}</button>`
    : `<button class="btn go" data-action="start" data-id="${s.id}" ${stopped && s.installed ? '' : 'disabled'}>${icon('play')}${tr('Iniciar')}</button>`;
  return `<article class="srv-card ${state}">
    <div class="card-top">
      ${stateBadge(s.id, state)}
      ${running ? `<span class="uptime">${tr('há {t}', { t: uptime(s) })}</span>` : ''}
      <span class="spacer"></span>
      <button class="btn icon" title="${tr('Abrir a pasta do servidor')}" data-action="open-folder" data-id="${s.id}">${icon('folder')}</button>
    </div>
    <h3 class="card-name" data-open="${s.id}">${esc(s.name)}</h3>
    <div class="card-path" title="${esc(s.installDir)}">${icon('folder')}<span>${esc(s.installDir)}</span></div>
    <div class="chips">
      <span class="chip">${icon('globe')}${esc(s.map)}</span>
      <span class="chip">${icon('plug')}${tr('Porta')} ${s.port}</span>
      <span class="chip">${icon('terminal')}RCON ${s.rconPort}</span>
      <span class="chip">${icon('users')}${s.maxPlayers} ${tr('jogadores')}${mods ? ` · ${mods} mod${mods > 1 ? 's' : ''}` : ''}</span>
    </div>
    ${clusterOf(s) ? `<div class="card-cluster" data-nav="cluster" title="${tr('Abrir a aba Cluster')}">${icon('network')}${tr('Cluster')}: <b>${esc(clusterOf(s).name)}</b></div>` : ''}
    ${s.pending ? `<div class="card-info">${icon('clock')}${tr(s.pending === 1 ? '1 alteração do Config Editor será aplicada no próximo início.' : '{n} alterações do Config Editor serão aplicadas no próximo início.', { n: s.pending })}</div>` : ''}
    ${s.installed ? '' : `<div class="card-warn">${icon('alert')}${tr('Arquivos do servidor não instalados. Use Atualizar para baixar.')}</div>`}
    ${outdatedNote(s)}
    <div class="card-actions">
      ${startStop}
      <button class="btn" data-action="restart" data-id="${s.id}" ${running ? '' : 'disabled'} title="${tr('Salva o mundo, fecha e inicia de novo')}">${icon('restart')}${tr('Reiniciar')}</button>
      <button class="btn ${s.installed ? '' : 'warn'}" data-action="update" data-id="${s.id}" ${stopped ? '' : 'disabled'}
        title="${tr('Instala ou atualiza os arquivos pelo SteamCMD')}">${icon('download')}${tr(s.installed ? 'Atualizar' : 'Instalar')}</button>
      <span class="grow"></span>
      <button class="btn" data-action="manage" data-id="${s.id}">${icon('edit')}${tr('Gerenciar')}</button>
      <button class="btn icon danger" data-action="delete" data-id="${s.id}" ${stopped ? '' : 'disabled'} title="${tr('Excluir do painel')}">${icon('trash')}</button>
    </div>
  </article>`;
}

// ---------- detalhe de um servidor ----------

function renderServerPage() {
  $('#main').innerHTML = `<div class="page">
    <button class="back" data-nav="servers">${icon('back')}Servers</button>
    <div id="detail-head" class="detail-head"></div>
    <nav class="tabs">
      <button data-tab="geral" class="${st.tab === 'geral' ? 'active' : ''}">${icon('edit')}${tr('Geral')}</button>
      <button data-tab="console" class="${st.tab === 'console' ? 'active' : ''}">${icon('terminal')}Console</button>
    </nav>
    <div id="tab"></div>
  </div>`;
  renderDetailHead();
  renderTab();
}

function renderDetailHead() {
  const el = $('#detail-head');
  const s = byId(st.selected);
  if (!el || !s) return;
  const state = s.status.state;
  const stopped = state === 'stopped';
  const running = state === 'running';
  el.innerHTML = `
    <div>
      <h2>${esc(s.name)}</h2>
      <div class="meta">${esc(s.map)} · ${tr('porta')} ${s.port} · RCON ${s.rconPort}${s.status.pid ? ` · PID ${s.status.pid}` : ''}</div>
    </div>
    ${stateBadge(s.id, state, running ? ` · ${uptime(s)}` : '')}
    <div class="buttons">
      <button class="btn go" data-action="start" data-id="${s.id}" ${stopped && s.installed ? '' : 'disabled'}>${icon('play')}${tr('Iniciar')}</button>
      <button class="btn" data-action="stop" data-id="${s.id}" ${running ? '' : 'disabled'}>${icon('stop')}${tr('Parar')}</button>
      <button class="btn" data-action="restart" data-id="${s.id}" ${running ? '' : 'disabled'}>${icon('restart')}${tr('Reiniciar')}</button>
      <button class="btn" data-action="update" data-id="${s.id}" ${stopped ? '' : 'disabled'}>${icon('download')}${tr(s.installed ? 'Atualizar' : 'Instalar')}</button>
      <button class="btn" data-action="duplicate" data-id="${s.id}">${icon('copy')}${tr('Duplicar')}</button>
      <button class="btn danger" data-action="delete" data-id="${s.id}" ${stopped ? '' : 'disabled'}>${icon('trash')}${tr('Excluir')}</button>
    </div>
    ${s.outdated ? `<div class="detail-note">${outdatedNote(s)}</div>` : ''}`;
}

function renderTab() {
  stopLogPoll();
  document.querySelectorAll('.tabs button').forEach((b) => b.classList.toggle('active', b.dataset.tab === st.tab));
  const s = byId(st.selected);
  if (st.tab === 'geral') {
    $('#tab').innerHTML = `<div class="card">${formHTML(s, 'edit')}</div>`;
    bindForm();
  } else {
    renderConsole(s);
  }
}

// ---------- formulário (novo / importar / duplicar / editar) ----------

function formPageHTML() {
  const { mode } = st.form;
  const title = tr({ new: 'Novo servidor', import: 'Importar servidor existente', duplicate: 'Duplicar servidor' }[mode]);
  const banner = tr({
    new: 'Ao criar, o painel já baixa os arquivos do servidor (cerca de 12 GB). Acompanhe o progresso no Console.',
    import: 'Lemos o GameUserSettings.ini dessa instalação para preencher os campos. Os INIs e o save continuam onde estão; confira e salve.',
    duplicate: 'As configurações (Game.ini e GameUserSettings.ini) serão copiadas do servidor de origem. Os arquivos do jogo precisam ser instalados na nova pasta.',
  }[mode]);
  return `<div class="page">
    <button class="back" data-nav="servers">${icon('back')}Servers</button>
    <div class="page-head"><div><h1 class="title">${title}</h1></div></div>
    <div class="banner">${icon('info')}<div>${banner}</div></div>
    <div class="card">${formHTML(st.form.draft, mode)}</div>
  </div>`;
}

function formHTML(v, mode) {
  const isNew = mode !== 'edit';
  const field = (label, input, hint = '', cls = '') =>
    `<label class="field ${cls}"><span>${label}</span>${input}${hint ? `<small>${hint}</small>` : ''}</label>`;
  const inp = (name, val, attrs = '') => `<input name="${name}" value="${esc(val)}" ${attrs}>`;
  const num = (name, val, max = 65535) => `<input name="${name}" type="number" min="1" max="${max}" value="${esc(val)}" required>`;

  return `<form id="srv-form" class="form-grid" autocomplete="off">
    ${field(tr('Nome no painel'), inp('name', v.name, 'required'))}
    ${field(tr('Mapa'), mapPickerHTML(v.map), tr('Para um mapa de mod, escolha "Outro" e digite o nome dele (ex: Svartalfheim_WP).'))}
    ${field(tr('Pasta de instalação'),
      `<div class="with-btn">${inp('installDir', v.installDir, `placeholder="${esc(st.installRoot)}\\${tr('(nome do servidor)')}\"`)}
       <button type="button" class="btn" data-action="pick-install-dir">${icon('folder')}${tr('Escolher…')}</button></div>`,
      tr('Pasta raiz do servidor (onde fica a pasta ShooterGame). Padrão: {root}\\Nome_do_servidor.', { root: esc(st.installRoot) }), 'wide')}
    ${field(tr('Nome da sessão (aparece na lista de servidores do jogo)'), inp('sessionName', v.sessionName), '', 'wide')}
    ${field(tr('Porta do jogo'), num('port', v.port), tr('UDP. Usa esta porta e a seguinte.'))}
    ${field(tr('Porta RCON'), num('rconPort', v.rconPort), tr('TCP. Usada pelo painel para salvar, parar e mandar comandos.'))}
    ${field(tr('Máximo de jogadores'), num('maxPlayers', v.maxPlayers, 255))}
    ${field('Cluster', clusterSelectHTML('clusterId', v.clusterId), tr('Servidores no mesmo cluster permitem levar personagem, dinos e itens entre mapas. Crie clusters na aba Cluster.'))}
    ${field(tr('Senha para entrar'), inp('serverPassword', v.serverPassword, `placeholder="${tr('(sem senha)')}"`))}
    ${field(tr('Senha de admin'), inp('adminPassword', v.adminPassword), tr('Necessária para o RCON e para parar salvando o mundo.'))}
    ${field(tr('Mods (IDs do CurseForge)'), inp('mods', v.mods, `placeholder="${tr('ex: 928708, 929420')}"`), tr('Separados por vírgula.'), 'wide')}
    ${field(tr('Argumentos extras'), inp('extraArgs', v.extraArgs, `placeholder="${tr('ex: -ForceAllowCaveFlyers -servergamelog')}"`), '', 'wide')}
    <div class="wide" style="display:flex;gap:24px;flex-wrap:wrap">
      <label class="check"><input type="checkbox" name="battlEye" ${v.battlEye ? 'checked' : ''}> ${tr('Usar BattlEye')}</label>
      <label class="check" title="${tr('Inicia com -ServerPlatform=ALL: jogadores de Xbox e PlayStation também podem entrar. Eles só conseguem usar mods do CurseForge que suportam console.')}"><input type="checkbox" name="crossplay" ${v.crossplay ? 'checked' : ''}> ${tr('Crossplay (Xbox e PlayStation)')}</label>
      <label class="check"><input type="checkbox" name="autoRestart" ${v.autoRestart ? 'checked' : ''}> ${tr('Reiniciar automaticamente se cair')}</label>
      <label class="check" title="${tr('Sem a janela, o servidor não pode ser fechado sem querer pelo X (o que derruba sem salvar). Use Parar no painel.')}"><input type="checkbox" name="hideConsole" ${v.hideConsole ? 'checked' : ''}> ${tr('Ocultar a janela de console do servidor')}</label>
    </div>
    ${!isNew && v.command ? `<div class="wide"><span class="lbl">${tr('Linha de comando gerada')}</span><code class="cmd">${esc(v.command)}</code></div>` : ''}
    <div class="actions wide">
      ${isNew ? `<button type="button" class="btn" data-nav="servers">${tr('Cancelar')}</button>` : ''}
      <button class="btn primary" type="submit">${tr({ new: 'Criar servidor', import: 'Importar servidor', duplicate: 'Criar cópia', edit: 'Salvar alterações' }[mode])}</button>
    </div>
  </form>`;
}

// Lista dos mapas oficiais + "Outro" (mapa de mod), que mostra um campo de texto.
function mapPickerHTML(value) {
  const known = MAPS.some(([id]) => id === value);
  return `<div class="map-pick">
    <select data-map-pick>
      ${MAPS.map(([id, label]) => `<option value="${id}" ${id === value ? 'selected' : ''}>${label}</option>`).join('')}
      <option value="" ${known ? '' : 'selected'}>${tr('Outro (mapa de mod)…')}</option>
    </select>
    <input name="map" value="${esc(value)}" required ${known ? 'hidden' : ''} placeholder="${tr('ex: Svartalfheim_WP')}">
  </div>`;
}

function bindForm() {
  const form = $('#srv-form');

  const pick = form.querySelector('[data-map-pick]');
  pick.addEventListener('change', () => {
    form.map.hidden = !!pick.value;
    form.map.value = pick.value;
    if (!pick.value) form.map.focus();
  });

  // Novo/duplicar: a pasta acompanha o nome (C:\ARKServers\Nome) até o usuário mexer nela.
  if (st.view === 'form' && ['new', 'duplicate'].includes(st.form.mode)) {
    let touched = false;
    const suggest = async () => {
      if (touched) return;
      const name = form.elements['name'].value.trim();
      const dir = name ? await call('DefaultInstallDir', name, '').catch(() => '') : '';
      if (!touched) form.installDir.value = dir; // vazio = mostra o exemplo do placeholder
    };
    form.installDir.addEventListener('input', () => { touched = true; });
    form.addEventListener('dir-picked', () => { touched = true; });
    form.elements['name'].addEventListener('input', suggest);
    suggest();
  }

  form.addEventListener('submit', (e) => {
    e.preventDefault();
    const o = Object.fromEntries(new FormData(form));
    for (const k of ['port', 'rconPort', 'maxPlayers']) o[k] = parseInt(o[k], 10) || 0;
    o.battlEye = form.battlEye.checked;
    o.autoRestart = form.autoRestart.checked;
    o.hideConsole = form.hideConsole.checked;
    o.crossplay = form.crossplay.checked;

    run(async () => {
      if (st.view === 'form') {
        const res = await call('CreateServer', o, st.form.copyFrom || '');
        toast(tr(st.form.mode === 'import' ? 'Servidor importado.' : 'Servidor criado.'));
        if (res.warning) toast(res.warning, 'warn');
        st.form = null;
        // servidor novo (ou duplicado numa pasta vazia): já começa a baixar os arquivos
        if (!res.installed) return startInstall(res.id);
        await refresh();
        navigate('servers');
      } else {
        const res = await call('UpdateServer', st.selected, o);
        toast(tr('Servidor salvo e GameUserSettings.ini atualizado.'));
        if (res.warning) toast(res.warning, 'warn');
        await refresh();
        renderTab();
      }
    });
  });
}

// Instala ou atualiza pelo SteamCMD (o painel baixa o SteamCMD na primeira vez) e abre o Console.
async function startInstall(id) {
  await call('Update', id);
  toast(tr('Instalação iniciada. Acompanhe no Console.'));
  await refresh();
  return navigate('server', { selected: id, tab: 'console' });
}

function nextPorts() {
  const used = new Set(st.servers.flatMap((s) => [s.port, s.port + 1, s.rconPort]));
  let i = 0;
  while ([7777 + 2 * i, 7778 + 2 * i, 27020 + i].some((p) => used.has(p))) i++;
  return { port: 7777 + 2 * i, rconPort: 27020 + i };
}

// importDir abre o formulário de importação com os dados lidos da instalação.
async function importDir(dir) {
  const draft = await call('InspectInstall', dir);
  const taken = new Set(st.servers.flatMap((o) => [o.port, o.port + 1, o.rconPort]));
  if (taken.has(draft.port) || taken.has(draft.rconPort)) {
    Object.assign(draft, nextPorts());
    toast(tr('As portas dessa instalação já estão em uso por outro servidor; sugerimos portas livres.'), 'warn');
  }
  return openForm('import', { ...draft, autoRestart: true, hideConsole: true });
}

function openForm(mode, draft, copyFrom = '') {
  st.form = { mode, draft, copyFrom };
  navigate('form');
}

// ---------- console ----------

function renderConsole(s) {
  $('#tab').innerHTML = `<div class="console card">
    <pre id="log"></pre>
    <form id="rcon-form" class="rcon">
      <input id="rcon-cmd" placeholder="${tr('Comando RCON (ex: ListPlayers, SaveWorld)')}" autocomplete="off">
      <button class="btn primary">${tr('Enviar')}</button>
    </form>
    <div class="quick">
      <button class="btn" data-rcon="ListPlayers">${icon('users')}${tr('Listar jogadores')}</button>
      <button class="btn" data-rcon="SaveWorld">${icon('download')}${tr('Salvar mundo')}</button>
      <button class="btn" data-action="broadcast">${icon('terminal')}Broadcast…</button>
      <button class="btn danger" data-rcon="DestroyWildDinos" data-confirm="${tr('Matar TODOS os dinos selvagens para que respawnem? Isso não pode ser desfeito.')}">${icon('trash')}${tr('Limpar dinos selvagens')}</button>
    </div>
    <p class=\"muted small\">${tr('O log mostra eventos do painel e do SteamCMD. O log do próprio jogo fica em')} <code>ShooterGame\\Saved\\Logs</code>.</p>
  </div>`;
  $('#rcon-form').addEventListener('submit', (e) => {
    e.preventDefault();
    const inp = $('#rcon-cmd');
    if (inp.value.trim()) { sendRcon(inp.value.trim()); inp.value = ''; }
  });
  st.logSeq = 0;
  pollLog(s.id);
  st.logTimer = setInterval(() => pollLog(s.id), 1500);
}

function appendLog(text, cls = '', time = new Date()) {
  const log = $('#log');
  if (!log) return;
  const atBottom = log.scrollHeight - log.scrollTop - log.clientHeight < 40;
  const line = document.createElement('div');
  line.innerHTML = `<span class="t">${time.toLocaleTimeString()}</span> <span class="${cls}">${esc(text)}</span>`;
  log.append(line);
  if (atBottom) log.scrollTop = log.scrollHeight;
}

async function pollLog(id) {
  try {
    const lines = await call('Log', id, st.logSeq);
    if (st.view !== 'server' || st.selected !== id || st.tab !== 'console') return;
    for (const l of lines) {
      st.logSeq = Math.max(st.logSeq, l.seq);
      appendLog(l.text, l.text.startsWith('⚠') ? 'err' : '', new Date(l.time));
    }
  } catch { /* tenta de novo no próximo ciclo */ }
}

async function sendRcon(cmd) {
  appendLog(`> ${cmd}`, 'cmd-in');
  try {
    appendLog((await call('Rcon', st.selected, cmd)) || tr('(sem resposta)'));
  } catch (e) {
    appendLog(e.message, 'err');
  }
}

// ---------- Cluster ----------
// Servidores no mesmo cluster sobem com o mesmo -clusterid e a mesma pasta compartilhada
// (-ClusterDirOverride), o que permite levar personagem, dinos e itens entre os mapas.

const cl = { found: [] };
const clusterOf = (s) => (s?.clusterId ? st.clusters.find((c) => c.key === s.clusterId) : null);

function clusterSelectHTML(name, value, attrs = '') {
  const known = st.clusters.some((c) => c.key === value);
  return `<select name="${name}" ${attrs}>
    <option value="">${tr('Nenhum')}</option>
    ${st.clusters.map((c) => `<option value="${esc(c.key)}" ${c.key === value ? 'selected' : ''}>${esc(c.name)}</option>`).join('')}
    ${value && !known ? `<option value="${esc(value)}" selected>${esc(value)}</option>` : ''}
  </select>`;
}

async function clLoad() {
  const [clusters, found] = await Promise.all([call('ListClusters'), call('ScanServerFolder')]);
  st.clusters = clusters || [];
  cl.found = found || [];
}

async function openClusters() {
  await clLoad();
  $('#main').innerHTML = `<div class="page cl">
    <div class="page-head">
      <div>
        <h1 class="title">Cluster</h1>
        <p class="subtitle">${tr('Junte servidores num cluster para os jogadores levarem personagem, dinos e itens de um mapa para outro.')}</p>
      </div>
      <div class="head-actions">
        <button class="btn" data-cl="rescan">${icon('search')}${tr('Procurar servidores')}</button>
        <button class="btn primary" data-cl="new">${icon('plus')}${tr('Novo cluster')}</button>
      </div>
    </div>
    <div id="cl-body"></div>
  </div>`;
  $('#cl-body').addEventListener('click', (e) => run(() => clAction(e)));
  $('#main .head-actions').addEventListener('click', (e) => run(() => clAction(e)));
  $('#cl-body').addEventListener('change', (e) => run(() => clChange(e)));
  clRender();
  renderSidebar();
}

function clRender() {
  const el = $('#cl-body');
  if (!el) return;
  const anyRunning = st.clusters.some((c) => c.members.some((id) => byId(id)?.status.state !== 'stopped'));
  el.innerHTML = `
    ${anyRunning ? `<div class="banner">${icon('info')}<div>${tr('Mudanças no cluster (entrar, sair ou trocar a pasta) valem a partir do próximo início de cada servidor.')}</div></div>` : ''}
    ${st.clusters.length ? `<div class="grid cl-grid">${st.clusters.map(clCardHTML).join('')}</div>`
      : `<div class="empty">${icon('network')}<h3>${tr('Nenhum cluster ainda')}</h3>
        <p>${tr('Crie um cluster e adicione os servidores que vão fazer parte dele. Todos precisam estar cadastrados no painel e usar portas diferentes.')}</p>
        <div class="head-actions"><button class="btn primary" data-cl="new">${icon('plus')}${tr('Novo cluster')}</button></div></div>`}
    <h2 class="cl-sec">${icon('folder')}${tr('Servidores em {root}', { root: esc(st.installRoot) })}</h2>
    ${clFoundHTML()}`;
}

function clCardHTML(c) {
  const members = c.members.map(byId).filter(Boolean);
  const others = st.servers.filter((s) => s.clusterId !== c.key);
  return `<article class="srv-card cl-card" data-cluster="${c.id}">
    <div class="card-top">
      <span class="badge">${members.length === 1 ? tr('1 servidor') : tr('{n} servidores', { n: members.length })}</span>
      <span class="spacer"></span>
      <button class="btn icon" data-cl="rename" title="${tr('Renomear')}">${icon('edit')}</button>
      <button class="btn icon danger" data-cl="delete" title="${tr('Apagar cluster')}">${icon('trash')}</button>
    </div>
    <h3 class="card-name">${esc(c.name)}</h3>
    <div class="cl-key mono" title="${tr('Valor usado no -clusterid')}">-clusterid=${esc(c.key)}</div>
    ${c.dir
      ? `<div class="card-path" title="${esc(c.dir)}">${icon('folder')}<span>${esc(c.dir)}</span></div>
        <div class="cl-dir-acts">
          <button class="btn" data-cl="open-dir">${icon('folder')}${tr('Abrir pasta')}</button>
          <button class="btn" data-cl="pick-dir">${icon('edit')}${tr('Trocar pasta')}</button>
        </div>`
      : `<div class="card-warn">${icon('alert')}<span>${tr('Sem pasta compartilhada: cada servidor guarda as transferências na própria pasta, então elas só funcionam se todos estiverem na mesma instalação.')}</span></div>
        <div class="cl-dir-acts"><button class="btn" data-cl="default-dir">${icon('folder')}${tr('Usar pasta padrão')}</button>
          <button class="btn" data-cl="pick-dir">${icon('edit')}${tr('Escolher pasta')}</button></div>`}
    <div class="cl-members">
      ${members.length ? members.map((s) => `<div class="cl-member" data-sid="${s.id}">
          <span class="badge ${s.status.state}" data-cl-state="${s.id}">${tr(STATE[s.status.state])}</span>
          <div class="cl-m-info"><b>${esc(s.name)}</b><span class="muted small">${esc(s.map)} · ${tr('porta')} ${s.port}</span></div>
          <button class="btn icon" data-cl="remove" title="${tr('Tirar do cluster')}">${icon('x')}</button>
        </div>`).join('')
        : `<div class="mm-empty">${icon('info')}${tr('Nenhum servidor neste cluster.')}</div>`}
    </div>
    <div class="cl-add">
      <select data-cl-add="${c.id}" ${others.length ? '' : 'disabled'}>
        <option value="">${others.length ? tr('+ Adicionar servidor…') : tr('Todos os servidores já estão aqui')}</option>
        ${others.map((s) => `<option value="${s.id}">${esc(s.name)}${clusterOf(s) ? ` (${tr('sai de {c}', { c: esc(clusterOf(s).name) })})` : ''}</option>`).join('')}
      </select>
    </div>
  </article>`;
}

function clFoundHTML() {
  if (!cl.found.length) {
    return `<div class="empty small-empty">${icon('search')}<p>${tr('Nenhuma instalação do ASA encontrada em {root}.', { root: esc(st.installRoot) })}</p></div>`;
  }
  return `<div class="card cl-found">${cl.found.map((f) => {
    const s = f.serverId ? byId(f.serverId) : null;
    return `<div class="cl-row">
      <span class="cl-row-ic">${icon(s ? 'server' : 'folder')}</span>
      <div class="cl-row-info">
        <b>${esc(s ? s.name : f.folder)}</b>
        <span class="muted small mono">${esc(f.dir)}</span>
      </div>
      ${s
        ? `${s.status.state !== 'stopped' ? `<span class="badge ${s.status.state}" data-cl-state="${s.id}">${tr(STATE[s.status.state])}</span>` : ''}
          <label class="cl-pick">${icon('network')}${clusterSelectHTML('cluster', s.clusterId, `data-cl-set="${s.id}"`)}</label>`
        : `<span class="muted small">${tr(f.installed ? 'Não cadastrado no painel' : 'Sem o executável do servidor')}</span>
          <button class="btn" data-cl="import" data-dir="${esc(f.dir)}" ${f.installed ? '' : 'disabled'}>${icon('import')}${tr('Importar')}</button>`}
    </div>`;
  }).join('')}</div>`;
}

// Atualiza só os selos de estado (o refresh roda a cada 3 s e não deve fechar um select aberto).
function clRenderStates() {
  document.querySelectorAll('[data-cl-state]').forEach((el) => {
    const s = byId(el.dataset.clState);
    if (!s) return;
    el.className = `badge ${s.status.state}`;
    el.textContent = tr(STATE[s.status.state]);
  });
}

async function clReload() {
  await clLoad();
  st.servers = await call('ListServers');
  clRender();
  renderSidebar();
}

async function clSetServer(serverId, clusterId) {
  const s = byId(serverId);
  const sv = await call('SetServerCluster', serverId, clusterId);
  await clReload();
  const c = st.clusters.find((x) => x.id === clusterId);
  const later = s && s.status.state !== 'stopped' ? ` ${tr('Vale no próximo início.')}` : '';
  toast((c ? tr('{s} entrou no cluster {c}.', { s: sv.name, c: c.name }) : tr('{s} saiu do cluster.', { s: sv.name })) + later);
}

async function clChange(e) {
  const add = e.target.dataset.clAdd;
  if (add && e.target.value) return clSetServer(e.target.value, add);
  const set = e.target.dataset.clSet;
  if (set !== undefined) {
    const c = st.clusters.find((x) => x.key === e.target.value);
    return clSetServer(set, c ? c.id : '');
  }
}

async function clAction(e) {
  const b = e.target.closest('[data-cl]');
  if (!b) return;
  const card = b.closest('[data-cluster]');
  const c = card ? st.clusters.find((x) => x.id === card.dataset.cluster) : null;
  switch (b.dataset.cl) {
    case 'rescan':
      await clReload();
      return toast(tr('{n} instalação(ões) encontrada(s).', { n: cl.found.length }));
    case 'new': {
      const name = await ask({ title: tr('Novo cluster'), message: tr('Nome do cluster (só aparece no painel). A pasta compartilhada fica em {root}\\clusters.', { root: st.installRoot }),
        ok: tr('Criar'), input: true, placeholder: tr('ex: Cluster do Barboza') });
      if (!name) return;
      const v = await call('CreateCluster', name, '');
      await clReload();
      return toast(tr('Cluster {c} criado. Agora adicione os servidores.', { c: v.name }));
    }
    case 'rename': {
      const name = await ask({ title: tr('Renomear cluster'), message: tr('O -clusterid ({k}) continua o mesmo, então as transferências não se perdem.', { k: c.key }),
        ok: tr('Salvar'), input: true, placeholder: c.name });
      if (!name) return;
      await call('UpdateCluster', c.id, name, c.dir);
      return clReload();
    }
    case 'delete': {
      const ok = await ask({ title: tr('Apagar o cluster {c}?', { c: c.name }), danger: true, ok: tr('Apagar'),
        message: tr('Os servidores saem do cluster no próximo início. A pasta compartilhada e os personagens, dinos e itens enviados para ela não são apagados.') });
      if (!ok) return;
      await call('DeleteCluster', c.id);
      await clReload();
      return toast(tr('Cluster apagado.'));
    }
    case 'remove':
      return clSetServer(b.closest('[data-sid]').dataset.sid, '');
    case 'open-dir':
      return call('OpenFolder', c.dir);
    case 'default-dir':
      await call('UpdateCluster', c.id, c.name, `${st.installRoot}\\clusters\\${c.key}`);
      return clReload();
    case 'pick-dir': {
      const dir = await call('PickFolder', tr('Pasta compartilhada do cluster'), c.dir || st.installRoot);
      if (!dir) return;
      await call('UpdateCluster', c.id, c.name, dir);
      await clReload();
      return toast(tr('Pasta do cluster alterada. Vale no próximo início dos servidores.'));
    }
    case 'import':
      return importDir(b.dataset.dir);
  }
}

// ---------- Config Editor ----------
// Edições ficam em ce.edits (id -> valor; '' = voltar ao padrão, o que apaga a chave do INI)
// até o usuário clicar em Salvar.

const RATES = [1, 2, 3, 5, 10];
const ce = {
  schema: null, tabs: [], byId: {},
  serverId: null, file: 'gus', tab: 'xp', query: '',
  saved: {}, edits: {}, pending: new Set(),
  ini: { file: 'gus', text: '', orig: '', path: '', loaded: false, error: '' },
};

const isNumType = (s) => s.type === 'float' || s.type === 'int';
const isTrue = (v) => /^(true|1)$/i.test(String(v).trim());
const fmtNum = (v) => (v !== '' && Number.isFinite(Number(v)) ? String(Number(v)) : v);
const ceRaw = (id) => (id in ce.edits ? ce.edits[id] : ce.saved[id] ?? '');
const ceVal = (s) => (ceRaw(s.id) !== '' ? ceRaw(s.id) : s.default);
const ceIniDirty = () => ce.ini.loaded && ce.ini.text !== ce.ini.orig;
const ceDirty = () => Object.keys(ce.edits).length > 0 || ceIniDirty();
const ceLocked = () => { const s = byId(ce.serverId); return !s || s.status.state !== 'stopped'; };
const CE_FILES = [['gus', 'GameUserSettings.ini'], ['game', 'Game.ini']];
const ceFileName = (f) => (f === 'gus' ? 'GameUserSettings.ini' : 'Game.ini');
// opções da aba aberta, só do arquivo escolhido na lista lateral
const ceItems = () => ce.schema.filter((s) => s.tab === ce.tab && s.file === ce.file);
const fold = (t) => String(t).normalize('NFD').replace(/[̀-ͯ]/g, '').toLowerCase();

function sameValue(s, a, b) {
  if (a === b) return true;
  if (a === '' || b === '') return false;
  if (isNumType(s)) return Number(a) === Number(b);
  if (s.type === 'bool') return isTrue(a) === isTrue(b);
  return false;
}

function ceSet(id, v) {
  const s = ce.byId[id];
  v = String(v ?? '').trim();
  if (sameValue(s, v, ce.saved[id] ?? '')) delete ce.edits[id];
  else ce.edits[id] = v;
}

async function ceConfirmLeave() {
  if (st.view !== 'config-editor' || !ceDirty()) return true;
  const ok = await ask({ title: tr('Sair sem salvar?'), message: tr('Há alterações não salvas no Config Editor. Elas serão descartadas.'), ok: tr('Descartar'), danger: true });
  if (ok) { ce.edits = {}; ce.ini.loaded = false; }
  return ok;
}

async function openConfigEditor() {
  const main = $('#main');
  if (!st.servers.length) {
    main.innerHTML = `<div class="page">
      <div class="page-head"><div><h1 class="title">Config Editor</h1></div></div>
      <div class="empty">${icon('sliders')}<h3>${tr('Nenhum servidor')}</h3><p>${tr('Crie ou importe um servidor para ajustar as configurações do jogo.')}</p>
      <div class="head-actions"><button class="btn primary" data-nav="servers">${icon('list')}${tr('Ir para Servers')}</button></div></div></div>`;
    return;
  }
  if (!ce.schema) {
    const [schema, tabs] = await Promise.all([call('Schema'), call('ConfigTabs')]);
    ce.schema = schema;
    ce.byId = Object.fromEntries(schema.map((s) => [s.id, s]));
    ce.tabs = [...tabs, { id: 'ini', label: tr('INI avançado'), icon: 'code',
      desc: tr('Edite o arquivo direto, para opções que não aparecem nas abas.') }];
  }
  if (!byId(ce.serverId)) ce.serverId = byId(st.selected) ? st.selected : st.servers[0].id;

  main.innerHTML = `<div class="page ce">
    <div class="page-head">
      <div>
        <h1 class="title">Config Editor</h1>
        <p class="subtitle">${tr('Ajuste as regras do jogo de cada servidor. As mudanças vão para o GameUserSettings.ini e o Game.ini.')}</p>
      </div>
      <label class="ce-server" title="${tr('Servidor que está sendo editado')}">${icon('server')}
        <select id="ce-server">${st.servers.map((s) => `<option value="${s.id}" ${s.id === ce.serverId ? 'selected' : ''}>${esc(s.name)}</option>`).join('')}</select>
      </label>
    </div>
    <div id="ce-status"></div>
    <div class="ce-layout">
      <aside class="ce-rail">
        <label class="ce-search">${icon('search')}<input id="ce-q" placeholder="${tr('Buscar opção…')}" value="${esc(ce.query)}" autocomplete="off"></label>
        <nav class="ce-tabs" id="ce-tabs"></nav>
      </aside>
      <div class="ce-main">
        <div id="ce-body"></div>
        <div id="ce-savebar" class="ce-savebar" hidden></div>
      </div>
    </div>
  </div>`;

  $('#ce-server').addEventListener('change', (e) => run(async () => {
    const next = e.target.value;
    if (ceDirty() && !(await ask({ title: tr('Trocar de servidor?'), message: tr('As alterações não salvas deste servidor serão descartadas.'), ok: tr('Descartar e trocar'), danger: true }))) {
      e.target.value = ce.serverId;
      return;
    }
    ce.serverId = next;
    await ceLoad();
  }));
  $('#ce-q').addEventListener('input', (e) => { ce.query = e.target.value; ceRenderTabs(); ceRenderBody(); });
  $('#ce-tabs').addEventListener('click', (e) => {
    const b = e.target.closest('[data-cetab]');
    if (b) run(() => ceSwitchTab(...b.dataset.cetab.split(':')));
  });
  const body = $('#ce-body');
  body.addEventListener('input', ceOnInput);
  body.addEventListener('click', (e) => run(() => ceOnClick(e)));

  await ceLoad();
}

async function ceSwitchTab(file, tab) {
  const leavingIni = ce.tab === 'ini' && (tab !== 'ini' || file !== ce.file);
  if (leavingIni && ceIniDirty()
    && !(await ask({ title: tr('Sair do INI sem salvar?'), message: tr('As mudanças no texto do arquivo serão perdidas.'), ok: tr('Descartar'), danger: true }))) return;
  if (leavingIni || tab !== 'ini') ce.ini.loaded = false;
  ce.file = file;
  ce.tab = tab;
  ce.query = '';
  $('#ce-q').value = '';
  ceRenderTabs();
  ceRenderBody();
  $('main').scrollTop = 0;
}

async function ceFetchSaved() {
  const [saved, pending] = await Promise.all([call('GetSettings', ce.serverId), call('PendingSettings', ce.serverId)]);
  ce.saved = saved;
  ce.pending = new Set(pending || []);
}

async function ceLoad() {
  ce.edits = {};
  ce.ini.loaded = false;
  await ceFetchSaved();
  ceRenderAll();
}

function ceRenderAll() {
  ceRenderStatus();
  ceRenderTabs();
  ceRenderBody();
}

function ceRenderStatus() {
  const el = $('#ce-status');
  if (!el) return;
  const s = byId(ce.serverId);
  const html = s && ceLocked()
    ? `<div class="banner warn">${icon('alert')}<div>${tr('<b>{name}</b> está {state}. Você pode salvar normalmente: as alterações ficam guardadas e são gravadas nos INIs quando o servidor parar, valendo no próximo início.',
       { name: esc(s.name), state: tr(STATE[s.status.state]).toLowerCase() })}</div></div>`
    : '';
  if (el.innerHTML !== html) el.innerHTML = html;
  ceRenderSavebar();
  const iniSave = $('[data-action="ce-ini-save"]');
  if (iniSave) iniSave.disabled = ceLocked() || Object.keys(ce.edits).length > 0;
}

function ceTabCount(file, tab) {
  return Object.keys(ce.edits).filter((id) => ce.byId[id]?.tab === tab && ce.byId[id]?.file === file).length;
}

// Lista lateral: uma seção por arquivo, com as abas que têm opções daquele arquivo + o INI avançado.
function ceRenderTabs() {
  const el = $('#ce-tabs');
  if (!el) return;
  el.innerHTML = CE_FILES.map(([file, name]) => {
    const tabs = ce.tabs.filter((t) => t.id === 'ini' || ce.schema.some((s) => s.tab === t.id && s.file === file));
    const total = Object.keys(ce.edits).filter((id) => ce.byId[id]?.file === file).length;
    return `<div class="ce-cat"><div class="ce-cat-head">${icon('file')}<span>${name}</span>${total ? `<span class="ce-count">${total}</span>` : ''}</div>
      ${tabs.map((t) => {
        const n = t.id === 'ini' ? (ceIniDirty() && ce.file === file ? '•' : 0) : ceTabCount(file, t.id);
        const on = !ce.query && ce.tab === t.id && ce.file === file;
        return `<button data-cetab="${file}:${t.id}" class="${on ? 'active' : ''}">
          ${icon(t.icon)}<span>${esc(t.label)}</span>${n ? `<span class="ce-count">${n}</span>` : ''}</button>`;
      }).join('')}</div>`;
  }).join('');
}

function ceRenderSavebar() {
  const el = $('#ce-savebar');
  if (!el) return;
  const n = Object.keys(ce.edits).length;
  el.hidden = !n;
  if (!n) return;
  const files = [...new Set(Object.keys(ce.edits).map((id) => ceFileName(ce.byId[id].file)))].join(tr(' e '));
  el.innerHTML = `<span class="ce-savebar-txt"><b>${n}</b> ${tr(n === 1 ? 'alteração não salva' : 'alterações não salvas')} <span class="muted">· ${files}</span></span>
    <span class="spacer"></span>
    <button class="btn" data-action="ce-discard">${icon('restart')}${tr('Descartar')}</button>
    <button class="btn primary" data-action="ce-save">${icon('save')}${tr(ceLocked() ? 'Salvar para o próximo início' : 'Salvar')}</button>`;
}

function ceRenderBody() {
  const el = $('#ce-body');
  if (!el) return;
  if (ce.query.trim()) {
    const q = fold(ce.query.trim());
    const hits = ce.schema.filter((s) => fold(`${s.label} ${s.key} ${s.desc || ''} ${s.group}`).includes(q));
    if (!hits.length) {
      el.innerHTML = `<div class="empty small-empty">${icon('search')}<p>${tr('Nenhuma opção encontrada para “{q}”.', { q: esc(ce.query) })}</p></div>`;
      return;
    }
    const tabLabel = Object.fromEntries(ce.tabs.map((t) => [t.id, t.label]));
    el.innerHTML = ceGroupsHTML(hits, (s) => `${ceFileName(s.file)} › ${tabLabel[s.tab]} › ${s.group}`);
    return;
  }
  let tab = ce.tabs.find((t) => t.id === ce.tab);
  if (!tab || (tab.id !== 'ini' && !ceItems().length)) {
    // aba sem opções neste arquivo: volta para a primeira que tem
    tab = ce.tabs.find((t) => ce.schema.some((s) => s.tab === t.id && s.file === ce.file));
    ce.tab = tab.id;
    ceRenderTabs();
  }
  if (tab.id === 'ini') return ceRenderIni(el, tab);
  const items = ceItems();
  el.innerHTML = `<div class="ce-crumb">${ceFileName(ce.file)} <span>›</span> <b>${esc(tab.label)}</b></div>
    <p class="ce-tabdesc">${esc(tab.desc)}</p>
    ${tab.quickRate && items.some((s) => s.rate) ? `<div id="ce-quick">${ceQuickHTML(items)}</div>` : ''}
    ${ceGroupsHTML(items, (s) => s.group)}`;
}

function ceGroupsHTML(items, groupOf) {
  const groups = new Map();
  for (const s of items) {
    const g = groupOf(s);
    if (!groups.has(g)) groups.set(g, []);
    groups.get(g).push(s);
  }
  return [...groups].map(([g, list]) => `<section class="ce-group card">
    <h3>${esc(g)}</h3>${list.map(ceRowHTML).join('')}</section>`).join('');
}

function ceQuickHTML(items) {
  const rated = items.filter((s) => s.rate);
  const target = (s, x) => (s.inverse ? Math.round((1 / x) * 1000) / 1000 : x);
  const active = RATES.find((x) => rated.every((s) => Number(ceVal(s)) === target(s, x)));
  return `<div class="ce-quick card">
    <div class="ce-quick-txt">${icon('bolt')}<div><b>${tr('Taxa rápida')}</b>
      <small>${tr('Aplica de uma vez nas {n} opções marcadas com {bolt} desta aba. Opções de tempo/intervalo (menor = mais rápido) recebem 1/x.', { n: rated.length, bolt: icon('bolt') })}</small></div></div>
    <div class="ce-quick-btns">${RATES.map((x) => `<button class="btn ${x === active ? 'primary' : ''}" data-rate="${x}">${x}x</button>`).join('')}</div>
  </div>`;
}

function ceRowHTML(s) {
  const raw = ceRaw(s.id);
  const def = s.type === 'bool' ? tr(isTrue(s.default) ? 'ligado' : 'desligado') : (s.default === '' ? tr('vazio') : fmtNum(s.default));
  const pend = ce.pending.has(s.id) && !(s.id in ce.edits);
  return `<div class="ce-row ${s.id in ce.edits ? 'dirty' : ''} ${raw !== '' ? 'custom' : ''}" data-row="${esc(s.id)}">
    <div class="ce-info">
      <div class="ce-label">${s.rate ? `<span class="ce-bolt" title="${tr('Entra na taxa rápida')}">${icon('bolt')}</span>` : ''}${esc(s.label)}${pend ? `<span class="ce-pend" title="${tr('Salva, mas só será gravada nos INIs quando o servidor parar.')}">${icon('clock')}${tr('próximo início')}</span>` : ''}</div>
      ${s.desc ? `<div class="ce-desc">${esc(s.desc)}</div>` : ''}
      <div class="ce-key">${ce.query.trim() ? `${ceFileName(s.file)} · ` : ''}${esc(s.key)} · ${tr('padrão')}: ${esc(def)}</div>
    </div>
    <div class="ce-ctl">${ceControlHTML(s)}</div>
    <button class="ce-reset" data-ce-reset="${esc(s.id)}" title="${tr('Voltar ao padrão')} (${esc(def)})" ${raw === '' ? 'disabled' : ''}>${icon('restart')}</button>
  </div>`;
}

function ceControlHTML(s) {
  const v = ceVal(s);
  const id = esc(s.id);
  if (s.type === 'bool') {
    return `<label class="switch"><input type="checkbox" data-ce="${id}" ${isTrue(v) ? 'checked' : ''}><span></span></label>`;
  }
  if (s.type === 'string') return `<input class="ce-text" data-ce="${id}" value="${esc(v)}">`;
  const slider = s.max > s.min
    ? `<input type="range" data-ce-range="${id}" min="${s.min}" max="${s.max}" step="${s.step || 1}" value="${Math.min(s.max, Math.max(s.min, Number(v) || 0))}">`
    : '';
  return `<div class="ce-num ${slider ? '' : 'solo'}">${slider}<input type="number" data-ce="${id}" step="${s.type === 'int' ? 1 : 'any'}" value="${esc(fmtNum(v))}"></div>`;
}

function ceAfterEdit(id) {
  const row = document.querySelector(`[data-row="${CSS.escape(id)}"]`);
  if (row) {
    row.classList.toggle('dirty', id in ce.edits);
    row.classList.toggle('custom', ceRaw(id) !== '');
    row.querySelector('.ce-reset').disabled = ceRaw(id) === '';
  }
  const quick = $('#ce-quick');
  if (quick) quick.innerHTML = ceQuickHTML(ceItems());
  ceRenderTabs();
  ceRenderSavebar();
}

function ceOnInput(e) {
  const t = e.target;
  if (t.id === 'ce-ini-text') {
    ce.ini.text = t.value;
    ceRenderTabs();
    return;
  }
  const rangeId = t.dataset.ceRange;
  if (rangeId) {
    const num = t.parentElement.querySelector('input[type=number]');
    num.value = fmtNum(t.value);
    ceSet(rangeId, num.value);
    return ceAfterEdit(rangeId);
  }
  const id = t.dataset.ce;
  if (!id) return;
  if (t.type === 'checkbox') {
    ceSet(id, t.checked ? 'True' : 'False');
  } else {
    ceSet(id, t.value);
    const range = t.parentElement.querySelector('input[type=range]');
    if (range && t.value !== '') range.value = t.value;
  }
  ceAfterEdit(id);
}

async function ceOnClick(e) {
  const reset = e.target.closest('[data-ce-reset]');
  if (reset) {
    const id = reset.dataset.ceReset;
    ceSet(id, '');
    const row = reset.closest('.ce-row');
    row.outerHTML = ceRowHTML(ce.byId[id]);
    return ceAfterEdit(id);
  }
  const rate = e.target.closest('[data-rate]');
  if (rate) {
    const x = Number(rate.dataset.rate);
    for (const s of ceItems().filter((o) => o.rate)) {
      ceSet(s.id, x === 1 ? '' : String(s.inverse ? Math.round((1 / x) * 1000) / 1000 : x));
      if (x === 1 && !sameValue(s, ceVal(s), '1')) ceSet(s.id, '1.0');
    }
    ceRenderBody();
    ceRenderTabs();
    ceRenderSavebar();
    return toast(tr('Taxa {x}x aplicada nesta aba. Clique em Salvar para gravar.', { x }));
  }
}

async function ceSave() {
  const n = Object.keys(ce.edits).length;
  if (!n) return;
  const s = byId(ce.serverId);
  const clampOn = Object.keys(ce.edits).some((id) => ce.byId[id].key === 'ClampItemStats' && isTrue(ce.edits[id]));
  if (clampOn && !(await ask({ title: tr('Ativar o limite de atributos dos itens?'), ok: tr('Ativar e salvar'),
    message: tr('Armas, selas e armaduras que já existem acima do teto oficial serão reduzidas de forma permanente quando o servidor carregar o save. Faça um backup da pasta ShooterGame\\Saved\\SavedArks antes.') }))) return;
  const later = ceLocked();
  await call('SaveSettings', ce.serverId, ce.edits);
  await ceFetchSaved();
  ce.edits = {};
  if (later) toast(tr(n === 1 ? '{n} alteração guardada. Ela será aplicada no próximo início de {name}.' : '{n} alterações guardadas. Elas serão aplicadas no próximo início de {name}.', { n, name: s.name }));
  else toast(tr(n === 1 ? '{n} alteração salva nos INIs de {name}.' : '{n} alterações salvas nos INIs de {name}.', { n, name: s.name }));
  refresh();
  ceRenderAll();
}

// --- INI avançado ---

function ceRenderIni(el, tab) {
  const crumb = `<div class="ce-crumb">${ceFileName(ce.file)} <span>›</span> <b>${esc(tab.label)}</b></div>`;
  if (!ce.ini.loaded || ce.ini.file !== ce.file) {
    el.innerHTML = `${crumb}<p class="ce-tabdesc">${esc(tab.desc)}</p><div class="card muted">${tr('Carregando…')}</div>`;
    ce.ini.loaded = false;
    ceIniLoad(ce.file);
    return;
  }
  const pending = Object.keys(ce.edits).length;
  el.innerHTML = `${crumb}<p class="ce-tabdesc">${esc(tab.desc)}</p>
    ${pending ? `<div class="banner warn">${icon('alert')}<div>${tr('Há {n} alteração(ões) das abas ainda não salvas. Salve ou descarte antes de editar o arquivo direto.', { n: pending })}</div></div>` : ''}
    <div class="card ce-ini">
      <div class="ce-ini-head">
        <code class="ce-ini-path" title="${esc(ce.ini.path)}">${esc(ce.ini.path)}</code>
        <span class="spacer"></span>
        <button class="btn" data-action="ce-ini-reload">${icon('restart')}${tr('Recarregar')}</button>
        <button class="btn primary" data-action="ce-ini-save">${icon('save')}${tr('Salvar arquivo')}</button>
      </div>
      ${ce.ini.error ? `<div class="banner">${icon('info')}<div>${esc(ce.ini.error)}</div></div>` : ''}
      <textarea id="ce-ini-text" spellcheck="false" wrap="off"></textarea>
      <p class="muted small">${tr('A cada gravação o arquivo anterior fica salvo como <code>.bak</code> na mesma pasta.')}</p>
    </div>`;
  $('#ce-ini-text').value = ce.ini.text;
  ceRenderStatus();
}

async function ceIniLoad(file) {
  ce.ini.file = file;
  try {
    const doc = await call('GetIni', ce.serverId, file);
    Object.assign(ce.ini, { text: doc.content, orig: doc.content, path: doc.path, error: '' });
  } catch (e) {
    Object.assign(ce.ini, { text: '', orig: '', path: '', error: tr('O arquivo ainda não existe ({err}). Ao salvar, ele será criado.', { err: e.message }) });
  }
  ce.ini.loaded = true;
  if (st.view === 'config-editor' && ce.tab === 'ini' && !ce.query) {
    ceRenderBody();
    ceRenderTabs();
  }
}

async function ceIniSave() {
  const doc = await call('SaveIni', ce.serverId, ce.ini.file, ce.ini.text);
  Object.assign(ce.ini, { text: doc.content, orig: doc.content, path: doc.path, error: '' });
  await ceFetchSaved();
  toast(tr('{file} salvo.', { file: ceFileName(ce.ini.file) }));
  ceRenderBody();
  ceRenderTabs();
}

// ---------- Mod Manager ----------
// A lista de mods do servidor é o campo "mods" (IDs do CurseForge, na ordem passada ao
// servidor em -mods=). Os detalhes (nome, logo...) vêm da API do CurseForge na hora.

const mm = {
  serverId: null, hasKey: false,
  info: {}, // id -> dados do mod vindos do CurseForge (só em memória)
  query: '', sort: 2, classId: 0, classes: null,
  results: [], total: 0, error: '', loading: false, timer: null,
};
const MM_SORTS = [[2, 'Popularidade'], [6, 'Mais baixados'], [3, 'Atualizados recentemente'], [11, 'Lançamentos recentes'], [4, 'Nome']];

const modIds = (s) => (s?.mods ? s.mods.split(',').map(Number).filter((n) => n > 0) : []);
const fmtCount = (n) => new Intl.NumberFormat(LANG, { notation: 'compact', maximumFractionDigits: 1 }).format(n || 0);
const fmtDate = (d) => (d ? new Date(d).toLocaleDateString(LANG) : '');

function openURL(url) {
  if (!url) return;
  if (window.runtime?.BrowserOpenURL) window.runtime.BrowserOpenURL(url);
  else window.open(url, '_blank');
}

async function openModManager() {
  const main = $('#main');
  if (!st.servers.length) {
    main.innerHTML = `<div class="page">
      <div class="page-head"><div><h1 class="title">Mod Manager</h1></div></div>
      <div class="empty">${icon('puzzle')}<h3>${tr('Nenhum servidor')}</h3><p>${tr('Crie ou importe um servidor para gerenciar os mods dele.')}</p>
      <div class="head-actions"><button class="btn primary" data-nav="servers">${icon('list')}${tr('Ir para Servers')}</button></div></div></div>`;
    return;
  }
  mm.hasKey = !!(await call('GetConfig')).curseforgeKey;
  if (!byId(mm.serverId)) mm.serverId = byId(st.selected) ? st.selected : st.servers[0].id;

  main.innerHTML = `<div class="page mm">
    <div class="page-head">
      <div>
        <h1 class="title">Mod Manager</h1>
        <p class="subtitle">${tr('Procure mods no CurseForge e escolha quais cada servidor carrega. O servidor baixa os mods sozinho ao iniciar.')}</p>
      </div>
      <label class="ce-server" title="${tr('Servidor que está sendo editado')}">${icon('server')}
        <select id="mm-server">${st.servers.map((s) => `<option value="${s.id}" ${s.id === mm.serverId ? 'selected' : ''}>${esc(s.name)}</option>`).join('')}</select>
      </label>
    </div>
    <div id="mm-status"></div>
    <section class="card mm-installed">
      <div class="mm-sec-head">
        <h3>${tr('Mods do servidor')} <span class="nav-badge" id="mm-count">0</span></h3>
        <form id="mm-add-id" class="mm-add-id" autocomplete="off">
          <input name="id" inputmode="numeric" placeholder="${tr('ID do mod (ex: 928708)')}">
          <button class="btn">${icon('plus')}${tr('Adicionar por ID')}</button>
        </form>
      </div>
      <div id="mm-list"></div>
      <p class="muted small">${tr('A ordem da lista é a ordem de carregamento enviada ao servidor (-mods). Use as setas para reorganizar.')}</p>
    </section>
    <section class="mm-browse">
      <div class="mm-sec-head"><h3>${tr('Procurar no CurseForge')}</h3></div>
      <div id="mm-browse"></div>
    </section>
    <p class="mm-attrib muted small">${tr('Dados de mods fornecidos pela API do CurseForge.')}</p>
  </div>`;

  $('#mm-server').addEventListener('change', (e) => run(async () => {
    mm.serverId = e.target.value;
    await mmLoadInstalled();
    mmRenderResults();
  }));
  $('#mm-add-id').addEventListener('submit', (e) => {
    e.preventDefault();
    const inp = e.target.elements['id'];
    const id = parseInt((inp.value.match(/\d+/) || [''])[0], 10);
    if (!id) return toast(tr('Digite o número do mod (o Project ID na página do CurseForge).'), 'warn');
    run(async () => { await mmAdd(id); inp.value = ''; });
  });
  $('.page.mm').addEventListener('click', (e) => {
    const b = e.target.closest('[data-mm]');
    if (b && !b.disabled) run(() => mmAction(b.dataset.mm, Number(b.dataset.id), b));
  });

  mmRenderStatus();
  mmRenderBrowse();
  await mmLoadInstalled();
  if (mm.hasKey) {
    mmLoadClasses();
    if (!mm.results.length) mmSearch(true);
  }
}

function mmRenderStatus() {
  const el = $('#mm-status');
  if (!el) return;
  const s = byId(mm.serverId);
  const html = s && s.status.state !== 'stopped'
    ? `<div class="banner warn">${icon('info')}<div>${tr('<b>{name}</b> está {state}. As mudanças nos mods valem a partir do próximo início do servidor.',
      { name: esc(s.name), state: tr(STATE[s.status.state]).toLowerCase() })}</div></div>`
    : '';
  if (el.innerHTML !== html) el.innerHTML = html;
}

async function mmLoadInstalled() {
  const ids = modIds(byId(mm.serverId));
  mmRenderInstalled();
  const missing = ids.filter((id) => !mm.info[id]);
  if (mm.hasKey && missing.length) {
    try {
      for (const m of await call('CFMods', missing)) mm.info[m.id] = m;
    } catch (e) {
      toast(e.message, 'err');
    }
    mmRenderInstalled();
  }
}

function mmRenderInstalled() {
  const el = $('#mm-list');
  if (!el) return;
  const ids = modIds(byId(mm.serverId));
  $('#mm-count').textContent = ids.length;
  if (!ids.length) {
    el.innerHTML = `<div class="mm-empty">${icon('puzzle')}<span>${tr('Nenhum mod neste servidor ainda. Procure abaixo ou adicione pelo ID.')}</span></div>`;
    return;
  }
  el.innerHTML = ids.map((id, i) => {
    const m = mm.info[id];
    const meta = m
      ? [m.authors.length ? tr('por {who}', { who: esc(m.authors.join(', ')) }) : '', m.updated ? tr('atualizado em {date}', { date: fmtDate(m.updated) }) : '', `ID ${id}`]
      : [`ID ${id}`, mm.hasKey ? tr('detalhes indisponíveis') : tr('configure a chave da API para ver os detalhes')];
    return `<div class="mm-row">
      <span class="mm-ord">${i + 1}</span>
      ${m?.logo ? `<img class="mm-logo" src="${esc(m.logo)}" alt="" loading="lazy">` : `<div class="mm-logo none">${icon('puzzle')}</div>`}
      <div class="mm-info">
        <div class="mm-name">${esc(m?.name || tr('Mod {id}', { id }))}</div>
        <div class="mm-meta">${meta.filter(Boolean).join(' · ')}</div>
      </div>
      <div class="mm-acts">
        <button class="btn icon rot" data-mm="up" data-id="${id}" title="${tr('Subir')}" ${i === 0 ? 'disabled' : ''}>${icon('chevron')}</button>
        <button class="btn icon" data-mm="down" data-id="${id}" title="${tr('Descer')}" ${i === ids.length - 1 ? 'disabled' : ''}>${icon('chevron')}</button>
        <button class="btn icon" data-mm="open" data-id="${id}" title="${tr('Abrir no CurseForge')}" ${m?.url ? '' : 'disabled'}>${icon('globe')}</button>
        <button class="btn icon danger" data-mm="remove" data-id="${id}" title="${tr('Remover do servidor')}">${icon('trash')}</button>
      </div>
    </div>`;
  }).join('');
}

function mmRenderBrowse() {
  const el = $('#mm-browse');
  if (!el) return;
  if (!mm.hasKey) {
    el.innerHTML = `<div class="card mm-nokey">
      ${icon('plug')}
      <div>
        <h3>${tr('Conecte o painel ao CurseForge')}</h3>
        <p>${tr('Para procurar mods, o painel usa a API oficial do CurseForge, que exige uma chave gratuita. Peça a sua no CurseForge (formulário de acesso à API para desenvolvedores) e cole nas configurações do painel.')}</p>
        <p class="muted small">${tr('Sem a chave você ainda pode adicionar mods pelo ID (o número "Project ID" na página do mod).')}</p>
        <div class="head-actions">
          <button class="btn" data-mm="key-help">${icon('globe')}${tr('Como conseguir a chave')}</button>
          <button class="btn primary" data-action="panel-config">${icon('gear')}${tr('Colar a chave')}</button>
        </div>
      </div>
    </div>`;
    return;
  }
  el.innerHTML = `<div class="mm-bar">
      <label class="ce-search mm-q">${icon('search')}<input id="mm-q" placeholder="${tr('Buscar mods pelo nome ou autor…')}" value="${esc(mm.query)}" autocomplete="off"></label>
      <select id="mm-sort">${MM_SORTS.map(([v, l]) => `<option value="${v}" ${v === mm.sort ? 'selected' : ''}>${tr(l)}</option>`).join('')}</select>
    </div>
    <div class="ce-tabs mm-classes" id="mm-classes"></div>
    <div id="mm-results"></div>`;
  $('#mm-q').addEventListener('input', (e) => {
    mm.query = e.target.value;
    clearTimeout(mm.timer);
    mm.timer = setTimeout(() => mmSearch(true), 450);
  });
  $('#mm-sort').addEventListener('change', (e) => { mm.sort = Number(e.target.value); mmSearch(true); });
  mmRenderClasses();
  mmRenderResults();
}

async function mmLoadClasses() {
  if (mm.classes) return mmRenderClasses();
  try {
    mm.classes = await call('CFClasses');
  } catch {
    mm.classes = [];
  }
  mmRenderClasses();
}

function mmRenderClasses() {
  const el = $('#mm-classes');
  if (!el) return;
  const list = [{ id: 0, name: tr('Tudo') }, ...(mm.classes || [])];
  el.innerHTML = list.length > 1 ? list.map((c) =>
    `<button data-mm="class" data-id="${c.id}" class="${c.id === mm.classId ? 'active' : ''}">${esc(c.name)}</button>`).join('') : '';
}

async function mmSearch(reset) {
  if (reset) Object.assign(mm, { results: [], total: 0, error: '' });
  mm.loading = true;
  mmRenderResults();
  const query = mm.query;
  try {
    const page = await call('CFSearch', query, mm.sort, mm.classId, mm.results.length);
    if (query !== mm.query) return; // chegou uma busca mais nova
    mm.results.push(...page.mods);
    mm.total = page.total;
    for (const m of page.mods) mm.info[m.id] = m;
  } catch (e) {
    mm.error = e.message;
  } finally {
    mm.loading = false;
  }
  mmRenderResults();
  mmRenderInstalled();
}

function mmRenderResults() {
  const el = $('#mm-results');
  if (!el) return;
  if (mm.error) {
    el.innerHTML = `<div class="banner warn">${icon('alert')}<div>${esc(mm.error)}</div></div>
      <div class="head-actions"><button class="btn" data-mm="retry">${icon('restart')}${tr('Tentar de novo')}</button>
      <button class="btn" data-action="panel-config">${icon('gear')}${tr('Configurações do painel')}</button></div>`;
    return;
  }
  const installed = new Set(modIds(byId(mm.serverId)));
  const cards = mm.results.map((m) => {
    const on = installed.has(m.id);
    return `<article class="mm-card ${on ? 'on' : ''}">
      ${m.logo ? `<img class="mm-logo lg" src="${esc(m.logo)}" alt="" loading="lazy">` : `<div class="mm-logo lg none">${icon('puzzle')}</div>`}
      <div class="mm-card-body">
        <div class="mm-name link" data-mm="open" data-id="${m.id}" title="${tr('Abrir no CurseForge')}">${esc(m.name)}</div>
        <div class="mm-meta">${m.authors.length ? tr('por {who}', { who: esc(m.authors.join(', ')) }) : ''}</div>
        <p class="mm-sum">${esc(m.summary)}</p>
        <div class="mm-stats">
          <span title="${tr('Downloads')}">${icon('download')}${fmtCount(m.downloads)}</span>
          <span title="${tr('Última atualização')}">${icon('restart')}${fmtDate(m.updated)}</span>
          <span class="muted">ID ${m.id}</span>
        </div>
      </div>
      ${on
        ? `<button class="btn mm-toggle" data-mm="remove" data-id="${m.id}" title="${tr('Remover do servidor')}">✓ ${tr('No servidor')}</button>`
        : `<button class="btn primary mm-toggle" data-mm="add" data-id="${m.id}">${icon('plus')}${tr('Adicionar')}</button>`}
    </article>`;
  }).join('');
  const empty = !mm.loading && !mm.results.length ? `<div class="mm-empty">${icon('search')}<span>${tr('Nenhum mod encontrado.')}</span></div>` : '';
  const more = mm.loading
    ? `<div class="mm-more muted">${tr('Carregando…')}</div>`
    : mm.results.length < mm.total
      ? `<div class="mm-more"><button class="btn" data-mm="more">${tr('Carregar mais ({n} de {total})', { n: mm.results.length, total: fmtCount(mm.total) })}</button></div>`
      : '';
  el.innerHTML = `<div class="mm-grid">${cards}</div>${empty}${more}`;
}

async function mmSave(ids, msg) {
  const res = await call('SetServerMods', mm.serverId, ids);
  st.servers = st.servers.map((s) => (s.id === res.id ? res : s));
  mmRenderInstalled();
  mmRenderResults();
  renderSidebar();
  if (msg) toast(res.status.state === 'stopped' ? msg : `${msg} ${tr('Vale a partir do próximo início do servidor.')}`);
}

async function mmAdd(id) {
  const ids = modIds(byId(mm.serverId));
  if (ids.includes(id)) return toast(tr('Esse mod já está no servidor.'), 'warn');
  await mmSave([...ids, id], tr('Mod adicionado.'));
  if (!mm.info[id] && mm.hasKey) await mmLoadInstalled();
}

async function mmAction(name, id) {
  const ids = modIds(byId(mm.serverId));
  const i = ids.indexOf(id);
  switch (name) {
    case 'add': return mmAdd(id);
    case 'remove': {
      const label = mm.info[id]?.name || tr('Mod {id}', { id });
      if (!(await ask({ title: tr('Remover "{name}"?', { name: label }), ok: tr('Remover'), danger: true,
        message: tr('O mod sai da lista do servidor. Itens e dinos desse mod no save podem sumir quando o servidor iniciar sem ele.') }))) return;
      return mmSave(ids.filter((x) => x !== id), tr('Mod removido.'));
    }
    case 'up':
    case 'down': {
      const j = name === 'up' ? i - 1 : i + 1;
      if (i < 0 || j < 0 || j >= ids.length) return;
      [ids[i], ids[j]] = [ids[j], ids[i]];
      return mmSave(ids);
    }
    case 'open': return openURL(mm.info[id]?.url || `https://www.curseforge.com/ark-survival-ascended/search?search=${id}`);
    case 'class':
      mm.classId = id;
      mmRenderClasses();
      return mmSearch(true);
    case 'more': return mmSearch(false);
    case 'retry': return mmSearch(true);
    case 'key-help': return openURL('https://support.curseforge.com/en/support/solutions/articles/9000208346-about-the-curseforge-api-and-how-to-apply-for-a-key');
  }
}


// ---------- ações ----------

async function action(name, el) {
  const id = el.dataset.id || st.selected;
  const s = byId(id);
  switch (name) {
    case 'new':
      return openForm('new', { name: '', sessionName: '', installDir: '', map: 'TheIsland_WP', maxPlayers: 70, serverPassword: '',
        adminPassword: randomPw(), clusterId: '', mods: '', extraArgs: '', battlEye: false, crossplay: false, autoRestart: true, hideConsole: true, ...nextPorts() });
    case 'import': {
      const dir = await call('PickFolder', tr('Selecione a pasta do servidor ASA (onde fica a pasta ShooterGame)'), st.installRoot);
      if (!dir) return;
      return importDir(dir);
    }
    case 'duplicate':
      return openForm('duplicate', { ...s, name: `${s.name} ${tr('(cópia)')}`, sessionName: `${s.sessionName} 2`, installDir: '', ...nextPorts() }, s.id);
    case 'manage':
      return navigate('server', { selected: id, tab: 'geral' });
    case 'start-all': {
      const list = st.servers.filter((o) => o.status.state === 'stopped' && o.installed);
      if (!list.length) return toast(tr('Nenhum servidor parado e instalado para iniciar.'), 'warn');
      for (const o of list) await call('Start', o.id).catch((e) => toast(`${o.name}: ${e.message}`, 'err'));
      toast(tr('Iniciando {n} servidor(es)…', { n: list.length }));
      return refresh();
    }
    case 'restart': {
      const s = byId(id);
      const ok = await ask({ title: tr('Reiniciar {s}?', { s: s ? s.name : '' }), ok: tr('Reiniciar'),
        message: tr('O painel salva o mundo, fecha o servidor e inicia de novo. Quem estiver conectado cai e pode entrar de novo quando ele voltar. Alterações pendentes do Config Editor são aplicadas agora.') });
      if (!ok) return;
    }
    // falls through
    case 'start':
    case 'stop':
      await call({ start: 'Start', stop: 'Stop', restart: 'Restart' }[name], id);
      if (name !== 'stop' && byId(id)?.outdated) {
        toast(tr('Servidor desatualizado: o painel atualiza e depois inicia. Acompanhe no Console.'));
        await refresh();
        return navigate('server', { selected: id, tab: 'console' });
      }
      toast(tr({ start: 'Iniciando servidor…', stop: 'Parando servidor (salvando o mundo)…', restart: 'Reiniciando servidor…' }[name]));
      return refresh();
    case 'update':
      return startInstall(id);
    case 'delete': {
      const yes = await ask({ title: tr('Excluir "{name}"?', { name: s.name }), danger: true, ok: tr('Excluir'),
        message: tr('O servidor sai do painel. Os arquivos em {dir} NÃO são apagados.', { dir: s.installDir }) });
      if (!yes) return;
      await call('DeleteServer', id);
      toast(tr('Servidor removido do painel.'));
      await refresh();
      return navigate('servers');
    }
    case 'open-folder':
      return call('OpenFolder', s.installDir);
    case 'pick-install-dir': {
      const form = $('#srv-form');
      const dir = await call('PickFolder', tr('Pasta de instalação do servidor'), form.installDir.value || st.installRoot);
      if (dir) {
        form.installDir.value = dir;
        form.dispatchEvent(new Event('dir-picked'));
      }
      return;
    }
    case 'panel-config':
      return openPanelConfig();
    case 'check-app-update':
      return checkAppUpdate(true);
    case 'app-update':
      return installAppUpdate();
    case 'test-cf-key': {
      const key = $('#cfg-form').curseforgeKey.value;
      const game = await call('CFTestKey', key);
      return toast(tr('Chave funcionando: {game}.', { game }));
    }
    case 'ce-save': return ceSave();
    case 'ce-discard': {
      if (!(await ask({ title: tr('Descartar alterações?'), message: tr('As mudanças feitas nas abas voltam ao que está salvo no INI.'), ok: tr('Descartar'), danger: true }))) return;
      ce.edits = {};
      return ceRenderAll();
    }
    case 'ce-ini-save': return ceIniSave();
    case 'ce-ini-reload': {
      if (ceIniDirty() && !(await ask({ title: tr('Recarregar o arquivo?'), message: tr('As mudanças no texto serão perdidas.'), ok: tr('Recarregar'), danger: true }))) return;
      return ceIniLoad(ce.ini.file);
    }
    case 'broadcast': {
      const msg = await ask({ title: 'Broadcast', message: tr('Mensagem para todos os jogadores:'), input: true, ok: tr('Enviar') });
      if (msg) sendRcon(`Broadcast ${msg}`);
    }
  }
}

document.addEventListener('click', (e) => {
  const toggle = e.target.closest('[data-toggle]');
  if (toggle) {
    st.navOpen[toggle.dataset.toggle] = !st.navOpen[toggle.dataset.toggle];
    localStorage.setItem('navOpen', JSON.stringify(st.navOpen));
    return renderSidebar();
  }
  const nav = e.target.closest('[data-nav]');
  if (nav) {
    if (nav.dataset.nav === st.view && st.view === 'config-editor') return;
    return run(async () => { if (await ceConfirmLeave()) navigate(nav.dataset.nav); });
  }

  const cons = e.target.closest('[data-console]');
  if (cons) {
    if (st.view === 'server' && st.selected === cons.dataset.console) {
      st.tab = 'console';
      return renderTab();
    }
    return navigate('server', { selected: cons.dataset.console, tab: 'console' });
  }

  const open = e.target.closest('[data-open]');
  if (open) return navigate('server', { selected: open.dataset.open, tab: 'geral' });

  const tab = e.target.closest('[data-tab]');
  if (tab && tab.dataset.tab !== st.tab) {
    st.tab = tab.dataset.tab;
    return renderTab();
  }

  const rc = e.target.closest('[data-rcon]');
  if (rc) {
    return run(async () => {
      if (rc.dataset.confirm && !(await ask({ title: tr('Confirmar comando'), message: rc.dataset.confirm, danger: true, ok: tr('Executar') }))) return;
      sendRcon(rc.dataset.rcon);
    });
  }

  const act = e.target.closest('[data-action]');
  if (act && !act.disabled) run(() => action(act.dataset.action, act));
});

// ---------- configurações do painel ----------

async function openPanelConfig() {
  const cfg = await call('GetConfig');
  const f = $('#cfg-form');
  f.language.value = cfg.language || 'pt-BR';
  f.theme.value = cfg.theme || 'light';
  $('#cfg-version').value = await call('AppVersion');
  $('#cfg-update-msg').textContent = '';
  f.curseforgeKey.value = cfg.curseforgeKey || '';
  $('#cfg-dialog').showModal();
}

$('#cfg-form').addEventListener('submit', (e) => {
  if (e.submitter?.value !== 'save') return;
  const f = e.target;
  run(async () => {
    const cfg = await call('SetConfig', { language: f.language.value, curseforgeKey: f.curseforgeKey.value, theme: f.theme.value });
    applyTheme(cfg.theme);
    if (cfg.language !== LANG) await applyLanguage(cfg.language);
    else if (st.view === 'mod-manager') render(); // a chave do CurseForge pode ter mudado
    toast(tr('Configurações do painel salvas.'));
  });
});

// ---------- início ----------

async function init() {
  for (let i = 0; !window.go?.main?.App && i < 100; i++) await new Promise((r) => setTimeout(r, 50));
  const cfg = await call('GetConfig');
  setLanguage(cfg.language);
  applyTheme(cfg.theme);
  st.packaged = await call('Packaged').catch(() => false);
  st.installRoot = await call('InstallRoot');
  st.clusters = (await call('ListClusters')) || [];
  await refresh();
  navigate('servers');
  setInterval(() => refresh().catch(() => {}), 3000);
  checkAppUpdate(false); // em segundo plano; sem internet, só não mostra o aviso
}

init().catch((e) => toast(e.message, 'err'));
