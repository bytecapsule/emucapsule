/* EmuCapsule Web UI — zero-build vanilla JS (design language shared with doscapsule)
   Channels: games / favorites / history; guide & settings modals; bilingual UI;
   gamepad spatial navigation (desaturated rest → full-color focus) */

// ── i18n ────────────────────────────────────────────────────────────────────

const LANG_KEY = "emucapsule-lang";

function storedLang() {
  try {
    const v = localStorage.getItem(LANG_KEY);
    if (v === "zh" || v === "en") return v;
  } catch { /* private mode */ }
  // English is the default: the first screen a new user sees is English, and
  // the toggle lives in the top bar (same convention as doscapsule).
  return "en";
}

const state = {
  lang: storedLang(),
  lib: null, view: "library", platform: null, query: "",
  running: {}, favorites: new Set(), history: [], favOnly: false,
};

function t(key) {
  const dict = window.EC_LABELS[state.lang] || window.EC_LABELS.zh;
  return dict[key] ?? window.EC_LABELS.zh[key] ?? key;
}

function setLang(l) {
  state.lang = l;
  try { localStorage.setItem(LANG_KEY, l); } catch { /* ignore */ }
  document.documentElement.lang = l === "zh" ? "zh-CN" : "en";
  applyI18n();
  renderAll();
}

function applyI18n() {
  const q = (v) => document.querySelector(`.view-tab[data-view="${v}"]`);
  const tabL = q("library"); if (tabL) tabL.textContent = t("tabLibrary");
  const tabF = q("favorites"); if (tabF) tabF.textContent = t("tabFavorites");
  const tabH = q("history"); if (tabH) tabH.textContent = t("tabHistory");
  $("scanBtn").textContent = t("btnScan");
  $("guideBtn").textContent = t("btnGuide");
  $("settingsBtn").textContent = t("btnSettings");
  $("langBtn").textContent = t("btnLang");
  $("search").placeholder = t("search");
  $("guideTitle").textContent = t("modalGuideTitle");
  $("settingsTitle").textContent = t("modalSettingsTitle");
  document.documentElement.lang = state.lang === "zh" ? "zh-CN" : "en";
}

const $ = (id) => document.getElementById(id);

function esc(s) {
  return (s || "").replace(/[&<>"']/g, (c) => ({
    "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;",
  }[c]));
}

function mediaURL(p) {
  return "/media?path=" + encodeURIComponent(p);
}

function coverURL(g) {
  const a = g.assets || {};
  const list = a.boxfront || a.poster || [];
  return list.length ? mediaURL(list[0]) : null;
}

// favorite key: slug first (stable across rescans), else the title
const favKey = (g) => g.slug || g.title;

function whenLabel(iso) {
  const d = new Date(iso);
  if (isNaN(d)) return "";
  const min = Math.floor((Date.now() - d.getTime()) / 60000);
  if (min < 1) return state.lang === "zh" ? "刚刚" : "just now";
  if (min < 60) return state.lang === "zh" ? min + " 分钟前" : min + " min ago";
  const h = Math.floor(min / 60);
  if (h < 24) return state.lang === "zh" ? h + " 小时前" : h + " h ago";
  const day = Math.floor(h / 24);
  if (state.lang === "zh") {
    if (day === 1) return "昨天 " + hhmm(d);
    if (day < 7) return day + " 天前";
    return d.toLocaleDateString();
  }
  if (day === 1) return "yesterday " + hhmm(d);
  if (day < 7) return day + " days ago";
  return d.toLocaleDateString();
}

function hhmm(d) {
  return String(d.getHours()).padStart(2, "0") + ":" + String(d.getMinutes()).padStart(2, "0");
}

// ── Data refresh ────────────────────────────────────────────────────────────────

async function refresh() {
  const r = await fetch("/api/library");
  state.lib = await r.json();
  state.running = state.lib.running || {};
  state.favorites = new Set(state.lib.favorites || []);
  state.history = state.lib.history || [];
  renderAll();
}

function renderAll() {
  renderStatus();
  renderTabs();
  renderView();
  renderRunning();
  applyI18n();
}

