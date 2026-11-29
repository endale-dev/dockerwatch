const state = { snapshot: null, selected: "", metric: "cpu", range: 60, filter: "all", search: "", history: [], historyError: false, loading: false, request: 0 };
const $ = id => document.getElementById(id);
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
  $("running-caption").textContent = snapshot ? `${snapshot.totals.containers - snapshot.totals.running} stopped` : "Waiting for Docker";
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
  $("detail-image").textContent = item?.image || "Choose a container below";
  $("detail-id").textContent = item?.id ? item.id.slice(0, 12) : "—";
  const status = $("detail-status");
  status.textContent = item?.state || "—";
  status.className = `detail-status ${item?.state?.toLowerCase() === "running" ? "running" : item ? "stopped" : ""}`;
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
    if (state.filter === "stopped" && running) return false;
    return `${item.name} ${item.image} ${item.id}`.toLowerCase().includes(state.search);
  });
  if (!filtered.length) {
    const row = node("tr");
    const cell = node("td", "table-empty", containers.length ? "No containers match this view." : "No containers found. Start one in Docker to see it here.");
    cell.colSpan = 5;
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
    row.addEventListener("keydown", event => { if (event.key === "Enter" || event.key === " ") { event.preventDefault(); choose(item.id); } });

    const identity = node("td");
    const cell = node("div", "container-cell");
    cell.append(node("span", "container-avatar", "▦"));
    const labels = node("div");
    labels.append(node("div", "container-name", item.name), node("div", "container-image", item.image));
    cell.append(labels);
    identity.append(cell);
    row.append(identity);

    const statusCell = node("td");
    statusCell.append(node("span", `state-pill ${item.state.toLowerCase() === "running" ? "" : "stopped"}`, item.state));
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
  $("chart-empty").textContent = state.historyError ? "Metric history is unavailable." : state.selected ? "Collecting samples. The graph will appear shortly." : "Select a running container to see its history.";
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
$("refresh").addEventListener("click", poll);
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
