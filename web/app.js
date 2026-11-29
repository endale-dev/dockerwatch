const state = { snapshot: null, selected: "", metric: "cpu", range: 60, filter: "all", search: "", history: [], historyError: false, loading: false, request: 0 };
const $ = id => document.getElementById(id);
Object.assign(state, { view: "overview", images: [], imageSearch: "", imageError: "", busy: new Set() });
const bytes = value => {
  if (!Number.isFinite(value)) return "—";
  if (value < 1024) return `${value} B`;
  const units = ["KiB", "MiB", "GiB", "TiB"];
  let number = value;
  let index = -1;
  do { number /= 1024; index++; } while (number >= 1024 && index < units.length - 1);
  return `${number >= 10 ? number.toFixed(1) : number.toFixed(2)} ${units[index]}`;
};
const percent = value => `${(Number(value) || 0).toFixed(1)}%`;
const node = (tag, className, value) => {
  const element = document.createElement(tag);
  if (className) element.className = className;
  if (value !== undefined) element.textContent = value;
  return element;
};
const selectedContainer = () => state.snapshot?.containers?.find(item => item.id === state.selected);

function setConnection(kind, label) {
  const element = $("connection");
  element.className = `connection ${kind}`;
  element.innerHTML = "<i></i>";
  element.append(document.createTextNode(label));
}

function setNotice(message) {
  const notice = $("notice");
  notice.textContent = message;
  notice.hidden = !message;
}

function renderSummary() {
  const snapshot = state.snapshot?.connected ? state.snapshot : null;
  $("running-count").textContent = snapshot ? snapshot.totals.running : "—";
  $("cpu-total").textContent = snapshot ? percent(snapshot.totals.cpu_percent) : "—";
  $("memory-total").textContent = snapshot ? bytes(snapshot.totals.memory_bytes) : "—";
  $("container-count").textContent = snapshot ? snapshot.totals.containers : "—";
  const paused = snapshot?.containers?.filter(item => item.state === "paused").length || 0;
  $("running-caption").textContent = snapshot ? `${paused ? `${paused} paused · ` : ""}${snapshot.totals.containers - snapshot.totals.running - paused} stopped` : "—";
  $("list-count").textContent = snapshot?.totals?.containers ?? 0;
  $("last-updated").textContent = snapshot?.updated_at ? `Updated ${new Date(snapshot.updated_at).toLocaleTimeString()}` : "Waiting for first update";
}

function renderSelect() {
  const select = $("container-select");
  const containers = state.snapshot?.containers || [];
  if (!containers.some(item => item.id === state.selected)) {
    state.selected = containers.find(item => item.state.toLowerCase() === "running")?.id || containers[0]?.id || "";
  }
  select.replaceChildren();
  if (!containers.length) {
    select.append(node("option", "", "No containers"));
    select.disabled = true;
    return;
  }
  select.disabled = false;
  for (const item of containers) {
    const option = node("option", "", item.name);
    option.value = item.id;
    select.append(option);
  }
  select.value = state.selected;
}

function renderDetails() {
  const item = selectedContainer();
  const metric = item?.metrics;
  $("detail-name").textContent = item?.name || "No container selected";
  $("detail-image").textContent = item?.image || "—";
  $("detail-id").textContent = item?.id ? item.id.slice(0, 12) : "—";
  const status = $("detail-status");
  status.textContent = item?.state || "—";
  status.className = `detail-status ${item?.state?.toLowerCase() === "running" ? "running" : item?.state === "paused" ? "paused" : item ? "stopped" : ""}`;
  $("detail-cpu").textContent = metric ? percent(metric.cpu_percent) : "—";
  $("detail-memory").textContent = metric ? `${bytes(metric.memory_bytes)}${metric.memory_limit ? ` / ${bytes(metric.memory_limit)}` : ""}` : "—";
  $("detail-network").textContent = metric ? `↓ ${bytes(metric.network_rx)}  ↑ ${bytes(metric.network_tx)}` : "—";
  $("detail-disk").textContent = metric ? `R ${bytes(metric.block_read)}  W ${bytes(metric.block_write)}` : "—";
  $("detail-pids").textContent = metric ? String(metric.pids) : "—";
}