function renderStatus() {
  const games = (state.lib.games || []).length;
  const colls = platformList().filter((c) => c.shortName).length;
  $("libStatus").textContent = t("statusFmt")(games, colls);
}

function platformList() {
  return state.lib.collections || [];
}

// ── Channel switching ────────────────────────────────────────────────────────────────

const VIEWS = ["library", "favorites", "history"];

function setView(v) {
  state.view = v;
  renderTabs();
  renderView();
  renderRunning();
  if (nav.active) { nav.region = v === "history" ? "history" : "grid"; navApply(); }
}

function renderTabs() {
  for (const b of document.querySelectorAll(".view-tab")) {
    b.classList.toggle("active", b.dataset.view === state.view);
  }
  const favTab = $("viewTabs").querySelector('[data-view="favorites"]');
  favTab.querySelector(".tab-count")?.remove();
  if (state.favorites.size) {
    const c = document.createElement("span");
    c.className = "tab-count";
    c.textContent = state.favorites.size;
    favTab.appendChild(c);
  }
  const hTab = $("viewTabs").querySelector('[data-view="history"]');
  hTab.querySelector(".tab-count")?.remove();
  if (state.history.length) {
    const c = document.createElement("span");
    c.className = "tab-count";
    c.textContent = state.history.length;
    hTab.appendChild(c);
  }
}

function renderView() {
  $("platforms").classList.toggle("hidden", state.view !== "library");
  $("grid").classList.toggle("hidden", state.view === "history");
  $("historyView").classList.toggle("hidden", state.view !== "history");
  if (state.view === "library") { renderPlatforms(); renderGrid(); }
  else if (state.view === "favorites") { renderGrid(); }
  else { renderHistory(); }
}

// ── Platform rail (games channel only) ──────────────────────────────────────────────────

function renderPlatforms() {
  const nav = $("platforms");
  nav.innerHTML = "";
  const mk = (label, count, active, onclick) => {
    const b = document.createElement("button");
    b.className = "nav-btn" + (active ? " active" : "");
    const spanEl = document.createElement("span");
    spanEl.textContent = label;
    b.appendChild(spanEl);
    if (count != null) {
      const c = document.createElement("span");
      c.className = "platform-count";
      c.textContent = count;
      b.appendChild(c);
    }
    b.onclick = onclick;
    nav.appendChild(b);
  };
  mk("全部", (state.lib.games || []).length, !state.platform,
    () => { state.platform = null; renderPlatforms(); renderGrid(); });
  for (const c of platformList()) {
    if (!c.shortName) continue; // sub-collections are not platform entries
    const n = (state.lib.games || []).filter(
      (g) => (g.parentNames || []).includes(c.name)).length;
    mk(c.shortName, n, state.platform === c.name, () => {
      state.platform = state.platform === c.name ? null : c.name;
      renderPlatforms(); renderGrid();
    });
  }
}

// ── Grid (shared by games / favorites channels) ───────────────────────────────────────────

function games() {
  let gs = (state.lib && state.lib.games) || [];
  if (state.view === "favorites") {
    gs = gs.filter((g) => state.favorites.has(favKey(g)));
  }
  if (state.platform) {
    gs = gs.filter((g) => (g.parentNames || []).includes(state.platform));
  }
  if (state.query) {
    const q = state.query.toLowerCase();
    gs = gs.filter((g) =>
      (g.title + " " + (g.tags || []).join(" ") + " " +
       (g.developers || []).join(" ")).toLowerCase().includes(q));
  }
  return gs;
}

