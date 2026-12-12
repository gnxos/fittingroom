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
  // ---- more faults a person would notice: contrast, labels, tiny text, heading order ----
  const rgba = (c) => { let m = c.match(/^rgba?\(([^)]+)\)/); if (m) { const p = m[1].split(/[ ,\/]+/).filter(Boolean).map(Number); return {r: p[0], g: p[1], b: p[2], a: p.length > 3 ? p[3] : 1}; }
    m = c.match(/^color\(srgb ([^)]+)\)/); if (m) { const p = m[1].split(/[ \/]+/).filter(Boolean).map(Number); return {r: p[0]*255, g: p[1]*255, b: p[2]*255, a: p.length > 3 ? p[3] : 1}; } return null; };
  const lum = ({r, g, b}) => { const f = (v) => { v /= 255; return v <= 0.03928 ? v / 12.92 : Math.pow((v + 0.055) / 1.055, 2.4); }; return 0.2126*f(r) + 0.7152*f(g) + 0.0722*f(b); };
  const bgOf = (e) => { for (let n = e; n; n = n.parentElement) { const c = rgba(getComputedStyle(n).backgroundColor); if (c && c.a > 0.5) return c; } return {r: 255, g: 255, b: 255, a: 1}; }; // approximation: ignores background images
  const seen = (e) => e.getClientRects().length > 0 && getComputedStyle(e).visibility !== 'hidden';
  let lowContrast = 0, tinyText = 0;
  q('body *').forEach(e => { if (!hasText(e) || !seen(e)) return; const cs = getComputedStyle(e), fg = rgba(cs.color), bg = bgOf(e), size = parseFloat(cs.fontSize);
    if (size < 11) tinyText++;
    if (!fg || fg.a < 0.5) return; const a = lum(fg), b = lum(bg), ratio = (Math.max(a, b) + 0.05) / (Math.min(a, b) + 0.05), large = size >= 24 || (size >= 18.66 && parseInt(cs.fontWeight) >= 700);
    if (ratio < (large ? 3 : 4.5)) lowContrast++; });
  const named = (e) => (e.innerText || '').trim() || e.getAttribute('aria-label') || e.getAttribute('aria-labelledby') || e.getAttribute('title') || (e.labels && e.labels.length) || e.querySelector('img[alt]:not([alt=""])') || e.querySelector('svg title');
  const unlabelled = q('button, a[href], select, textarea, input:not([type=hidden])').filter(e => seen(e) && !named(e)).length;
  let headingSkips = 0, prev = 0; q('h1,h2,h3,h4,h5,h6').forEach(h => { const n = +h.tagName[1]; if (prev && n > prev + 1) headingSkips++; prev = n; });
  // ---- signs of a generic, machine-made look ----
  const hue = ({r, g, b}) => { r /= 255; g /= 255; b /= 255; const mx = Math.max(r, g, b), mn = Math.min(r, g, b), d = mx - mn; if (!d) return -1; const h = mx === r ? ((g - b) / d) % 6 : mx === g ? (b - r) / d + 2 : (r - g) / d + 4; return (h * 60 + 360) % 360; };
  let slopGradient = 0; q('body *').forEach(e => { const bi = getComputedStyle(e).backgroundImage; if (!/gradient\(/.test(bi)) return;
    const hs = (bi.match(/rgba?\([^)]+\)/g) || []).map(rgba).filter(Boolean).map(hue).filter(h => h >= 0); if (hs.length >= 2 && hs.every(h => h >= 200 && h <= 310) && Math.max(...hs) - Math.min(...hs) > 20) slopGradient++; });
  const radiusTotal = Object.values(radii).reduce((a, b) => a + b, 0), radiusTop = Math.max(0, ...Object.entries(radii).filter(([r]) => parseFloat(r) >= 12 && !r.includes('%') && parseFloat(r) < 500).map(([, n]) => n));
  const slopRounding = radiusTotal >= 12 && radiusTop / radiusTotal >= 0.85 ? 1 : 0;
  const stock = ['arial', 'helvetica', 'helvetica neue', 'times new roman', 'times', 'system-ui', '-apple-system', 'blinkmacsystemfont', 'segoe ui', 'roboto', 'sans-serif', 'serif', 'georgia', 'monospace', 'ui-sans-serif', 'ui-serif', 'inter', 'sf pro text'];
  const slopFonts = !faces.length && Object.keys(fam).length > 0 && Object.keys(fam).every(f => stock.includes(f.toLowerCase())) ? 1 : 0;
  // ---- rules a designer's checklist states in code terms ----
  let transitionAll = 0, trackedCaps = 0;
  q('body, body *').forEach(e => { const cs = getComputedStyle(e);
    if (cs.transitionProperty === 'all' && parseFloat(cs.transitionDuration) > 0) transitionAll++;
    if (hasText(e) && (cs.textTransform === 'uppercase' || cs.fontVariantCaps.includes('caps')) && parseFloat(cs.letterSpacing) > 0) trackedCaps++; });
  const middleDots = (document.body.innerText.match(/\S [\u00b7\u2022] \S/g) || []).length;
  const noClip = [document.documentElement, document.body].some(e => getComputedStyle(e).overflowX !== 'clip') ? 1 : 0;
  // ---- rules read from the page's own stylesheets ----
  let radioTabs = 0, tipHover = false, tipFocus = false, pausedRule = false, autoRules = 0, vhHero = 0, rawSpace = 0, spaceTokens = false, borderShift = 0, stickyRules = 0, focusTransition = 0, literalColours = 0, literalFonts = 0, gridNoMin = 0, motionRules = 0, reducedRule = 0;
  const colourRe = /#[0-9a-f]{3,8}\b|rgba?\(|hsla?\(/i, tokenBlock = /^(:root|html)\b/;
  const walk = (rules) => { for (const r of rules) {
    if (r.type === 1) { // a style rule
      const isTokens = tokenBlock.test(r.selectorText), sel = r.selectorText;
      if (/input\[type=["']?radio["']?\]|\.(radio|tab-input|tab-radio)\b/i.test(sel) && /absolute|fixed/.test(r.style.position) && /^0(px|rem)?$/.test(r.style.top.trim())) radioTabs++;
      if (/tooltip|tip\b/i.test(sel) && /(\d{3,})ms|([1-9][\d.]*)s\b/.test(r.style.transitionDelay || '')) { if (/:hover/.test(sel)) tipHover = true; if (/:focus/.test(sel)) tipFocus = true; }
      if (/:hover|:focus|\[data-loop\]/.test(sel) && /paused/.test(r.style.animationPlayState)) pausedRule = true;
      if (/carousel|marquee|ticker|rotate|slider|scroll|auto/i.test(sel) && r.style.animationIterationCount === 'infinite') autoRules++;
      for (let i = 0; i < r.style.length; i++) { const prop = r.style[i], v = r.style.getPropertyValue(prop);
        if (prop.startsWith('--')) { if (prop.startsWith('--space')) spaceTokens = true; continue; }
        if ((prop === 'height' || prop === 'min-height') && /\b\d+(\.\d+)?vh\b/.test(v)) vhHero++;
        if (!isTokens && /^(padding|margin|gap|row-gap|column-gap)/.test(prop) && /[1-9]\d*(\.\d+)?px/.test(v) && !v.includes('var(')) rawSpace++;
        if (/:focus/.test(r.selectorText) && prop === 'border-top-width') { const w = parseFloat(v); const base = [...rules].find(x => x.type === 1 && x.selectorText === r.selectorText.replace(/:focus(-visible)?/, '')); const bw = base && parseFloat(base.style.getPropertyValue('border-top-width')); if (w >= 0 && bw >= 0 && w !== bw) borderShift++; }
        if (!isTokens && colourRe.test(v) && !/^var\(/.test(v.trim())) literalColours++;
        if (!isTokens && (prop === 'font-family' || prop === 'font') && /["',]/.test(v) && !v.includes('var(')) literalFonts++;
        if (/:focus/.test(r.selectorText) && /^transition/.test(prop) && !/^(none|0s|initial)\b/.test(v.trim())) focusTransition++;
        if (prop === 'position' && v.trim() === 'sticky' && /^0(px)?$/.test(r.style.top)) stickyRules++;
        if (prop === 'grid-template-columns' && /\dfr\b/.test(v) && !v.includes('minmax(')) gridNoMin++;
        if ((prop === 'transition' || prop === 'transition-duration' || prop === 'animation' || prop === 'animation-name') && !/^(none|0s|initial)\b/.test(v.trim())) motionRules++; }
    } else if (r.type === 7) motionRules++; // @keyframes
    else if (r.type === 4) { if (/prefers-reduced-motion/.test(r.conditionText || r.media.mediaText)) reducedRule++; walk(r.cssRules); }
  } };
  for (const sh of document.styleSheets) { try { walk(sh.cssRules); } catch (e) { /* a stylesheet from another site cannot be read */ } }
  const noRadioGuard = ![...document.scripts].some(x => /preventScroll/.test(x.textContent));
  const radioTabsOut = noRadioGuard ? radioTabs : 0, tooltipDelay = tipHover && tipFocus ? 1 : 0, autoRotate = pausedRule ? 0 : autoRules;
  const inlineJs = [...document.scripts].filter(x => !x.src).map(x => x.textContent).join('\n');
  let fakeSend = 0;
  if (document.querySelector('form') && inlineJs && !/\bfetch\s*\(|XMLHttpRequest|sendBeacon|\.submit\s*\(\s*\)|axios|\$\.ajax/.test(inlineJs)) {
    const SUCCESS = /\b(sent|thanks|thank you|reserved|booked|on the list|subscribed|in touch|received|confirmed|ordered|chosen|on its way|signed up|all set|you're in|you are in|done)\b/i, NEG = /\b(not|nothing|no|never|isn't|wasn't|didn't|cannot|can't|failed|try again|soon)\b/i;
    for (const m of inlineJs.matchAll(/(["'`])((?:(?!\1)[^\\\n]|\\.){4,140})\1/g)) { const str = m[2], words = str.trim().split(/\s+/); if (words.length >= 2 && SUCCESS.test(words.slice(0, 4).join(' ')) && !NEG.test(str)) { fakeSend = 1; break; } }
  }
  const wordBlocks = q('body *').filter(e => hasText(e) && seen(e)).map(e => ({ y: e.getBoundingClientRect().top + scrollY, n: [...e.childNodes].filter(c => c.nodeType === 3).map(c => c.textContent.trim().split(/\s+/).filter(Boolean).length).reduce((a, b) => a + b, 0) }));
  const wordBudget = wordBlocks.some(b => wordBlocks.filter(c => c.y >= b.y && c.y < b.y + 900).reduce((a, c) => a + c.n, 0) > 80) ? 1 : 0;
  let stampText = '';
  for (const sh of document.styleSheets) { const n = sh.ownerNode; let t = ''; if (n && n.tagName === 'STYLE') t = n.textContent; else if (sh.href) { try { t = await (await fetch(sh.href)).text(); } catch (e) { /* unreadable */ } } if (t.trim()) { stampText = t; break; } }
  const noStamp = /^\s*(@charset[^;]*;\s*)?\/\*\s*Hallmark\s*\u00b7/.test(stampText) ? 0 : 1;
  const rawSpacing = spaceTokens ? rawSpace : 0;
  const noReducedMotion = motionRules > 0 && reducedRule === 0 ? 1 : 0;
  const italicHeading = q('h1,h2,h3').filter(h => [...h.querySelectorAll('em,i')].some(x => x.innerText.trim() && x.innerText.trim() !== h.innerText.trim() && getComputedStyle(x).fontStyle === 'italic')).length;
  const bordered = (e) => { const cs = getComputedStyle(e), r = e.getBoundingClientRect(); return (Math.min(parseFloat(cs.borderTopWidth), parseFloat(cs.borderRightWidth), parseFloat(cs.borderBottomWidth), parseFloat(cs.borderLeftWidth)) > 0 || cs.boxShadow !== 'none') && r.width >= 120 && r.height >= 32 && !/^(INPUT|SELECT|TEXTAREA|BUTTON|CODE|PRE|IMG|IFRAME|SUMMARY)$/.test(e.tagName); };
  const cardInCard = q('body *').filter(e => bordered(e) && (() => { for (let p = e.parentElement; p && p !== document.body; p = p.parentElement) if (bordered(p)) return true; return false; })()).length;
  const svgNoName = q('svg').filter(v => v.getAttribute('aria-hidden') !== 'true' && !v.getAttribute('aria-label') && !v.getAttribute('aria-labelledby') && !v.querySelector('title')).length;
  const eyebrows = q('h1,h2,h3').filter(h => { const p = h.previousElementSibling; if (!p) return false; const t = (p.innerText || '').trim();
    if (!t || t.length > 40 || p.querySelector('h1,h2,h3,p,ul,div')) return false; const cs = getComputedStyle(p);
    return parseFloat(cs.fontSize) < parseFloat(getComputedStyle(h).fontSize) * 0.8 && (cs.textTransform === 'uppercase' || parseFloat(cs.letterSpacing) > 0 || /^\d+\s*[\/.\u2013-]/.test(t)); }).length;
  const capsTightLeading = q('body *').filter(e => { if (!hasText(e)) return false; const cs = getComputedStyle(e), lh = parseFloat(cs.lineHeight), fs = parseFloat(cs.fontSize); return cs.textTransform === 'uppercase' && lh > 0 && lh / fs < 1; }).length;
  const stickyTop = q('body *').filter(e => { const cs = getComputedStyle(e); return cs.position === 'sticky' && parseFloat(cs.top) === 0; }).length, stickyStack = Math.max(0, stickyTop - 1, stickyRules - 1);
  const autoplayVideo = q('video[autoplay]').filter(v => !v.muted && !v.hasAttribute('muted')).length;
  const labelWrap = q('button, a.btn, nav a, [role=button]').filter(e => { if (!seen(e) || !(e.innerText || '').trim()) return false; const rg = document.createRange(); rg.selectNodeContents(e); return new Set([...rg.getClientRects()].filter(r => r.width > 0).map(r => Math.round(r.top / 4))).size > 1; }).length;
  const chromeAncestor = (e) => { for (let n = e; n; n = n.parentElement) { const p = getComputedStyle(n).position; if (p === 'fixed' || p === 'sticky') return true; } return false; };
  const textCovered = q('body *').filter(e => { if (!hasText(e) || !seen(e) || chromeAncestor(e)) return false; const r = e.getBoundingClientRect(); if (r.width < 4 || r.height < 4 || r.top < 0 || r.bottom > innerHeight) return false;
    const top = document.elementFromPoint(r.left + r.width / 2, r.top + r.height / 2); if (!top || top === e || e.contains(top) || top.contains(e)) return false;
    const c = rgba(getComputedStyle(top).backgroundColor); return (c && c.a >= 0.9) || /^(IMG|VIDEO|CANVAS)$/.test(top.tagName); }).length;
  const inventedMetrics = ((document.body.innerText.match(/\b\d+(\.\d+)?\s?[x\u00d7]\s?(faster|more|better|less)|\b\d{1,3}(,\d{3})+\+?\s+(teams|customers|users|companies)|\b\d+%\s+(faster|more|increase)/gi)) || []).length;
  const browserBar = q('body *').filter(e => { const kids = [...e.children].filter(k => { const r = k.getBoundingClientRect(), cs = getComputedStyle(k); return r.width >= 6 && r.width <= 16 && Math.abs(r.width - r.height) < 2 && parseFloat(cs.borderTopLeftRadius) >= r.width / 2 - 1; }); return kids.length >= 3; }).length;
  const arrows = q('a, button').filter(e => /[→←↗➜]/.test(e.innerText)).length;
  const hiddenAtRest = q('body *').filter(e => { const r = e.getBoundingClientRect(); return parseFloat(getComputedStyle(e).opacity) === 0 && r.width > 0 && r.height > 0 && (e.innerText || '').trim(); }).length;
  const label = (e) => (e.innerText || e.value || e.getAttribute('aria-label') || e.title || '').trim().replace(/\s+/g,' ').slice(0,80);
  const rect = (e) => { const r = e.getBoundingClientRect(); return {x: Math.round(r.x), y: Math.round(r.y + scrollY), w: Math.round(r.width), h: Math.round(r.height)}; };
  const headings = q('h1,h2,h3').slice(0,30).map(e => ({tag: e.tagName, text: label(e)}));
  const nav = q('nav a, header a, [role=navigation] a').slice(0,40).map(e => ({text: label(e), href: e.getAttribute('href')}));
  const buttons = q('button, [role=button], a.btn, input[type=submit]').slice(0,60).map(e => ({text: label(e), ...rect(e)}));
  const inputs = q('input, select, textarea').slice(0,40).map(e => ({type: e.type || e.tagName.toLowerCase(), name: e.name || e.id || '', label: (e.labels && e.labels[0] ? e.labels[0].innerText.trim() : (e.getAttribute('aria-label') || e.placeholder || '')).slice(0,80)}));
  return {title: document.title, lang: document.documentElement.lang, text: document.body.innerText.slice(0, 5000), headings, nav, buttons, inputs,
    fam, sizes, faces, icons, meta, imgs, colours, radii, svgIcons: q('svg').length, emoji, noFocus, lowContrast, tinyText, unlabelled, headingSkips, slopGradient, slopRounding, slopFonts, transitionAll, trackedCaps, middleDots, noClip, literalColours, literalFonts, gridNoMin, noReducedMotion, italicHeading, cardInCard, arrows, hiddenAtRest, focusTransition, svgNoName, eyebrows, capsTightLeading, stickyStack, autoplayVideo, labelWrap, textCovered, inventedMetrics, browserBar, vhHero, rawSpacing, borderShift, radioTabs: radioTabsOut, tooltipDelay, autoRotate, fakeSend, wordBudget, noStamp,
    overflowX: document.documentElement.scrollWidth - innerWidth, h1: q('h1').length, height: document.documentElement.scrollHeight};
}