function renderRows() {
  const body = $("container-rows");
  body.replaceChildren();
  const containers = [...(state.snapshot?.containers || [])].sort((a, b) => Number(b.state.toLowerCase() === "running") - Number(a.state.toLowerCase() === "running") || a.name.localeCompare(b.name));
  const filtered = containers.filter(item => {
    const running = item.state.toLowerCase() === "running";
    if (state.filter === "running" && !running) return false;
    if (state.filter === "paused" && item.state !== "paused") return false;
    if (state.filter === "stopped" && (running || item.state === "paused")) return false;
    return `${item.name} ${item.image} ${item.id}`.toLowerCase().includes(state.search);
  });
  if (!filtered.length) {
    const row = node("tr");
    const cell = node("td", "table-empty", containers.length ? "No containers match this view." : "No containers found. Start one in Docker to see it here.");
    cell.colSpan = 6;
    row.append(cell);
    body.append(row);
    return;
  }
  for (const item of filtered) {
    const row = node("tr", item.id === state.selected ? "current" : "");
    row.dataset.id = item.id;
    row.tabIndex = 0;
    row.setAttribute("aria-label", `Select ${item.name}`);
    row.addEventListener("click", () => choose(item.id));
    row.addEventListener("keydown", event => { if (event.target === row && (event.key === "Enter" || event.key === " ")) { event.preventDefault(); choose(item.id); } });

    const identity = node("td");
    const cell = node("div", "container-cell");
    cell.append(node("span", "container-avatar", "▦"));
    const labels = node("div");
    labels.append(node("div", "container-name", item.name), node("div", "container-image", item.image));
    cell.append(labels);
    identity.append(cell);
    row.append(identity);

    const statusCell = node("td");
    statusCell.append(node("span", `state-pill ${item.state === "running" ? "" : item.state === "paused" ? "paused" : "stopped"}`, item.state));
    row.append(statusCell);

    const cpuCell = node("td");
    const cpu = node("div", "cpu-cell");
    cpu.append(node("span", "", item.metrics ? percent(item.metrics.cpu_percent) : "—"));
    const bar = node("span", "cpu-bar");
    const fill = node("i");
    fill.style.width = `${Math.min(100, Math.max(0, item.metrics?.cpu_percent || 0))}%`;
    bar.append(fill);
    cpu.append(bar);
    cpuCell.append(cpu);
    row.append(cpuCell);

    row.append(node("td", "", item.metrics ? bytes(item.metrics.memory_bytes) : "—"));
    row.append(node("td", "", item.metrics ? `${bytes(item.metrics.network_rx)} / ${bytes(item.metrics.network_tx)}` : "—"));
    const actions = node("td");
    const controls = node("div", "row-actions");
    const available = item.state === "running" ? ["pause", "restart", "stop"] : item.state === "paused" ? ["resume"] : ["exited", "created"].includes(item.state) ? ["start"] : [];
    for (const action of available) controls.append(actionButton(action, () => containerAction(item, action), state.busy.has(item.id)));
    actions.append(controls);
    row.append(actions);
    body.append(row);
  }
}

function render() {
  renderSummary();
  renderSelect();
  renderDetails();
  renderRows();
}

function choose(id) {
  if (state.selected === id) return;
  state.selected = id;
  $("container-select").value = id;
  renderDetails();
  renderRows();
  loadHistory();
}

async function loadHistory() {
  const request = ++state.request;
  const key = `${state.selected}:${state.range}`;
  if (state.historyKey !== key) state.history = [];
  state.historyKey = key;
  state.historyError = false;
  drawChart();
  if (!state.selected) return;
  try {
    const response = await fetch(`/api/history?id=${encodeURIComponent(state.selected)}&minutes=${state.range}`, { cache: "no-store", signal: AbortSignal.timeout(10000) });
    if (!response.ok) throw new Error("History unavailable");
    const history = await response.json();
    if (request === state.request) {
      state.history = Array.isArray(history) ? history : [];
      drawChart();
    }
  } catch {
    if (request === state.request) {
      state.historyError = true;
      state.history = [];
      drawChart();
    }
  }
}