function renderGrid() {
  const grid = $("grid");
  grid.innerHTML = "";
  const gs = games();
  for (const g of gs) {
    const card = document.createElement("div");
    card.className = "game-card" + (state.running[g.id] ? " running" : "");
    card.dataset.slug = favKey(g);

    const url = coverURL(g);
    const thumb = document.createElement("div");
    if (url) {
      thumb.className = "game-card-thumb";
      const bg = document.createElement("img");
      bg.className = "thumb-bg";
      bg.src = url; bg.alt = "";
      const fg = document.createElement("img");
      fg.className = "thumb-fg";
      fg.loading = "lazy";
      fg.src = url; fg.alt = "";
      thumb.append(bg, fg);
    } else {
      thumb.className = "game-card-thumb card-ph";
      thumb.textContent = g.title;
    }
    card.appendChild(thumb);

    const body = document.createElement("div");
    body.className = "game-card-body";
    const titleEl = document.createElement("div");
    titleEl.className = "game-card-title";
    titleEl.textContent = g.title;
    const m = document.createElement("div");
    m.className = "game-card-meta";
    const bits = [];
    if (g.release) bits.push(String(g.release.year));
    if ((g.genres || []).length) bits.push(g.genres[0]);
    if (g.playerCount) bits.push(state.lang === "zh" ? g.playerCount + "人" : t("playersFmt")(g.playerCount));
    for (const bit of bits) {
      const s = document.createElement("span");
      s.textContent = bit;
      m.appendChild(s);
    }
    body.append(titleEl, m);
    card.appendChild(body);

    const isFav = state.favorites.has(favKey(g));
    const star = document.createElement("button");
    star.className = "fav-btn" + (isFav ? " faved" : "");
    star.textContent = isFav ? "★" : "☆";
    star.title = t("fav");
    star.onclick = (e) => { e.stopPropagation(); toggleFav(favKey(g)); };
    card.appendChild(star);

    if (state.running[g.id]) {
      const b = document.createElement("span");
      b.className = "game-card-badge";
      b.textContent = t("running");
      card.appendChild(b);
    }
    card.onclick = () => openDetail(g);
    grid.appendChild(card);
  }
  if (!gs.length) {
    const key = state.view === "favorites" ? "emptyFavorites"
      : (state.lib.games || []).length ? "emptyLibrary" : "emptyAll";
    grid.innerHTML = `<p class="empty">${esc(t(key))}</p>`;
  }
  if (nav.active && state.view !== "history") navApply();
}

// ── History channel ────────────────────────────────────────────────────────────────

function dayLabel(iso) {
  const d = new Date(iso);
  const now = new Date();
  const midnight = new Date(now.getFullYear(), now.getMonth(), now.getDate());
  const diff = Math.floor((midnight - new Date(d.getFullYear(), d.getMonth(), d.getDate())) / 86400000);
  const zh = state.lang === "zh";
  if (diff === 0) return zh ? "今天" : "Today";
  if (diff === 1) return zh ? "昨天" : "Yesterday";
  return zh
    ? `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, "0")}-${String(d.getDate()).padStart(2, "0")}`
    : d.toLocaleDateString();
}

function clockOf(iso) {
  const d = new Date(iso);
  return String(d.getHours()).padStart(2, "0") + ":" + String(d.getMinutes()).padStart(2, "0");
}

function durLabel(sec) {
  const zh = state.lang === "zh";
  if (!sec || sec < 60) return zh ? "不足 1 分钟" : "<1 min";
  const m = Math.round(sec / 60);
  return zh ? m + " 分钟" : m + " min";
}

function renderHistory() {
  const wrap = $("historyView");
  if (!state.history.length) {
    wrap.innerHTML = `<p class="empty">${esc(t("emptyHistory"))}</p>`;
    return;
  }

  // play count per game
  const playCount = {};
  for (const h of state.history) playCount[h.slug] = (playCount[h.slug] || 0) + 1;

  // group by day (new → old)
  const groups = [];
  for (const h of [...state.history].reverse()) {
    const key = dayLabel(h.at);
    if (!groups.length || groups[groups.length - 1].key !== key) {
      groups.push({ key, items: [] });
    }
    groups[groups.length - 1].items.push(h);
  }

  wrap.innerHTML = `<h2 class="section-title">${state.lang === "zh"
    ? `游玩记录 · 共 ${state.history.length} 次`
    : `Play history · ${state.history.length} sessions`}</h2>`;

  const findGame = (slug) => (state.lib.games || []).find((x) => favKey(x) === slug);
  for (const grp of groups) {
    const head = document.createElement("div");
    head.className = "history-day";
    head.textContent = grp.key;
    wrap.appendChild(head);

    const list = document.createElement("div");
    list.className = "history-list";
    for (const h of grp.items) {
      const g = findGame(h.slug);
      const plays = playCount[h.slug] || 0;
      const zh = state.lang === "zh";
      const subBits = [];
      if (plays > 1) subBits.push(zh ? `已玩 ${plays} 次` : `played ${plays}×`);
      if (h.duration) subBits.push(zh ? "时长 " + durLabel(h.duration) : "played for " + durLabel(h.duration));
      const row = document.createElement("div");
      row.className = "history-row";
      row.innerHTML = `
        ${g && coverURL(g) ? `<img src="${coverURL(g)}" alt="">` : `<img class="ph" alt="">`}
        <div class="h-main">
          <div class="h-title">${esc(g ? g.title : h.slug)}</div>
          <div class="h-sub">${esc(subBits.join(" · "))}</div>
        </div>
        <span class="h-when">${esc(clockOf(h.at))}</span>`;
      row.onclick = () => { if (g) openDetail(g); };
      list.appendChild(row);
    }
    wrap.appendChild(list);
  }
}

