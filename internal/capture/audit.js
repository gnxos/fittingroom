async () => { await document.fonts.ready;
  const q = (s) => [...document.querySelectorAll(s)];
  const hasText = (e) => [...e.childNodes].some(n => n.nodeType === 3 && n.textContent.trim());
  const fam = {}, sizes = {};
  q('body *').forEach(e => { if (!hasText(e)) return; const cs = getComputedStyle(e);
    const f = cs.fontFamily.split(',')[0].trim().replace(/['"]/g,''); fam[f] = (fam[f]||0)+1; sizes[cs.fontSize] = (sizes[cs.fontSize]||0)+1; });
  const faces = [...document.fonts].map(f => ({family: f.family.replace(/['"]/g,''), weight: f.weight, status: f.status}));
  const icons = q('link[rel*="icon"], link[rel="manifest"], link[rel="apple-touch-icon"]').map(l => ({rel: l.rel, href: l.getAttribute('href')}));
  const meta = {}; q('meta[property^="og:"], meta[name^="twitter:"], meta[name="theme-color"], meta[name="description"]').forEach(m => meta[m.getAttribute('property') || m.getAttribute('name')] = m.content);
  const imgs = q('img').map(i => ({src: i.currentSrc || i.src, alt: i.getAttribute('alt'), w: i.naturalWidth, shownW: Math.round(i.getBoundingClientRect().width), broken: i.complete && i.naturalWidth === 0}));
  const colours = {}; q('body *').forEach(e => { const cs = getComputedStyle(e);
    [cs.color, cs.backgroundColor, cs.borderTopColor].forEach(c => { if (c && !/rgba\(0, 0, 0, 0\)/.test(c)) colours[c] = (colours[c]||0)+1; }); });
  const radii = {}; q('body *').forEach(e => { const r = getComputedStyle(e).borderTopLeftRadius; if (r && r !== '0px') radii[r] = (radii[r]||0)+1; });
  const emoji = (document.body.innerText.match(/[\u{1F300}-\u{1FAFF}\u{2600}-\u{27BF}]/gu) || []).length;
  const noFocus = q('a,button,input,select,textarea,[tabindex]').filter(e => { e.focus(); const cs = getComputedStyle(e); return document.activeElement === e && cs.outlineStyle === 'none' && cs.boxShadow === 'none'; }).length;
  const label = (e) => (e.innerText || e.value || e.getAttribute('aria-label') || e.title || '').trim().replace(/\s+/g,' ').slice(0,80);
  const rect = (e) => { const r = e.getBoundingClientRect(); return {x: Math.round(r.x), y: Math.round(r.y + scrollY), w: Math.round(r.width), h: Math.round(r.height)}; };
  const headings = q('h1,h2,h3').slice(0,30).map(e => ({tag: e.tagName, text: label(e)}));
  const nav = q('nav a, header a, [role=navigation] a').slice(0,40).map(e => ({text: label(e), href: e.getAttribute('href')}));
  const buttons = q('button, [role=button], a.btn, input[type=submit]').slice(0,60).map(e => ({text: label(e), ...rect(e)}));
  const inputs = q('input, select, textarea').slice(0,40).map(e => ({type: e.type || e.tagName.toLowerCase(), name: e.name || e.id || '', label: (e.labels && e.labels[0] ? e.labels[0].innerText.trim() : (e.getAttribute('aria-label') || e.placeholder || '')).slice(0,80)}));
  return {title: document.title, lang: document.documentElement.lang, text: document.body.innerText.slice(0, 5000), headings, nav, buttons, inputs,
    fam, sizes, faces, icons, meta, imgs, colours, radii, svgIcons: q('svg').length, emoji, noFocus,
    overflowX: document.documentElement.scrollWidth - innerWidth, h1: q('h1').length, height: document.documentElement.scrollHeight};
}
