// The side panel (aside) is a separate small server; the board only frames it, and hands it the fixes.
let asideUrl = "", asidePage = "", asideWaiting = 0; // asidePage: the screen Aside is about, from the Screens step
// The Aside panel shows only what is about the page you are on (?screen=); it follows the Screens step.
function syncAside() {
  if (!asideUrl) return;
  // one screen only while you are looking at one: elsewhere (Understand, Design system, App-wide) show all pages,
  // and also while notes are queued or wait for review, so none hide
  const onScreen = asidePage && asidePage !== "app-wide" && !$("sub-screens").hidden && !$("sub-screens").closest(".stepbox").hidden;
  const u = asideUrl + (asideWaiting || !onScreen ? "" : "?screen=" + encodeURIComponent(asidePage)), f = $("aside-frame");
  if (f.dataset.u !== u) { f.dataset.u = u; f.dataset.loaded = ""; f.src = u; }
}
let asideShots = "";
const shotPath = f => asideShots + "/" + f;
// toAside opens the panel with text and screenshots: to "chat" fills the question, for you to Ask; to "queue" adds the note.
function toAside(to, text, images) {
  if (!asideUrl) return false;
  showDock(true);
  const f = $("aside-frame"), msg = {type: "aside", to, text, images: images || []}, go = () => f.contentWindow.postMessage(msg, new URL(asideUrl).origin);
  f.dataset.loaded ? go() : f.addEventListener("load", go, {once: true});
  return true;
}
function showDock(on) {
  if (on) syncAside();
  $("dock").hidden = !on; $("toggle").setAttribute("aria-expanded", String(on));
  $("toggle").hidden = on || !asideUrl; document.body.classList.toggle("docked", on);
  localStorage.frDock = on ? "1" : "";
}
$("dock-close").onclick = () => { showDock(false); $("toggle").focus(); };
$("toggle").onclick = () => showDock(true);
// The side tab's width: drag its left edge, or use the arrow keys on it. Kept for next time.
function dockWidth(w) {
  w = Math.round(Math.max(320, Math.min(w, window.innerWidth - 360)));
  document.body.style.setProperty("--dockw", w + "px"); localStorage.frDockW = w;
}
if (localStorage.frDockW) dockWidth(+localStorage.frDockW);
const grip = $("dock-grip"), stopResize = () => document.body.classList.remove("resizing");
grip.onpointerdown = e => { e.preventDefault(); grip.setPointerCapture(e.pointerId); document.body.classList.add("resizing"); };
grip.onpointermove = e => { if (grip.hasPointerCapture(e.pointerId)) dockWidth(window.innerWidth - e.clientX); };
grip.onlostpointercapture = stopResize;
grip.onkeydown = e => { const step = {ArrowLeft: 24, ArrowRight: -24}[e.key]; if (step) { e.preventDefault(); dockWidth($("dock").offsetWidth + step); } };
fetch("/api/aside").then(r => r.json()).then(d => { asideUrl = d.url || ""; asideShots = d.shots || ""; $("toggle").hidden = !asideUrl; if (asideUrl && localStorage.frDock) showDock(true); drawPending(d); drawReading(); });
// Changes waiting for you in Aside: a count on its button and a line under the bell.
function drawPending(d) {
  const n = d.review + d.queued, text = [d.review && `${d.review} waiting for your review`, d.queued && `${d.queued} queued, not sent yet`].filter(Boolean).join(", ");
  asideWaiting = n; if (!$("dock").hidden) syncAside();
  $("asideN").textContent = n; $("asideN").hidden = !n; $("toggle").title = text;
  const to = d.review ? "review" : "queue"; // a decision comes before sending more
  const open = () => { $("queuedbar").hidden = true; toAside(to, ""); $("dock-close").focus(); };
  notice("pending", null, n ? `<b>Aside:</b> ${text}.` : null, "Changes waiting in Aside", `${text}.`, "Open Aside", open);
  // said on the page, not only under the bell: nothing in the queue runs until Send is pressed
  $("queuedbar").hidden = !(d.queued || d.rejected) || !$("dock").hidden;
  const line = [d.rejected && "The reviewer rejected a change. Read why before you keep it.", d.queued && `${d.queued} change${d.queued === 1 ? " is" : "s are"} lined up in Aside. Press Send to start ${d.queued === 1 ? "it" : "them"}.`].filter(Boolean).join(" ");
  if ($("queuedtext").textContent !== line) $("queuedtext").textContent = line; // unchanged text is not read out again
  $("queuedopen").textContent = d.review ? "Open review" : "Open queue";
  $("queuedopen").onclick = open;
}
setInterval(() => fetch("/api/aside").then(r => r.json()).then(drawPending).catch(() => {}), 3000);
$("readpage").onclick = () => window.open("/report", "_blank", "noopener");