// ── Detail sidebar ────────────────────────────────────────────────────────────────

function openDetail(g) {
  const d = $("detail");
  d.classList.remove("hidden");
  const a = g.assets || {};
  const shots = a.screenshot || [];
  const vids = a.video || [];
  const cover = coverURL(g);
  const meta = [
    (g.developers || []).join(" / "),
    g.release ? (g.release.month
      ? `${g.release.year}-${String(g.release.month).padStart(2, "0")}`
      : String(g.release.year)) : "",
    g.rating ? Math.round(g.rating * 100) + "%" : "",
    g.playerCount ? t("playersFmt")(g.playerCount) : "",
  ].filter(Boolean).join(" · ");
  const extras = Object.entries(g.extra || {}).map(([k, v]) =>
    `<div class="xrow"><span class="xkey">${esc(k)}</span>${esc((v || []).join(" · "))}</div>`).join("");
  const isFav = state.favorites.has(favKey(g));

  d.innerHTML = `
    <button class="close" onclick="document.getElementById('detail').classList.add('hidden')">✕</button>
    ${cover ? `<img class="detail-cover" src="${cover}" alt="">` : ""}
    <h2>${esc(g.title)}</h2>
    <p class="meta">${esc(meta)}</p>
    <p class="desc">${esc(g.summary || g.description || "")}</p>
    <div>${(g.tags || []).map((tag) => `<span class="tag">${esc(tag)}</span>`).join("")}</div>
    ${shots.length ? `<div class="shots">${shots.map((s) => `<img src="${mediaURL(s)}" alt="">`).join("")}</div>` : ""}
    ${vids.length ? `<video controls src="${mediaURL(vids[0])}"></video>` : ""}
    ${extras}
    <div class="actions">
      <button class="nav-btn nav-btn-primary" onclick="launch('${g.id}')">${state.running[g.id] ? esc(t("relaunch")) : esc(t("launch"))}</button>
      ${state.running[g.id] ? `<button class="nav-btn" onclick="stop('${g.id}')">${esc(t("stopBtn"))}</button>` : ""}
      <button class="nav-btn" onclick="toggleFav('${esc(favKey(g))}')">${isFav ? esc(t("faved")) : esc(t("fav"))}</button>
    </div>`;
}

async function launch(id) {
  await fetch("/api/launch", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ id }),
  });
}

async function stop(id) {
  await fetch("/api/stop", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ id }),
  });
}

async function toggleFav(slug) {
  const r = await fetch("/api/favorite", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ slug }),
  });
  const resp = await r.json();
  if (resp.favorite) state.favorites.add(slug);
  else state.favorites.delete(slug);
  renderTabs();
  if (state.view === "favorites") renderView();
  else renderGrid();
  const d = $("detail");
  if (!d.classList.contains("hidden")) {
    const g = (state.lib.games || []).find((x) => favKey(x) === slug);
    if (g) openDetail(g);
  }
}

// ── Running bar ──────────────────────────────────────────────────────────────