function drawChart() {
  const canvas = $("resource-chart");
  const bounds = canvas.getBoundingClientRect();
  if (!bounds.width || !bounds.height) return;
  const scale = window.devicePixelRatio || 1;
  canvas.width = Math.round(bounds.width * scale);
  canvas.height = Math.round(bounds.height * scale);
  const ctx = canvas.getContext("2d");
  ctx.scale(scale, scale);
  const width = bounds.width;
  const height = bounds.height;
  const left = 39;
  const right = width - 8;
  const top = 13;
  const bottom = height - 26;
  const samples = state.history;
  $("chart-empty").hidden = samples.length > 0;
  $("chart-empty").textContent = state.historyError ? "History unavailable" : state.selected ? "No samples in this range" : "No container selected";
  $("chart-legend").textContent = state.metric === "cpu" ? "CPU usage" : "Memory usage (MiB)";
  document.querySelector(".legend-dot").style.background = state.metric === "cpu" ? "#1766b3" : "#7853a2";
  $("chart-window").textContent = `Last ${state.range < 60 ? `${state.range} minutes` : `${state.range / 60} ${state.range === 60 ? "hour" : "hours"}`}`;
  const values = samples.map(item => state.metric === "cpu" ? item.cpu_percent : item.memory_bytes / 1048576);
  const peak = state.metric === "cpu" ? Math.max(100, ...values) : Math.max(1, ...values);
  const ceiling = state.metric === "cpu" ? Math.ceil(peak / 25) * 25 : Math.ceil(peak * 1.2);
  ctx.font = "10px Inter, system-ui, sans-serif";
  ctx.textAlign = "right";
  ctx.fillStyle = "#71859b";
  ctx.strokeStyle = "#e1e6ec";
  ctx.lineWidth = 1;
  for (let i = 0; i < 4; i++) {
    const y = top + (bottom - top) * i / 3;
    ctx.beginPath();
    ctx.moveTo(left, y);
    ctx.lineTo(right, y);
    ctx.stroke();
    const label = ceiling * (1 - i / 3);
    ctx.fillText(state.metric === "cpu" ? `${Math.round(label)}%` : `${Math.round(label)}M`, left - 8, y + 3);
  }
  if (!samples.length) return;
  const firstTime = new Date(samples[0].recorded_at).getTime();
  const duration = new Date(samples[samples.length - 1].recorded_at).getTime() - firstTime;
  const x = index => left + (right - left) * (duration > 0 ? (new Date(samples[index].recorded_at).getTime() - firstTime) / duration : .5);
  const y = value => bottom - Math.min(1, value / ceiling) * (bottom - top);
  const color = state.metric === "cpu" ? "#1766b3" : "#7853a2";
  ctx.beginPath();
  values.forEach((value, index) => index ? ctx.lineTo(x(index), y(value)) : ctx.moveTo(x(index), y(value)));
  ctx.lineTo(x(values.length - 1), bottom);
  ctx.lineTo(x(0), bottom);
  ctx.closePath();
  const gradient = ctx.createLinearGradient(0, top, 0, bottom);
  gradient.addColorStop(0, state.metric === "cpu" ? "#1766b322" : "#7853a222");
  gradient.addColorStop(1, "#ffffff00");
  ctx.fillStyle = gradient;
  ctx.fill();
  ctx.beginPath();
  values.forEach((value, index) => index ? ctx.lineTo(x(index), y(value)) : ctx.moveTo(x(index), y(value)));
  ctx.strokeStyle = color;
  ctx.lineWidth = 2;
  ctx.lineJoin = "round";
  ctx.stroke();
  const last = values.length - 1;
  ctx.beginPath();
  ctx.arc(x(last), y(values[last]), 4, 0, Math.PI * 2);
  ctx.fillStyle = color;
  ctx.fill();
  ctx.textAlign = "left";
  ctx.fillStyle = "#71859b";
  const labels = [0, Math.floor(last / 2), last];
  labels.forEach((index, position) => {
    ctx.textAlign = position === 0 ? "left" : position === 2 ? "right" : "center";
    ctx.fillText(new Date(samples[index].recorded_at).toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" }), x(index), height - 6);
  });
}

async function poll() {
  if (state.loading) return;
  state.loading = true;
  try {
    const response = await fetch("/api/overview", { cache: "no-store", signal: AbortSignal.timeout(10000) });
    if (!response.ok) throw new Error("Dashboard unavailable");
    state.snapshot = await response.json();
    setConnection(state.snapshot.connected ? "online" : "offline", state.snapshot.connected ? "Live" : "Docker offline");
    setNotice(state.snapshot.error || "");
    const previous = state.selected;
    render();
    if (state.selected !== previous || state.selected) loadHistory();
  } catch {
    state.request++;
    state.snapshot = null;
    state.selected = "";
    state.history = [];
    state.historyError = false;
    setConnection("offline", "Disconnected");
    setNotice("Unable to reach Dockerwatch. Check that the server is running.");
    render();
    drawChart();
  } finally {
    state.loading = false;
  }
}

$("container-select").addEventListener("change", event => choose(event.target.value));
$("search").addEventListener("input", event => { state.search = event.target.value.trim().toLowerCase(); renderRows(); });
$("refresh").addEventListener("click", () => { poll(); if (state.view === "images") loadImages(); });
document.querySelectorAll("[data-filter]").forEach(button => button.addEventListener("click", () => {
  state.filter = button.dataset.filter;
  document.querySelectorAll("[data-filter]").forEach(item => item.classList.toggle("selected", item === button));
  renderRows();
}));
document.querySelectorAll("[data-metric]").forEach(button => button.addEventListener("click", () => {
  state.metric = button.dataset.metric;
  document.querySelectorAll("[data-metric]").forEach(item => item.classList.toggle("selected", item === button));
  drawChart();
}));
document.querySelectorAll("[data-range]").forEach(button => button.addEventListener("click", () => {
  state.range = Number(button.dataset.range);
  document.querySelectorAll("[data-range]").forEach(item => item.classList.toggle("selected", item === button));
  loadHistory();
}));
new ResizeObserver(drawChart).observe($("resource-chart"));
function updateClock() { $("clock").textContent = new Date().toLocaleString([], { weekday: "short", hour: "2-digit", minute: "2-digit" }); }
updateClock();
setInterval(updateClock, 30000);
poll();
setInterval(poll, 5000);

const iconPaths = {
  box: 'M12 3 3 8v9l9 5 9-5V8l-9-5ZM3 8l9 5 9-5M12 13v9M7.5 5.5l9 5',
  chart: 'M4 3v17h17M8 15l4-6 4 3 5-7',
  layers: 'm12 3-9 5 9 5 9-5-9-5ZM3 12l9 5 9-5M3 16l9 5 9-5',
  panel: 'M4 3h16v18H4ZM9 3v18m7-13-3 4 3 4',
  refresh: 'M20 8a8 8 0 0 0-14-3L3 8m0-5v5h5m-4 8a8 8 0 0 0 14 3l3-3m0 5v-5h-5',
  play: 'm7 4 13 8-13 8V4Z',
  start: 'm7 4 13 8-13 8V4Z',
  resume: 'm7 4 13 8-13 8V4Z',
  pause: 'M6 4h4v16H6ZM14 4h4v16h-4Z',
  stop: 'M5 5h14v14H5Z',
  restart: 'M20 8a8 8 0 1 0 0 8M20 3v5h-5',
  cpu: 'M6 6h12v12H6ZM9 9h6v6H9ZM9 3v3m6-3v3M9 18v3m6-3v3M3 9h3m-3 6h3m12-6h3m-3 6h3',
  memory: 'M3 6h18v12H3ZM7 9v5m5-5v5m5-5v5M6 18v3m4-3v3m4-3v3m4-3v3',
  network: 'M4 7h16m-4-4 4 4-4 4M20 17H4m4-4-4 4 4 4',
  disk: 'M6 3h12l3 12v6H3v-6L6 3ZM3 15h18M7 18h1m4 0h1',
  process: 'M4 5h16M4 12h16M4 19h16M7 3v4m10 3v4M9 17v4',
  search: 'M10 3a7 7 0 1 0 0 14 7 7 0 0 0 0-14Zm5 12 6 6',
  trash: 'M3 6h18M9 6V3h6v3M5 6l1 15h12l1-15M10 10v7m4-7v7',
  copy: 'M9 8h12v13H9ZM15 8V3H3v13h6'
};

function icon(name) {
  const svg = document.createElementNS('http://www.w3.org/2000/svg', 'svg');
  svg.setAttribute('viewBox', '0 0 24 24');
  svg.setAttribute('class', 'icon');
  svg.setAttribute('aria-hidden', 'true');
  const path = document.createElementNS('http://www.w3.org/2000/svg', 'path');
  path.setAttribute('d', iconPaths[name] || iconPaths.box);
  svg.append(path);
  return svg;
}

function actionButton(action, handler, disabled = false) {
  const label = action[0].toUpperCase() + action.slice(1);
  const button = node('button', `action-button ${['stop', 'trash'].includes(action) ? 'danger' : ''}`);
  button.type = 'button';
  button.title = action === 'trash' ? 'Remove image' : label;
  button.setAttribute('aria-label', button.title);
  button.disabled = disabled;
  button.append(icon(action));
  button.addEventListener('click', event => { event.stopPropagation(); handler(); });
  return button;
}

let toastTimer;
function toast(message, error = false) {
  clearTimeout(toastTimer);
  const element = $('toast');
  element.textContent = message;
  element.className = `toast ${error ? 'error' : ''}`;
  element.hidden = false;
  toastTimer = setTimeout(() => { element.hidden = true; }, error ? 9000 : 4000);
}

function confirmAction(title, message, label) {
  const dialog = $('confirm-dialog');
  if (dialog.open) return Promise.resolve(false);
  $('confirm-title').textContent = title;
  $('confirm-message').textContent = message;
  $('confirm-submit').textContent = label;
  dialog.returnValue = 'cancel';
  dialog.showModal();
  return new Promise(resolve => dialog.addEventListener('close', () => resolve(dialog.returnValue === 'confirm'), { once: true }));
}

async function mutate(path, method) {
  const response = await fetch(path, { method, headers: { 'X-Dockerwatch-Request': '1' }, signal: AbortSignal.timeout(35000) });
  if (!response.ok) throw new Error((await response.text()).trim() || 'Action failed');
}

async function containerAction(item, action) {
  if (state.busy.has(item.id)) return;
  if (['stop', 'restart'].includes(action) && !await confirmAction(`${action === 'stop' ? 'Stop' : 'Restart'} container?`, item.name, action === 'stop' ? 'Stop' : 'Restart')) return;
  state.busy.add(item.id);
  renderRows();
  try {
    await mutate(`/api/containers/${encodeURIComponent(item.id)}/${action}`, 'POST');
    const states = { start: 'running', stop: 'exited', restart: 'running', pause: 'paused', resume: 'running' };
    item.state = states[action];
    if (item.state !== 'running') item.metrics = null;
    renderRows();
    renderDetails();
    toast(`${item.name}: ${action} completed`);
    await new Promise(resolve => setTimeout(resolve, 1500));
    await poll();
  } catch (error) {
    toast(error.message, true);
  } finally {
    state.busy.delete(item.id);
    renderRows();
  }
}

async function loadImages() {
  const request = (state.imageRequest || 0) + 1;
  state.imageRequest = request;
  try {
    const response = await fetch('/api/images', { cache: 'no-store', signal: AbortSignal.timeout(15000) });
    if (!response.ok) throw new Error('Images unavailable');
    const images = await response.json();
    if (request !== state.imageRequest) return;
    state.images = images;
    state.imageError = '';
  } catch (error) {
    if (request !== state.imageRequest) return;
    state.images = [];
    state.imageError = error.message;
  }
  renderImages();
}

function renderImages() {
  const body = $('image-rows');
  body.replaceChildren();
  $('image-count').textContent = state.images.length;
  const images = state.images.filter(item => `${item.id} ${(item.tags || []).join(' ')}`.toLowerCase().includes(state.imageSearch));
  if (!images.length) {
    const row = node('tr');
    const cell = node('td', 'table-empty', state.imageError || (state.imageSearch ? 'No matching images' : 'No images'));
    cell.colSpan = 5;
    row.append(cell);
    body.append(row);
    return;
  }
  for (const item of images) {
    const row = node('tr');
    const tags = node('td');
    const tagList = node('div', 'image-tags');
    for (const tag of item.tags?.length ? item.tags : ['Untagged']) tagList.append(node('span', 'image-tag', tag));
    tags.append(tagList);
    row.append(tags, node('td', '', item.id.replace(/^sha256:/, '').slice(0, 12)), node('td', '', bytes(item.size)), node('td', '', new Date(item.created * 1000).toLocaleDateString()));
    const actions = node('td');
    const controls = node('div', 'row-actions');
    controls.append(actionButton('copy', async () => { try { await navigator.clipboard.writeText(item.id); toast('Image ID copied'); } catch { toast('Clipboard unavailable', true); } }));
    controls.append(actionButton('trash', () => removeImage(item), state.busy.has(item.id)));
    actions.append(controls);
    row.append(actions);
    body.append(row);
  }
}

async function removeImage(item) {
  if (state.busy.has(item.id)) return;
  if (!await confirmAction('Remove image?', item.tags?.join(', ') || item.id, 'Remove')) return;
  state.busy.add(item.id);
  renderImages();
  try {
    await mutate(`/api/images/${encodeURIComponent(item.id)}`, 'DELETE');
    toast('Image removed');
    await loadImages();
  } catch (error) { toast(error.message, true); }
  finally { state.busy.delete(item.id); renderImages(); }
}

function setView(view) {
  state.view = ['overview', 'containers', 'images'].includes(view) ? view : 'overview';
  $('overview-view').hidden = state.view !== 'overview';
  $('containers-view').hidden = state.view === 'images';
  $('images-view').hidden = state.view !== 'images';
  $('page-title').textContent = state.view[0].toUpperCase() + state.view.slice(1);
  document.querySelectorAll('[data-view]').forEach(button => {
    button.classList.toggle('active', button.dataset.view === state.view);
    if (button.dataset.view === state.view) button.setAttribute('aria-current', 'page');
    else button.removeAttribute('aria-current');
  });
  if (state.view === 'images') loadImages();
  if (state.view === 'overview') drawChart();
}

function setCollapsed(collapsed) {
  $('sidebar').classList.toggle('collapsed', collapsed);
  $('sidebar-toggle').setAttribute('aria-expanded', String(!collapsed));
  $('sidebar-toggle').setAttribute('aria-label', collapsed ? 'Expand sidebar' : 'Collapse sidebar');
  $('sidebar-toggle').title = collapsed ? 'Expand sidebar' : 'Collapse sidebar';
  try { localStorage.setItem('sidebarCollapsed', String(collapsed)); } catch {}
}

document.querySelectorAll('[data-icon]').forEach(element => element.replaceChildren(icon(element.dataset.icon)));
document.querySelectorAll('[data-view]').forEach(button => button.addEventListener('click', () => { location.hash = button.dataset.view; }));
window.addEventListener('hashchange', () => setView(location.hash.slice(1)));
$('sidebar-toggle').addEventListener('click', () => setCollapsed(!$('sidebar').classList.contains('collapsed')));
$('image-search').addEventListener('input', event => { state.imageSearch = event.target.value.trim().toLowerCase(); renderImages(); });
try { setCollapsed(localStorage.getItem('sidebarCollapsed') === 'true'); } catch {}
setView(location.hash.slice(1));
setInterval(() => { if (state.view === 'images') loadImages(); }, 5000);
