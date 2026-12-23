// UI smoke test: executes web/app.js + web/guide.js in node under a minimal
// DOM stub. Any runtime error in the render path exits non-zero.
// Usage: node scripts/dom-smoke.js
const path = require("path");
const BASE = path.join(__dirname, "..", "internal", "server", "web") + path.sep;
function stubEl() {
  return {
    classList: { add(){}, remove(){}, toggle(){}, contains(){ return false; } },
    textContent: "", innerHTML: "", placeholder: "", style: {}, value: "",
    dataset: {}, src: "", alt: "", title: "",
    appendChild(){}, append(){}, remove(){}, click(){}, select(){},
    addEventListener(){}, removeEventListener(){},
    querySelector(){ return stubEl(); }, querySelectorAll(){ return []; },
    getBoundingClientRect(){ return { top: 0 }; },
    scrollIntoView(){}, closest(){ return stubEl(); },
  };
}
global.document = {
  getElementById: () => stubEl(),
  querySelector: () => stubEl(),
  querySelectorAll: () => [],
  createElement: () => stubEl(),
  addEventListener(){},
  documentElement: { lang: "" },
  body: stubEl(),
};
global.window = { addEventListener(){} };
global.navigator = { language: "zh-CN" };
global.localStorage = { getItem(){ return null; }, setItem(){} };
global.performance = { now(){ return 0; } };
global.requestAnimationFrame = function(){};
global.EventSource = function(){ this.onmessage = null; };
global.fetch = async () => ({ json: async () => ({
  collections: [{ name: "NES", shortName: "nes" }],
  games: [{ id: "g001", title: "Smoke Game", slug: "smoke", files: [{path:"/x", name:"x"}],
    release: { year: 2020, month: 1, day: 1 }, genres: ["Action"], developers: ["Developer"],
    playerCount: 1, assets: {}, parentNames: ["NES"], extra: { controls: ["A=jump"] } }],
  running: {}, favorites: ["smoke"], history: [{ slug: "smoke", at: new Date().toISOString() }],
}) });
process.on("uncaughtException", (e) => {
  console.error("✗ render path error:", (e && e.stack || e).split("\n").slice(0, 4).join("\n"));
  process.exit(1);
});
setTimeout(() => { console.log("✓ UI smoke passed: render path clean"); process.exit(0); }, 600);
require(BASE + "guide.js");
require(BASE + "app.js");
