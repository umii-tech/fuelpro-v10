/* Pump-Nigran UI 48.1: dropdown sheet and Shift Wizard layout. Presentation only: no request, calculation or stored value is changed.
   Loaded after app.js. */
(() => {
  'use strict';
  const $$ = (q, r = document) => [...r.querySelectorAll(q)];
  const make = (tag, props = {}, ...kids) => { const e = Object.assign(document.createElement(tag), props); e.append(...kids); return e; };

  /* ---- 2. Dropdowns: our own sheet instead of the phone's picker ---- */
  const wanted = s => s instanceof HTMLSelectElement && !s.multiple && !s.disabled && !(s.size > 1);
  const titleOf = s => s.getAttribute('aria-label') || [...(s.closest('label')?.childNodes || [])].filter(n => n.nodeType === 3).map(n => n.textContent).join('').trim() || (s.id === 'unit' ? 'Business' : 'Choose one');
  function sheet(s) {
    if (document.querySelector('dialog.ui48-sheet')) return;
    const d = make('dialog', {className: 'ui48-sheet'}), list = make('div', {className: 'ui48-list'});
    const done = () => { d.close(); d.remove(); s.focus({preventScroll: true}); };
    list.setAttribute('role', 'listbox');
    for (const o of s.options) {
      if (o.hidden) continue;
      const b = make('button', {type: 'button', className: 'ui48-opt' + (o.value === '' ? ' ui48-none' : ''), disabled: o.disabled}, make('span', {textContent: o.textContent}), make('i'));
      b.setAttribute('role', 'option'); b.setAttribute('aria-selected', String(o.selected));
      b.onclick = () => {
        const changed = s.selectedIndex !== o.index;
        s.selectedIndex = o.index; done();
        if (changed) { s.dispatchEvent(new Event('input', {bubbles: true})); s.dispatchEvent(new Event('change', {bubbles: true})); }
      };
      list.append(b);
    }
    const close = make('button', {type: 'button', className: 'ui48-x', textContent: '✕', onclick: done});
    close.setAttribute('aria-label', 'Close');
    d.append(make('div', {className: 'ui48-head'}, make('b', {textContent: titleOf(s).replace(/\s*\*$/, '')}), close));
    if (s.options.length > 8) d.append(make('input', {type: 'search', className: 'field', placeholder: 'Search', oninput: e => {
      const q = e.target.value.trim().toLowerCase();
      for (const b of list.children) b.hidden = !b.textContent.toLowerCase().includes(q);
    }}));
    d.append(list);
    d.onclick = e => { if (e.target === d) done(); };
    d.oncancel = e => { e.preventDefault(); done(); };
    document.body.append(d); d.showModal();
    list.querySelector('[aria-selected=true]')?.scrollIntoView({block: 'nearest'});
  }
  const target = e => { const s = e.target.closest?.('select'); return s && wanted(s) ? s : null; };
  let from = null, touched = 0;
  document.addEventListener('touchstart', e => { const t = e.touches[0]; from = {x: t.clientX, y: t.clientY}; }, {capture: true, passive: true});
  document.addEventListener('touchend', e => {
    const s = target(e), t = e.changedTouches[0];
    if (!s || !from || Math.hypot(t.clientX - from.x, t.clientY - from.y) > 10) return; // a scroll, not a tap
    e.preventDefault(); touched = Date.now(); sheet(s);
  }, {capture: true, passive: false});
  document.addEventListener('mousedown', e => { const s = target(e); if (s && e.button === 0) { e.preventDefault(); if (Date.now() - touched > 700) sheet(s); } }, true);
  document.addEventListener('click', e => { const s = target(e); if (s) e.preventDefault(); }, true);
  document.addEventListener('keydown', e => { const s = target(e); if (s && (e.key === 'Enter' || e.key === ' ' || (e.altKey && e.key === 'ArrowDown'))) { e.preventDefault(); sheet(s); } }, true);

  /* ---- 3. Shift Wizard: numbered sections, short labels with the details under them ---- */
  const NOZZLE = /^(.*) closing \((L|kg), opening ([\d,.]+), (Rs\. [\d,.]+)\/(?:L|kg)\)( \*)?$/;
  function wizard() {
    for (const h of $$('#view form > h3')) {
      if (h.textContent.trim() !== 'Shift entry') continue;
      const f = h.parentElement;
      f.classList.add('ui48-shift');
      for (const s of $$(':scope > h3', f).slice(1)) if (!s.classList.contains('ui48-step')) {
        s.classList.add('ui48-step');
        const m = /^(\d+)\.\s*(.*)$/.exec(s.textContent);
        if (m) s.replaceChildren(make('i', {textContent: m[1]}), m[2]); else s.classList.add('ui48-sub');
      }
      for (const label of $$('label', f)) {
        const text = [...label.childNodes].find(n => n.nodeType === 3), m = text && NOZZLE.exec(text.textContent);
        if (!m) continue;
        text.textContent = `${m[1]} closing reading${m[5] || ''}`;
        text.after(make('small', {className: 'ui48-hint', textContent: `Opening ${m[3]} ${m[2]}  ·  Rate ${m[4]} per ${m[2]}`}));
      }
    }
  }

  let queued = false;
  const apply = () => { queued = false; wizard(); };
  new MutationObserver(() => { if (!queued) { queued = true; requestAnimationFrame(apply); } }).observe(document.body, {childList: true, subtree: true});
  apply();
})();