function renderRunning() {
  const bar = $("running-bar");
  const ids = Object.keys(state.running || {});
  if (!ids.length) { bar.innerHTML = ""; bar.classList.remove("has"); return; }
  bar.classList.add("has");
  bar.innerHTML = ids.map((id) => {
    const g = (state.lib.games || []).find((x) => x.id === id);
    return `<span class="run-item"><span class="dot"></span>${esc(g ? g.title : id)}
      <button onclick="stop('${id}')">${esc(t("stopBtn"))}</button></span>`;
  }).join("");
}

// ── Guide modal ────────────────────────────────────────────────────────────────

let guideTab = "quick";

function renderGuide() {
  const sections = (window.EC_GUIDE || {})[state.lang] || window.EC_GUIDE.zh;
  const tabs = $("guideTabs");
  tabs.innerHTML = "";
  for (const s of sections) {
    const b = document.createElement("button");
    b.className = "nav-btn" + (guideTab === s.id ? " active" : "");
    b.textContent = s.title;
    b.onclick = () => { guideTab = s.id; renderGuide(); };
    tabs.appendChild(b);
  }
  const cur = sections.find((s) => s.id === guideTab) || sections[0];
  $("guideBody").innerHTML = cur ? cur.html : "";
}

function openGuide() { renderGuide(); openModal("guideModal"); }

// ── Settings modal ────────────────────────────────────────────────────────────────

async function openSettings() {
  openModal("settingsModal");
  let m = null;
  try { m = await (await fetch("/api/meta")).json(); } catch { /* ignore */ }

  const escRow = (k, v) => `<div class="set-row"><div class="set-key">${esc(k)}</div><div class="set-val">${v}</div></div>`;
  const listHTML = (arr) => arr && arr.length
    ? arr.map((x) => `<code>${esc(x)}</code>`).join("<br>") : esc(t("none"));

  const langBtns = `
    <button class="nav-btn ${state.lang === "zh" ? "active" : ""}" onclick="setLang('zh')">中文</button>
    <button class="nav-btn ${state.lang === "en" ? "active" : ""}" onclick="setLang('en')">English</button>
    <div class="set-note">${esc(t("settingsLangNote"))}</div>`;

  let runtimeHTML;
  if (!m) runtimeHTML = esc(t("none"));
  else {
    const ra = m.retroarch || {};
    runtimeHTML =
      `${esc(t("settingsRABin"))}: ${ra.bin ? `<code>${esc(ra.bin)}</code>` : `<b>${esc(t("none"))}</b>`}<br>` +
      `${esc(t("settingsCores"))}: ${ra.coresDir ? `<code>${esc(ra.coresDir)}</code>（${esc(t("coreCountFmt")(ra.cores))}）` : `<b>${esc(t("none"))}</b>`}<br>` +
      `${esc(t("settingsBindings"))}: ${m.bindings}<br>` +
      (ra.bin ? "" : `<div class="set-note">${esc(t("settingsHintSetup"))}</div>`);
  }

  const dataHTML = m ? ["library.json", "runtimes.json", "userdata.json"]
    .map((f) => `<code>${esc(EMUCAPSULE_HOME_DISPLAY + "/" + f)}</code>`).join("<br>") : "";

  $("settingsBody").innerHTML =
    escRow(t("settingsLang"), langBtns) +
    escRow(t("settingsDirs"), m ? listHTML(m.rootDirs) : esc(t("none"))) +
    escRow(t("settingsRuntime"), runtimeHTML) +
    escRow(t("settingsData"), dataHTML) +
    `<div class="set-note">EmuCapsule ${m ? "v" + esc(m.version) : ""} · zero-build vanilla UI</div>`;
}

// display root for index/data files (simplified hint; real paths via EMUCAPSULE_HOME)
const EMUCAPSULE_HOME_DISPLAY = "$EMUCAPSULE_HOME (~/.emucapsule)";

// ── Modals / clipboard / toast ─────────────────────────────────────────────────────

function openModal(id) { $(id).classList.remove("hidden"); }

async function copyText(text, btn) {
  let ok = false;
  try { await navigator.clipboard.writeText(text); ok = true; } catch { /* fallback */ }
  if (!ok) {
    const ta = document.createElement("textarea");
    ta.value = text; ta.style.position = "fixed"; ta.style.opacity = "0";
    document.body.appendChild(ta); ta.select();
    try { ok = document.execCommand("copy"); } catch { ok = false; }
    ta.remove();
  }
  if (btn) {
    const old = btn.textContent;
    btn.textContent = t("copied");
    setTimeout(() => { btn.textContent = old; }, 1600);
  }
}

let toastTimer = null;
function toast(msg) {
  let el = $("toast");
  if (!el) { el = document.createElement("div"); el.id = "toast"; document.body.appendChild(el); }
  el.textContent = msg;
  el.classList.add("show");
  clearTimeout(toastTimer);
  toastTimer = setTimeout(() => el.classList.remove("show"), 3800);
}

// ── Gamepad spatial navigation (D-pad + A/B + LB/RB channels, focus color-up) ──────────────────

const nav = {
  active: false,
  region: "grid",         // rail | grid | detail | history
  idx: { rail: 0, grid: 0, detail: 0, history: 0 },
  held: null,
  prev: {},
};

const BTN = { A: 0, B: 1, LB: 4, RB: 5, UP: 12, DOWN: 13, LEFT: 14, RIGHT: 15 };
const REPEAT_DELAY = 380, REPEAT_EVERY = 150;

function navItems(region) {
  region = region || nav.region;
  if (region === "rail") return Array.from($("platforms").querySelectorAll("button"));
  if (region === "detail") return Array.from($("detail").querySelectorAll("button"));
  if (region === "history") return Array.from($("historyView").querySelectorAll(".history-row"));
  return Array.from($("grid").querySelectorAll(".game-card"));
}

function navApply() {
  document.querySelectorAll(".nav-focus").forEach((el) => el.classList.remove("nav-focus"));
  const items = navItems();
  if (!items.length) return;
  nav.idx[nav.region] = Math.min(nav.idx[nav.region], items.length - 1);
  const el = items[nav.idx[nav.region]];
  el.classList.add("nav-focus");
  el.scrollIntoView({ block: "nearest", inline: "nearest" });
}

function navCols() {
  const cards = navItems("grid");
  if (!cards.length) return 1;
  const top = cards[0].getBoundingClientRect().top;
  let cols = 0;
  for (const c of cards) {
    if (c.getBoundingClientRect().top === top) cols++;
    else break;
  }
  return Math.max(cols, 1);
}

function navMove(dir) {
  if (nav.region === "rail") {
    const items = navItems();
    if (dir === "left") nav.idx.rail = Math.max(0, nav.idx.rail - 1);
    if (dir === "right") nav.idx.rail = Math.min(items.length - 1, nav.idx.rail + 1);
    if (dir === "down") {
      nav.region = "grid";
      nav.idx.grid = Math.min(nav.idx.rail, Math.max(navItems().length - 1, 0));
    }
  } else if (nav.region === "grid") {
    const cols = navCols();
    const items = navItems();
    if (dir === "left") nav.idx.grid = Math.max(0, nav.idx.grid - 1);
    if (dir === "right") nav.idx.grid = Math.min(items.length - 1, nav.idx.grid + 1);
    if (dir === "down") nav.idx.grid = Math.min(items.length - 1, nav.idx.grid + cols);
    if (dir === "up") {
      if (state.view === "library" && nav.idx.grid < cols) {
        nav.region = "rail";
        const railItems = navItems("rail");
        nav.idx.rail = Math.min(nav.idx.grid, Math.max(railItems.length - 1, 0));
      } else {
        nav.idx.grid -= cols;
      }
    }
  } else if (nav.region === "detail") {
    const items = navItems();
    if (dir === "left" || dir === "up") nav.idx.detail = Math.max(0, nav.idx.detail - 1);
    if (dir === "right" || dir === "down") nav.idx.detail = Math.min(items.length - 1, nav.idx.detail + 1);
  } else if (nav.region === "history") {
    if (dir === "up") nav.idx.history = Math.max(0, nav.idx.history - 1);
    if (dir === "down") nav.idx.history = Math.min(navItems().length - 1, nav.idx.history + 1);
  }
  navApply();
}

function navActivate() {
  const el = navItems()[nav.idx[nav.region]];
  if (!el) return;
  el.click();
  if (el.classList.contains("game-card")) {
    nav.region = "detail"; nav.idx.detail = 0;
  }
  navApply();
}

function navBack() {
  if (!$("detail").classList.contains("hidden")) {
    $("detail").classList.add("hidden");
    nav.region = state.view === "history" ? "history" : "grid";
    navApply();
  }
}

function cycleView(delta) {
  if (!$("detail").classList.contains("hidden")) return;
  const i = VIEWS.indexOf(state.view);
  setView(VIEWS[(i + delta + VIEWS.length) % VIEWS.length]);
}

function gamepadLoop() {
  const list = navigator.getGamepads ? navigator.getGamepads() : [];
  const gp = Array.from(list).find((g) => g && g.connected);
  const running = Object.keys(state.running || {}).length > 0;

  if (gp && !running) { // focus isolation: freeze UI navigation while a game runs
    nav.active = true;
    const pressed = (i) => gp.buttons[i] && gp.buttons[i].pressed;
    const ax = (i) => gp.axes[i] || 0;

    let dir = null;
    if (pressed(BTN.UP) || (ax(1) < -0.55)) dir = "up";
    else if (pressed(BTN.DOWN) || (ax(1) > 0.55)) dir = "down";
    else if (pressed(BTN.LEFT) || (ax(0) < -0.55)) dir = "left";
    else if (pressed(BTN.RIGHT) || (ax(0) > 0.55)) dir = "right";

    const now = performance.now();
    if (dir) {
      if (!nav.held || nav.held.dir !== dir) {
        navMove(dir);
        nav.held = { dir, next: now + REPEAT_DELAY };
      } else if (now >= nav.held.next) {
        navMove(dir);
        nav.held.next = now + REPEAT_EVERY;
      }
    } else {
      nav.held = null;
    }

    const edge = (i) => pressed(i) && !nav.prev[i];
    if (edge(BTN.A)) navActivate();
    if (edge(BTN.B)) navBack();
    if (edge(BTN.LB)) cycleView(-1);
    if (edge(BTN.RB)) cycleView(1);

    nav.prev = {};
    for (let i = 0; i < gp.buttons.length; i++) {
      if (pressed(i)) nav.prev[i] = true;
    }
  } else {
    nav.prev = {};
    nav.held = null;
  }
  requestAnimationFrame(gamepadLoop);
}

window.addEventListener("gamepadconnected", (e) => {
  const name = (e.gamepad && e.gamepad.id || "").slice(0, 42);
  toast(t("toastPad")(name));
});

// ── Event wiring and bootstrap ──────────────────────────────────────────────────────────

$("viewTabs").addEventListener("click", (e) => {
  const b = e.target.closest(".view-tab");
  if (b) setView(b.dataset.view);
});

$("search").addEventListener("input", (e) => {
  state.query = e.target.value.trim();
  renderView();
});

$("scanBtn").addEventListener("click", async () => {
  $("scanBtn").disabled = true;
  try { await fetch("/api/scan", { method: "POST" }); } finally {
    $("scanBtn").disabled = false;
  }
});

$("guideBtn").addEventListener("click", openGuide);
$("settingsBtn").addEventListener("click", openSettings);
$("langBtn").addEventListener("click", () => setLang(state.lang === "zh" ? "en" : "zh"));

document.addEventListener("click", (e) => {
  // clicking the backdrop closes the modal
  if (e.target.classList && e.target.classList.contains("modal")) {
    e.target.classList.add("hidden");
    return;
  }
  const closer = e.target.closest("[data-close]");
  if (closer) $(closer.dataset.close).classList.add("hidden");
  const copier = e.target.closest("[data-copy]");
  if (copier) {
    const pre = $(copier.dataset.copy);
    if (pre) copyText(pre.textContent, copier);
  }
});

document.addEventListener("keydown", (e) => {
  if (e.key === "Escape") {
    ["guideModal", "settingsModal", "detail"].forEach((id) => $(id).classList.add("hidden"));
  }
});

applyI18n();
refresh();
