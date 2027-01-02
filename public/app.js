try { if (localStorage.getItem('light')) document.documentElement.classList.add('light'); } catch {}
const $ = s => document.querySelector(s);
const el = (tag, props = {}, ...kids) => { const e = Object.assign(document.createElement(tag), props); e.append(...kids); return e; };
const rs = p => (p < 0 ? '-' : '') + 'Rs. ' + (Math.abs(p) / 100).toLocaleString('en-PK', {maximumFractionDigits: 2});
const qty = v => v == null ? 'piped' : (v / 1000).toLocaleString();
const when = d => new Date(d).toLocaleString('en-GB', {timeZone: 'Asia/Karachi', day: '2-digit', month: '2-digit', year: 'numeric', hour: '2-digit', minute: '2-digit'});
const dmy = d => d ? d.split('-').reverse().join('/') : '-';
// A mouse wheel over a focused number box must not change the amount.
document.addEventListener('wheel', () => { if (document.activeElement?.type === 'number') document.activeElement.blur(); }, {passive: true});
const n = (v, k) => Math.round(Number(v || 0) * k);
const sum = (a, k) => a.reduce((t, x) => t + x[k], 0);
const KINDS = {fuel: ['Fuel', 'L'], cng: ['CNG', 'kg'], lube: ['Lube', 'pcs']};
// 46. One name for the app, everywhere it is written down.
const BRAND = 'Pump-Nigran';
const manageOps = body => api('ops', {unit: unit.id, ...body});
let ops, billing, queue, cash, opId = crypto.randomUUID(), hist, purchaseId = crypto.randomUUID();
let token = sessionStorage.getItem('t'), me, unit, data, page, profile, saleId = crypto.randomUUID(), timer, payId = crypto.randomUUID();
const show = (t, bad, retry) => {
  const box = $('#msg'); clearTimeout(timer);
  box.replaceChildren(...(t ? [el('span', {textContent: t})] : []));
  box.classList.toggle('error', !!bad);
  if (retry) box.append(el('button', {className: 'btn-line ml-2', textContent: 'Retry', onclick: () => { box.replaceChildren(); retry(); }}));
  if (bad) box.append(el('button', {className: 'btn-line ml-2', textContent: 'Dismiss', onclick: () => box.replaceChildren()}));
  else timer = setTimeout(() => box.replaceChildren(), 4000);
};
function ask(title, lines, {label = 'Confirm', tone = 'btn', reason = false, field = 'Reason', rows = []} = {}) {
  return new Promise(done => {
    const why = el('input', {className: 'field', required: reason, minLength: 3});
    const f = el('form', {method: 'dialog', className: 'space-y-3'}, el('h3', {className: 'text-lg font-bold', textContent: title}), ...lines.map(t => el('p', {textContent: t})),
      ...(rows.length ? [el('table', {className: 'calc'}, el('tbody', {}, ...rows.map(([k, v, kind]) => el('tr', {className: kind || ''}, el('th', {textContent: k, scope: 'row'}), el('td', {textContent: v})))))] : []),
      ...(reason ? [el('label', {className: 'block'}, field + ' *', why)] : []),
      el('div', {className: 'grid grid-cols-2 gap-2'}, el('button', {type: 'button', className: 'btn-line', textContent: 'Cancel', onclick: () => d.close()}), el('button', {className: tone, textContent: label, value: 'yes'})));
    const d = el('dialog', {className: 'modal'}, f);
    d.onclose = () => { d.remove(); done(d.returnValue === 'yes' ? why.value.trim() || true : false); };
    document.body.append(d); d.showModal();
  });
}
const whenSec = d => new Date(d).toLocaleString('en-GB', {timeZone: 'Asia/Karachi', day: '2-digit', month: '2-digit', year: 'numeric', hour: '2-digit', minute: '2-digit', second: '2-digit'});
// 5. One wording for every balance, same sign rule everywhere: customers owe udhaar or hold an advance; suppliers are payable or hold an advance.
const standing = (p, type) => !p ? 'Settled' : p > 0 ? (type === 'customer' ? 'Udhaar ' : 'Payable ') + rs(p) : 'Advance ' + rs(-p);
// 11. Plan prices live in one place only.
const PLANS = [['basic', 'Basic', 1999, 1], ['growth', 'Growth', 4499, 3], ['pro', 'Pro', 7499, 5]];
// 20. Every screen has a URL, so the phone's Back button and the in-app Back arrow work.
const ROUTES = {'Owner dashboard': 'owner-dashboard', 'Dashboard': 'dashboard', 'Shift Wizard': 'shift-wizard', POS: 'pos', Approvals: 'approvals', 'Rate change': 'rate-change', Accounts: 'accounts', Stock: 'stock', Purchases: 'purchases', Customers: 'customers', Suppliers: 'suppliers', Contacts: 'contacts', Staff: 'staff', History: 'history', Reports: 'reports', Operations: 'operations', Subscription: 'subscription', 'Licence Manager': 'licence', Settings: 'settings', 'My record': 'record'};
const fromHash = () => Object.keys(ROUTES).find(k => ROUTES[k] === location.hash.slice(1)) || null;
const pill = t => el('span', {className: 'pill pill-' + t, textContent: t});
const litres = i => (i.lines || []).reduce((t, l) => t + l.closing - l.opening - l.test, 0);
const value = (q, price) => Math.round(q * price / 1000);
const accountsOf = type => (data.accounts || []).filter(a => a.type === type);
const accountName = id => (data.accounts || []).find(a => a.id === id)?.name || '';
const paidFrom = r => r.sub_id ? accountName(r.sub_id) || `Closed ${r.account} account` : r.account === 'bank' || r.account === 'digital' ? `${nice(r.account)} (general)` : nice(r.account);
// The cash calculation shown before a shift is saved or decided. Same terms as totals().
function hisab(i) {
  const t = totals(i), sum = a => (a || []).reduce((s, e) => s + (e.party_id ? e.amount : 0), 0);
  const via = (label, id) => accountName(id) ? `${label} (${accountName(id)})` : label;
  return [['Sale', rs(t.sale)], ['+ Opening cash', rs(i.float || 0)], ['+ Recovery', rs(sum(i.recoveries))], ['− Udhaar', rs(sum(i.credits))],
    ['− Digital', rs(i.digital || 0)], [via('− Bank', i.bank_id), rs(i.bank || 0)], ['− Expenses', rs(i.expense || 0)], ['− Supplier payments', rs(sum(i.payments))],
    ...(i.receipts?.length ? [['+ Handover received', rs(i.receipts.reduce((s, x) => s + x.received, 0))]] : []), ...(i.moves?.length ? [['− Handover given', rs(i.moves.reduce((s, x) => s + x.amount, 0))]] : []),
    ['Expected cash', rs(t.expected), 'total'], ['Counted cash', rs(i.counted || 0)],
    [t.variance === 0 ? 'Balanced' : t.variance < 0 ? 'Short' : 'Excess', rs(Math.abs(t.variance)), t.variance < 0 ? 'total short' : 'total over']]
    .map(row => row[0] === '− Digital' ? [via('− Digital', i.digital_id), row[1]] : row);
}
function totals(i) {
  const add = a => (a || []).reduce((t, e) => t + (e.party_id ? e.amount : 0), 0); // no customer or supplier chosen: not counted
  const sale = (i.lines || []).reduce((t, l) => t + value(l.closing - l.opening - l.test, l.price), 0) + (i.items || []).reduce((t, x) => t + value(x.qty, x.price), 0);
  const expected = i.float + sale + add(i.recoveries) - add(i.credits) - add(i.payments) - i.digital - (i.bank || 0) - i.expense
    + (i.receipts || []).reduce((t, x) => t + x.received, 0) - (i.moves || []).reduce((t, x) => t + x.amount, 0);
  return {sale, expected, variance: i.counted - expected};
}

// A progress bar for anything the person is waiting on, with the reason after 3 seconds.
let waitingCalls = 0, slowTimer;
function busy(step) {
  waitingCalls += step;
  let bar = $('#bar');
  if (waitingCalls > 0 && !bar) {
    bar = el('div', {id: 'bar', role: 'progressbar', ariaLabel: 'Loading'}, el('i'), el('span'));
    document.body.append(bar);
    slowTimer = setTimeout(() => { bar.querySelector('span').textContent = navigator.onLine ? 'Still loading: the server or network is slow' : 'No internet connection'; }, 3000);
  } else if (waitingCalls <= 0) { clearTimeout(slowTimer); bar?.remove(); }
}
async function api(path, body) {
  const quiet = path.startsWith('notify') || path === 'oil';
  if (!quiet) busy(1);
  try { const out = await request(path, body); if (body && token) setTimeout(checkNotices, 500); return out; } finally { if (!quiet) busy(-1); }
}
let oil, urdu = false;
function oilCard() {
  const box = el('div', {className: 'card space-y-2'});
  const draw = () => box.replaceChildren(el('h3', {textContent: urdu ? 'عالمی تیل کی قیمت' : 'World oil prices'}),
    ...oil.map(o => { const d = o.price - o.prev, up = d > 0; return el('p', {dir: urdu ? 'rtl' : 'ltr', textContent: urdu
      ? `${o.name}: $${o.price.toFixed(2)} فی بیرل، ${d === 0 ? 'کوئی تبدیلی نہیں' : `$${Math.abs(d).toFixed(2)} ${up ? 'اضافہ' : 'کمی'}`} (${dmy(o.date)})`
      : `${o.name}: $${o.price.toFixed(2)} per barrel, ${d === 0 ? 'unchanged' : `${up ? 'up' : 'down'} $${Math.abs(d).toFixed(2)}`} (${dmy(o.date)})`}); }),
    el('small', {textContent: urdu ? 'ذریعہ: US EIA۔ تاخیر سے آتی ہے؛ یہ پاکستان کے ریٹ کی تصدیق یا پیشگوئی نہیں۔' : 'Source: US EIA, published with a delay. Not a forecast or confirmation of Pakistan rates.'}),
    ro(el('button', {type: 'button', className: 'btn-line', textContent: urdu ? 'English' : 'اردو', onclick: () => { urdu = !urdu; draw(); }})));
  box.append(el('p', {textContent: 'Loading world oil prices…'}));
  if (oil) draw();
  else api('oil').then(rows => { oil = rows; draw(); }).catch(e => box.replaceChildren(el('p', {textContent: 'World oil prices: ' + e.message})));
  return box;
}
const pause = ms => new Promise(done => setTimeout(done, ms));
// The save is already on the server. A failed screen update must not look like a failed save.
async function refreshAfterSave(done) {
  let last;
  for (const wait of [0, 2000]) {
    if (wait) await pause(wait);
    try { await refresh(); show(done); return true; } catch (e) { last = e; }
  }
  document.body.classList.remove('loading');
  show(`${done}. Do not enter it again. The screen could not update: ${last.message}`, true, () => refreshAfterSave(done));
  return false;
}
async function request(path, body, extra) {
  const send = () => fetch('/api/' + path, {signal: AbortSignal.timeout(15000), method: body ? 'POST' : 'GET', headers: {'X-App-Key': token || '', ...extra}, body: body && JSON.stringify(body)});
  const reading = !body || body.action === 'list'; // a read changes nothing, so it is safe to ask twice
  let r;
  try {
    try { r = await send(); } catch (e) { if (!reading) throw e; await pause(800); r = await send(); }
    if (reading && r.status >= 500) { await pause(800); r = await send(); }
  } catch (e) { throw Object.assign(Error(e.name === 'TimeoutError' || e.name === 'AbortError' ? 'request timed out, check your signal' : 'could not reach the server, check your signal'), {net: true}); }
  const d = await r.json().catch(() => ({}));
  // 46. A 402 means the business is read-only (expired or suspended). The server says which,
  // and the screen reacts at once: banner on, every Save off, until a later call clears it.
  if (r.status === 402 && d && typeof d === 'object') { me.expired = !!d.expired; me.suspended = !!d.suspended; me.readonly = true; readonlyChanged(); }
  if (!r.ok) throw Object.assign(Error(d.error || 'Request failed'), {status: r.status});
  if (body && body.action !== 'list') { for (const k of Object.keys(cache)) delete cache[k]; stationCopy = {}; } // a save makes every cached screen stale
  return d;
}
const manage = body => api('manage', {unit: unit?.id, ...body});
// 21. Date boxes show and take 31/12/2026; the form receives 2026-12-31.
const dateField = (name, label, required, value = '') => {
  const hidden = el('input', {type: 'hidden', name, value});
  const box = el('input', {type: 'text', required, className: 'field date', inputMode: 'numeric', placeholder: 'dd/mm/yyyy', maxLength: 10, autocomplete: 'off', value: value ? dmy(value) : ''});
  const ok = t => /^\d{2}\/\d{2}\/\d{4}$/.test(t) && !isNaN(new Date(t.split('/').reverse().join('-')).getTime());
  const sync = () => { hidden.value = ok(box.value) ? box.value.split('/').reverse().join('-') : ''; box.setCustomValidity(ok(box.value) || (!required && !box.value) ? '' : 'Enter the date as dd/mm/yyyy, for example 31/12/2026'); };
  box.oninput = () => { const d = box.value.replace(/\D/g, '').slice(0, 8); box.value = d.length > 4 ? `${d.slice(0, 2)}/${d.slice(2, 4)}/${d.slice(4)}` : d.length > 2 ? `${d.slice(0, 2)}/${d.slice(2)}` : d; sync(); };
  sync();
  return el('label', {className: 'block'}, label + (required ? ' *' : ''), box, hidden);
};
const input = (name, label, type = 'number', required = true, value = '') => type === 'date' ? dateField(name, label, required, value) :
  el('label', {className: 'block'}, label + (required ? ' *' : ''), eye(el('input', {name, type, required, step: 'any', min: 0, value, className: 'field', inputMode: type === 'number' ? 'decimal' : ''})));
function eye(i) {
  if (i.type !== 'password') return i;
  const b = el('button', {type: 'button', className: 'btn-line', textContent: 'Show'});
  b.onclick = () => { i.type = i.type === 'password' ? 'text' : 'password'; b.textContent = i.type === 'password' ? 'Show' : 'Hide'; };
  return el('span', {className: 'flex gap-2'}, i, b);
}
const LABELS = {enterprise: 'Enterprise', morning: 'Morning', evening: 'Evening', night: 'Night', day: 'Day', cash: 'Cash', bank: 'Bank', digital: 'Digital', safe: 'Safe', easypaisa: 'Easypaisa', present: 'Present', late: 'Late', half_day: 'Half day', leave: 'Leave', absent: 'Absent', basic: 'Basic', growth: 'Growth', pro: 'Pro', trial: 'Trial', transfer: 'Transfer', 'shift cash': 'Shift cash', 'counter sale': 'Counter sale', 'office expense': 'Office expense', 'carriage and tip': 'Carriage and tip', udhaar: 'Udhaar', recovery: 'Recovery', 'customer recovery': 'Customer recovery', 'supplier payment': 'Supplier payment', 'opening balance': 'Opening balance', 'counter udhaar': 'Counter udhaar', 'sale return': 'Sale return', reversal: 'Reversal', pending: 'Pending', approved: 'Approved', rejected: 'Rejected'};
const nice = v => LABELS[v] || v;
function fail(f, message) {
  let p = f.querySelector('.formerr');
  if (!p) { p = el('p', {className: 'formerr', role: 'alert'}); f.append(p); }
  p.textContent = message.charAt(0).toUpperCase() + message.slice(1);
}
function nozzleTable() {
  return table('Nozzles', ['Name', 'Product', 'Rate', 'Meter reading', 'Edit'], data.nozzles.map(z => {
    const box = el('input', {className: 'field', value: z.name, ariaLabel: 'Nozzle name'});
    const save = el('button', {className: 'btn-line', type: 'button', textContent: 'Save name', onclick: async () => {
      try { await manage({action: 'editnozzle', party: z.id, name: box.value.trim()}); await refresh(); show('Saved'); } catch (e) { show(e.message, true); }
    }});
    return [box, z.product, rs(z.price), (z.reading / 1000).toLocaleString('en-PK'), save];
  }));
}
const select = (name, label, rows, value = '', required = true) => {
  const s = el('select', {name, required, className: 'field'}, el('option', {value: '', textContent: 'Choose'}), ...rows.map(r => el('option', {value: r.id, textContent: nice(r.name)})));
  s.value = value;
  return el('label', {className: 'block'}, label, s);
};
function form(title, fields, save, press = 'Save') {
  const button = el('button', {className: 'btn', textContent: press});
  const f = el('form', {className: 'card'}, el('h3', {className: 'font-bold', textContent: title}), ...fields, button);
  f.onsubmit = async e => {
    e.preventDefault();
    if (me.readonly) { show(readonlyNote(), true); return; } // 46. nothing can be saved while read-only: say so, do not call the server
    button.disabled = true; button.classList.add('busy'); f.querySelector('.formerr')?.remove();
    let note;
    try { note = await save(Object.fromEntries(new FormData(f)), f); } // the server acknowledged the save
    catch (err) { fail(f, err.message); button.disabled = false; button.classList.remove('busy'); return; }
    if (note?.queued) { render(); show('Phone mein save ho gayi. Abhi server par NAHI gayi.'); return; }
    // 46. One refresh (the business list and the screen arrive in the same parallel round, see refresh()).
    const updated = await refreshAfterSave(typeof note === 'string' ? note : 'Saved');
    if (updated && f.isConnected) { button.disabled = false; button.classList.remove('busy'); } // not updated: the filled form stays locked, so it cannot be sent twice
  };
  return f;
}
// Only the three newest cards are shown until asked. Nothing is redrawn, so the scroll stays.
let allShifts = false;
function recent(card) {
  const rows = [...card.querySelectorAll('.shift-card')];
  if (rows.length <= 3) return card;
  const btn = el('button', {type: 'button', className: 'btn-line show-more'});
  const draw = () => { rows.forEach((r, i) => { r.hidden = !allShifts && i >= 3; }); btn.textContent = allShifts ? 'Show less ▴' : `Show all ${rows.length} ▾`; btn.ariaExpanded = allShifts; };
  btn.onclick = () => { allShifts = !allShifts; draw(); };
  draw(); card.append(btn);
  return card;
}
const list = (title, rows) => el('div', {className: 'card'}, el('h3', {className: 'font-bold', textContent: title}),
  ...(rows.length ? rows : [emptyState()]).map(t => typeof t === 'string' ? el('p', {textContent: t}) : t));
// Empty tables get an icon, a clear line and, where useful, a button.
const emptyState = (text = 'Nothing here yet', btn) => el('div', {className: 'empty'}, icon('Empty'), el('p', {textContent: text}), ...(btn ? [btn] : []));
const vr = v => el('span', {className: v < 0 ? 'short' : '', textContent: rs(v)}); // a variance cell, short in red
const byName = v => v && v.includes('@') ? 'Owner' : v; // never show a login email as a person
const stats = pairs => {
  const detail = el('div');
  const card = ([k, v, rows]) => ro(el(rows ? 'button' : 'div', {className: 'card text-left' + (/loss|short/i.test(k) || /^\s*[-−]/.test(String(v)) ? ' bad' : ''), ...(rows ? {type: 'button', 'aria-label': `${nice(k)}: show the rows`, onclick: () => { detail.replaceChildren(table(k, ...rows())); detail.scrollIntoView({block: 'nearest'}); }} : {})},
    el('p', {textContent: nice(k)}), el('p', {className: 'text-xl font-bold break-words', textContent: v}), ...(rows ? [el('small', {className: 'drill', textContent: 'Show rows'})] : [])));
  return el('div', {className: 'space-y-3'}, el('div', {className: 'kpis grid grid-cols-2 lg:grid-cols-4 gap-3'}, ...pairs.filter(c => !(unit?.kind === 'lube' && String(c[0]).startsWith('Sales, last'))).map(card)), detail);
};
const perStation = key => () => [['Station', 'Amount'], data.map(u => [`${u.station}: ${KINDS[u.kind][0]}`, rs(u[key])])];
const balances = type => () => [['Name', 'Balance'], of(type).filter(p => p.balance).map(p => [p.name, rs(p.balance)])];
const of = type => data.parties.filter(p => p.type === type);
const shiftRow = s => el('p', {}, `${s.reversed ? '[REVERSED] ' : ''}${when(s.created_at)} ${s.staff}: ${rs(s.sales)}, variance `,
  el('b', {className: s.variance < 0 ? 'short' : s.variance > 0 ? 'over' : '', textContent: rs(s.variance)}),
  `${Math.abs(s.variance) > unit.variance_limit ? ' (check)' : ''}, entered by ${byName(s.entered_by)}`);
function rows(key, label, type) {
  const box = el('div', {className: 'space-y-2'});
  const add = () => box.append(el('div', {className: 'grid grid-cols-2 gap-2 ' + key}, select('', label, of(type), '', false), input('', 'Amount', 'number', false)));
  add();
  return el('div', {}, box, el('button', {type: 'button', className: 'btn-add', textContent: 'Add another ' + label.toLowerCase(), onclick: add}));
}
const entries = (f, key) => [...f.querySelectorAll('.' + key)].map(r => ({party_id: Number(r.querySelector('select').value), amount: n(r.querySelector('input').value, 100)})).filter(e => e.party_id || e.amount);

function staffFields(p = {}) {
  const roles = [{id: 'salesman', name: 'Salesman'}, ...(me.owner ? [{id: 'manager', name: 'Manager'}] : [])];
  return [input('name', 'Name', 'text', true, p.name), input('phone', 'Phone', 'tel', false, p.phone), select('role', 'Role', roles, p.role || 'salesman'),
    input('salary', 'Monthly salary (Rs.)', 'number', true, p.salary ? p.salary / 100 : 0),
    Object.assign(input('pin', p.id ? 'New PIN (leave empty to keep)' : 'PIN, 4 to 6 digits', 'password', !p.id), {inputMode: 'numeric'})];
}
const staffName = id => of('staff').find(x => x.id === id)?.name || 'staff';
const saveStaff = (v, extra) => manage({action: 'staff', name: v.name, phone: v.phone, role: v.role, pin: v.pin, reason: v.reason || '', amount: n(v.salary, 100), ...extra});
// Warn, without blocking, when a staff profile is saved with a zero salary.
const salaryWarn = f => {
  const w = el('p', {className: 'formerr', role: 'status'});
  f.append(w);
  f.oninput = () => { const v = new FormData(f).get('salary'); w.textContent = v !== '' && Number(v) === 0 ? 'Salary is Rs. 0 — only for unpaid or partner staff.' : ''; };
  f.oninput();
};

const day = (back = 0) => new Date(Date.now() - back * 864e5).toLocaleDateString('en-CA', {timeZone: 'Asia/Karachi'});
let range = {from: day(30), to: day()}, report, detail = 'shifts';
const REPORTS = {
  shifts: ['Sales', 'sales', ['Time', 'Salesman', 'Sales', 'Expected', 'Counted', 'Variance', 'Original short', 'Late udhaar', 'Staff receivable', 'Remaining short'],
    r => [r.staff, r.sales, r.expected, r.counted, r.variance, r.original_short, r.late_adjusted, r.receivable_adjusted, r.remaining_short]],
  purchases: ['Purchases', 'total', ['Time', 'Supplier', 'Invoice', 'Quantity', 'Rate', 'Total'], r => [r.supplier, r.invoice, qty(r.qty), r.rate, r.total]],
  expenses: ['Expenses', 'amount', ['Time', 'Head', 'Amount'], r => [r.category, r.amount]],
  pos: ['Counter sales', 'net', ['Time', 'By', 'Discount', 'Total', 'Refunded', 'Net'], r => [r.actor, r.discount, r.total, r.refunded, r.net]],
  customer: ['Customer khata change', 'amount', ['Time', 'Customer', 'Entry', 'Amount'], r => [r.name, r.note, r.amount]],
  supplier: ['Supplier khata change', 'amount', ['Time', 'Supplier', 'Entry', 'Amount'], r => [r.name, r.note, r.amount]],
  money: ['Money movement', 'amount', ['Time', 'Account', 'Entry', 'Amount'], r => [r.account, r.note, r.amount]],
};
const more = (label, content) => el('details', {}, el('summary', {className: 'btn-line inline-block cursor-pointer', textContent: label}), content);
const theme = () => { try { localStorage.setItem('light', document.documentElement.classList.toggle('light') ? '1' : ''); } catch {} };
const ICONS = {Contacts: 'M4 4h16v16H4zM4 6l8 7 8-7', Dashboard: 'M3 11l9-8 9 8v10H3z', 'Owner dashboard': 'M3 3h8v8H3zM13 3h8v8h-8zM3 13h8v8H3zM13 13h8v8h-8z', Approvals: 'M4 12l5 5L20 6', 'Rate change': 'M4 17l6-6 4 4 6-8M14 7h6v6', Accounts: 'M3 6h18v12H3zM3 10h18', Customers: 'M12 4a4 4 0 100 8 4 4 0 000-8zM4 21c0-6 16-6 16 0', 'Shift Wizard': 'M12 3v18M3 12h18', 'My record': 'M6 3h12v18H6zM9 8h6M9 12h6', Settings: 'M4 7h16M4 17h16M9 4v6M15 14v6', More: 'M5 12h.01M12 12h.01M19 12h.01', Empty: 'M3 5h18v14H3zM3 5l3-3h12l3 3M8 10h8', Subscription: 'M12 3l3 6 6 1-4 4 1 7-6-3-6 3 1-7-4-4 6-1z', Stock: 'M12 3c4 5 6 8 6 11a6 6 0 01-12 0c0-3 2-6 6-11z', Purchases: 'M3 4h2l3 11h10l3-8H6M9 20h.01M17 20h.01', History: 'M12 8v5l3 2M12 3a9 9 0 100 18 9 9 0 000-18z', Reports: 'M5 20V10M12 20V4M19 20v-7', Operations: 'M14 6a4 4 0 005 5l-9 9-4-4 9-9z', POS: 'M4 5h16v14H4zM4 10h16', Suppliers: 'M3 7h11v9H3zM14 10h4l3 3v3h-7M7 19h.01M17 19h.01', Staff: 'M9 5a3 3 0 100 6 3 3 0 000-6zM3 20c0-6 12-6 12 0M17 6a3 3 0 010 5M18 15c2 1 3 2 3 5'};
const GROUPS = [['Daily work', ['Owner dashboard', 'Dashboard', 'Shift Wizard', 'POS', 'Approvals', 'My record']], ['Money and stock', ['Accounts', 'Stock', 'Rate change', 'Purchases']], ['People', ['Customers', 'Suppliers', 'Staff', 'Contacts']], ['Records and setup', ['History', 'Reports', 'Operations', 'Subscription', 'Settings']]];
ICONS['Licence Manager'] = 'M12 3l8 4v5c0 5-3 8-8 9-5-1-8-4-8-9V7z';
GROUPS.push(['Admin', ['Licence Manager']]);
const navList = pick => GROUPS.flatMap(([title, list]) => { const mine = list.filter(p => names().includes(p)); return mine.length ? [el('p', {className: 'group', textContent: title}), ...mine.map(p => el('button', {type: 'button', className: 'navitem', ariaCurrent: p === page ? 'page' : null, onclick: () => pick(p)}, icon(p), el('span', {textContent: p + (p === 'Approvals' && waiting() ? ` (${waiting()})` : '')})))] : []; });
function openMenu() {
  const d = el('dialog', {className: 'modal drawer'});
  d.append(el('div', {className: 'drawer-brand'}, el('img', {src: '/img/icon-192.png?v=48.1', alt: '', width: 40, height: 40}), el('b', {textContent: BRAND}), el('small', {textContent: me.owner ? 'Owner' : nice(me.role)})),
    ...navList(p => { d.close(); go(p); }), el('hr', {className: 'my-3 opacity-30'}),
    el('button', {type: 'button', className: 'navitem drawer-theme', textContent: 'Theme'}, icon('Settings')), el('button', {type: 'button', className: 'navitem', textContent: 'Sign out', onclick: () => $('#out').click()}));
  d.querySelector('.drawer-theme').onclick = theme;
  d.onclose = () => d.remove(); d.onclick = e => { if (e.target === d && e.offsetX > d.clientWidth) d.close(); };
  document.body.append(d); d.showModal();
}
// Today's figures from the loaded shifts (Pakistan date), plus POS sales for Lube.
function hero() {
  const day = d => new Date(d).toLocaleDateString('en-CA', {timeZone: 'Asia/Karachi'}), today = day(Date.now());
  const list = data.shifts.filter(s => !s.reversed && day(s.created_at) === today), net = sum(list, 'variance');
  return el('div', {className: 'card hero'}, el('small', {textContent: `TODAY’S SALE · ${dmy(today)}`}), el('strong', {textContent: rs(sum(list, 'sales') + (unit.kind === 'lube' ? data.pos_today : 0))}),
    el('p', {textContent: list.length ? `${list.length} shift(s) closed · ${net === 0 ? 'balanced' : (net < 0 ? 'short ' : 'excess ') + rs(Math.abs(net))}` : 'No shift closed yet today'}),
    el('div', {className: 'chips'}, ...data.items.map(i => el('span', {textContent: i.name}, el('b', {textContent: rs(i.price) + '/' + KINDS[unit.kind][1]})))));
}
// Fourteen daily totals as inline SVG: one bar per day, today highlighted, variance in the tooltip.
// 46. The picture is drawn at the real width of the card (one unit = one pixel), so the labels
// stay at a readable 12 px on a 320 px phone; before, a 340-unit picture was squeezed to ~0.75.
function chart() {
  const d = data.daily || [];
  if (!d.length) return el('p', {textContent: 'Sales appear here after the first saved shift or counter sale.'});
  const card = el('div', {className: 'card'}, el('h3', {className: 'font-bold', textContent: 'Sales, last 14 days (Pakistan days, PKT)'}));
  const box = el('div', {className: 'chart'});
  card.append(box);
  const draw = () => {
    const W = Math.max(250, Math.min(760, Math.round(box.clientWidth || 300))), H = 190, top = Math.max(1, ...d.map(x => x.sales)), base = H - 28, plot = H - 52;
    const ns = 'http://www.w3.org/2000/svg', svg = document.createElementNS(ns, 'svg');
    for (const [k, v] of Object.entries({viewBox: `0 0 ${W} ${H}`, width: W, height: H, role: 'img', 'aria-label': `Sales of the last 14 days, ${rs(d.reduce((t, x) => t + x.sales, 0))} in total`})) svg.setAttribute(k, v);
    const put = (tag, attrs, ...kids) => { const e = document.createElementNS(ns, tag); for (const [k, v] of Object.entries(attrs)) e.setAttribute(k, v); e.append(...kids); svg.append(e); return e; };
    const short = v => v >= 1e7 ? (v / 1e7).toFixed(v % 1e7 ? 1 : 0) + 'M' : v >= 1e5 ? (v / 1e5).toFixed(v % 1e5 ? 1 : 0) + 'k' : Math.round(v).toLocaleString('en-PK');
    const ticks = [[top, base - plot], [top / 2, base - plot / 2], [0, base]].map(([v, y]) => ['Rs. ' + short(v / 100), y]);
    const axis = Math.max(...ticks.map(([t]) => t.length)) * 6.4 + 10; // the left margin is as wide as the longest label
    d.forEach((x, i) => {
      const h = Math.max(x.sales > 0 ? 2 : 0, Math.round(plot * x.sales / top)), left = axis + i * (W - axis) / d.length, w = (W - axis) / d.length;
      const tip = put('title', {}, `${dmy(x.day)}: sale ${rs(x.sales)}${x.variance ? `, variance ${rs(x.variance)}` : ''}`);
      if (h) put('rect', {x: left + 2, y: base - h, width: Math.max(2, w - 4), height: h, rx: 3, fill: x.day === day() ? 'var(--o1)' : 'rgba(100,116,139,.55)'}, tip);
      else put('line', {x1: left + 3, x2: left + w - 3, y1: base - 1, y2: base - 1, stroke: 'rgba(148,163,184,.45)', 'stroke-width': 2}, tip); // a day without sales: a faint tick
      put('text', {x: left + w / 2, y: H - 10, 'text-anchor': 'middle', 'font-size': 12, fill: x.day === day() ? 'var(--o1)' : 'rgba(148,163,184,1)', 'font-weight': x.day === day() ? 700 : 400}, x.day.slice(8));
    });
    ticks.forEach(([t, y]) => put('text', {x: axis - 6, y: y + 4, 'text-anchor': 'end', 'font-size': 12, fill: 'rgba(148,163,184,1)'}, t));
    put('line', {x1: axis, x2: W, y1: base, y2: base, stroke: 'rgba(148,163,184,.5)', 'stroke-width': 1});
    box.replaceChildren(svg);
  };
  if (typeof ResizeObserver === 'function') { const ro = new ResizeObserver(() => draw()); ro.observe(box); } else draw();
  return card;
}
function icon(name) {
  const ns = 'http://www.w3.org/2000/svg', svg = document.createElementNS(ns, 'svg'), path = document.createElementNS(ns, 'path');
  for (const [k, v] of Object.entries({viewBox: '0 0 24 24', width: 22, height: 22, fill: 'none', stroke: 'currentColor', 'stroke-width': 2, 'stroke-linecap': 'round'})) svg.setAttribute(k, v);
  path.setAttribute('d', ICONS[name]); svg.append(path); return svg;
}
const waiting = () => me.role === 'salesman' ? 0 : me.pending[unit?.id] || 0;
function bottomNav() {
  const all = names(), main = (me.role === 'salesman' ? ['Shift Wizard', 'My record', 'Settings'] : ['Dashboard', 'Approvals', 'Accounts', 'Customers']).filter(p => all.includes(p));
  const item = (p, onclick) => el('button', {className: p === page ? 'active' : '', onclick}, icon(p), el('span', {textContent: p === 'My record' ? 'Record' : p === 'Shift Wizard' ? 'Shift' : p}), ...(p === 'Approvals' && waiting() ? [el('i', {className: 'badge', textContent: waiting()})] : []));
  const rest = all.filter(p => !main.includes(p));
  $('#bottom').replaceChildren(...main.map(p => item(p, () => go(p))), ...(rest.length ? [item('More', openMenu)] : []));
}
let onDate = '', attDay = day();
const shiftTable = (title, shifts, empty, action) => table(title, ['Date', 'Salesman', 'Entered by', 'Sales', 'Variance', 'Status'], shifts.map(x => [when(x.created_at), x.staff, byName(x.entered_by), rs(x.sales), vr(x.variance), pill(x.reversed ? 'reversed' : 'approved')]), empty, action);
const pkDay = d => new Date(d).toLocaleDateString('en-CA', {timeZone: 'Asia/Karachi'});
const pages = {
  Reports: () => {
    const [title, , heads, cells] = REPORTS[detail];
    const showHeads = detail === 'purchases' ? heads.map(h => h === 'Quantity' ? `Quantity (${KINDS[unit.kind][1]})` : h) : heads;
    const rows = report[detail].map(r => [when(r.created_at), ...cells(r).map(v => typeof v === 'number' ? v / 100 : v)]);
    const pick = ro(el('form', {className: 'card grid grid-cols-2 gap-2'}, input('from', 'From', 'date', true, range.from), input('to', 'To', 'date', true, range.to), el('button', {className: 'btn col-span-2', textContent: 'Show'})));
    pick.onsubmit = e => { e.preventDefault(); range = Object.fromEntries(new FormData(pick)); refresh().catch(x => show(x.message, true)); };
    // Profit and loss for the range, from the server's pl block; expenses split by head client-side.
    const pl = report.pl || {}, net = (pl.margin || 0) - (pl.expenses || 0), spend = {};
    for (const e of report.expenses) { const h = (e.category.split(':')[0] || '').trim() || 'other'; spend[h] = (spend[h] || 0) + e.amount; }
    return [pick,
      stats([['Gross margin' + (pl.uncosted ? ' · some sales have no cost set' : ''), rs(pl.margin || 0), () => [['Product', 'Margin'], (report.products || []).map(p => [p.name, rs(p.margin)])]],
        [net >= 0 ? 'Net profit' : 'Net loss', rs(Math.abs(net)), () => [['Part', 'Amount'], [['Gross margin', rs(pl.margin || 0)], ['Expenses', rs(-pl.expenses || 0)]]]],
        ['Expenses', rs(pl.expenses || 0), () => [['Head', 'Amount'], Object.entries(spend).sort((a, b) => b[1] - a[1]).map(([h, a]) => [h, rs(a)])]],
        ['Sales without cost', String(pl.uncosted || 0)]]),
      el('div', {className: 'grid grid-cols-2 lg:grid-cols-3 gap-3'}, ...Object.entries(REPORTS).map(([k, [label, key]]) =>
        el('button', {className: 'card text-left' + (k === detail ? ' ring-2 ring-white' : ''), onclick: () => { detail = k; render(); }}, el('p', {textContent: label}), el('p', {className: 'font-bold break-words', textContent: rs(sum(report[k], key))})))),
      table(title, showHeads, report[detail].map(r => [when(r.created_at), ...cells(r).map(c => typeof c === 'number' ? (c < 0 ? vr(c) : rs(c)) : c)]), `No ${title.toLowerCase()} in this range`,
        ro(el('button', {className: 'btn-line', textContent: 'Download CSV', onclick: () => saveCsv(`${detail}_${range.from}_${range.to}.csv`, heads, rows)}))),
      ...(detail === 'purchases' ? [supplierMatch()] : []),
      table('Products', ['Product', `Quantity (${KINDS[unit.kind][1]})`, 'Sales', 'Margin'], (report.products || []).map(p => [p.name, qty(p.qty), rs(p.sales), rs(p.margin)]), 'No products sold in this range',
        ro(el('button', {className: 'btn-line', textContent: 'Export products CSV', onclick: () => saveCsv(`products_${range.from}_${range.to}.csv`, ['Product', 'Quantity', 'Sales', 'Margin'], (report.products || []).map(p => [p.name, p.qty / 1000, p.sales / 100, p.margin / 100]))}))),
      audit(), credit()];
  },
  'Owner dashboard': () => [stats([['Sales today', rs(sum(data, 'sales')), perStation('sales')], ['Variance today', rs(sum(data, 'variance')), perStation('variance')], ['Customers owe', rs(sum(data, 'receivable')), perStation('receivable')], [sum(data, 'payable') < 0 ? 'Supplier advance' : 'Owed to suppliers', rs(Math.abs(sum(data, 'payable'))), perStation('payable')]]),
    table('Stations today', ['Business', 'Sales', 'Variance', 'Pending', 'Udhaar', 'Payable'], data.map(u => [`${u.station}: ${KINDS[u.kind][0]}`, rs(u.sales), rs(u.variance), String(u.flagged), rs(u.receivable), u.payable < 0 ? `Advance ${rs(-u.payable)}` : rs(u.payable)])),
    more('+ New station', form('Add station', [input('name', 'Station name (one site, however many fuel, CNG or lube businesses it has)', 'text')], async v => { await manage({action: 'station', name: v.name}); }, 'Add station'))],
  'Rate change': () => [rateCard(), oilCard()],
  Dashboard: () => [hero(), chart(),
    ...(data.items.some(i => i.stock != null && i.reorder > 0 && i.stock <= i.reorder) ? [list('Low stock', data.items.filter(i => i.stock != null && i.reorder > 0 && i.stock <= i.reorder).map(i => `${i.name}: ${qty(i.stock)} ${KINDS[unit.kind][1]} left, reorder at ${qty(i.reorder)}`))] : []),
    stats([['Sales, last 100 shifts', rs(sum(data.shifts.filter(s => !s.reversed), 'sales')), () => [['Date', 'Salesman', 'Sales'], data.shifts.filter(s => !s.reversed).map(s => [when(s.created_at), s.staff, rs(s.sales)])]], ['Customers owe', rs(sum(of('customer'), 'balance')), balances('customer')], [sum(of('supplier'), 'balance') < 0 ? 'Supplier advance' : 'Owed to suppliers', rs(Math.abs(sum(of('supplier'), 'balance'))), balances('supplier')], ['Staff', String(of('staff').length), () => [['Name'], of('staff').map(p => [p.name])]],
      ...(unit.kind === 'lube' ? [['POS sales today', rs(data.pos_today), () => [['Time', 'By', 'Net'], (ops.sales || []).filter(s => pkDay(s.created_at) === day()).map(s => [when(s.created_at), byName(s.actor), rs(s.total - s.refunded)])]]] : [])]),
    shiftTable('Recent shifts', data.shifts.slice(0, 20), 'No shifts saved yet',
      data.shifts.length ? null : ro(el('button', {className: 'btn', textContent: 'Open Shift Wizard', onclick: () => go('Shift Wizard')}))),
    ro(el('button', {className: 'btn', textContent: 'Download shifts (CSV)', onclick: csv}))],
  'Shift Wizard': () => {
    const lube = unit.kind === 'lube', u = KINDS[unit.kind][1], salesman = me.role === 'salesman';
    // 14. Nothing to fill until the business has products (and nozzles): say so instead of showing an empty form.
    if (!lube && (!data.items.length || !data.nozzles.length)) {
      return [emptyState(data.items.length ? `No nozzle yet. Add a nozzle on a product in Settings before recording a ${unit.kind === 'cng' ? 'CNG' : 'fuel'} shift.` : `No product yet. Add the ${unit.kind === 'cng' ? 'CNG' : 'fuel'} product and its rate in Settings before recording a shift.`,
        salesman ? null : el('button', {className: 'btn', textContent: 'Open Settings', onclick: () => go('Settings')})),
        ...(salesman ? [el('p', {textContent: 'Ask your manager to complete the setup; then this screen shows the shift form.'})] : [])];
    }
    const reads = lube ? [el('p', {textContent: 'Record product sales in POS. Do not include POS cash in counted cash here.'})]
      : data.nozzles.flatMap(z => [input('c' + z.id, `${z.name} closing (${u}, opening ${qty(z.reading)}, ${rs(z.price)}/${u})`), input('t' + z.id, `${z.name} test (${u})`, 'number', false), ...((rates.changes || []).some(c => c.status === 'approved' && c.nozzles.some(x => x.nozzle_id === z.id && !x.used)) ? [input('n' + z.id, `${z.name} test, naye rate ke baad`, 'number', false)] : [])]);
    const who = salesman ? me.staff : '';
    const prev = data.shifts.find(s => !s.reversed);
    const head = t => el('h3', {className: 'font-bold pt-2', textContent: t});
    const sticky = el('div', {className: 'sticky-sum', role: 'status'});
    const press = salesman ? 'Send for approval' : 'Save and post';
    // Nozzle lines split at approved rate change readings, exactly as the server will post them.
    const split = l => { const cuts = (rates.changes || []).filter(c => c.status === 'approved').flatMap(c => c.nozzles.filter(z => z.nozzle_id === l.id && !z.used && z.reading != null).map(z => ({id: c.id, at: z.reading, old: c.old_price, now: c.new_price}))).sort((a, b) => a.at - b.at);
      let part = {opening: l.opening, closing: l.closing, test: l.test, price: l.price}; const out = [];
      cuts.sort((a, b) => a.at - b.at || a.id - b.id); // same order as the server
      for (const c of cuts) { const at = Math.min(Math.max(c.at, part.opening), l.closing); const test = Math.max(0, Math.min(part.test, at - part.opening)); out.push({...part, closing: at, test, price: c.old}); part = {...part, opening: at, test: part.test - test, price: c.now}; }
      part.test += l.testNew; return [...out, part]; };
    let live; // the figures behind the live preview, reused by the review popup
    const colleagues = data.colleagues || [];
    const incoming = (data.handovers || []).map(h => {
      const amount = input('got' + h.id, 'Amount received (Rs.)', 'number', false), box = amount.querySelector('input'), diff = el('p', {role: 'status'});
      const set = v => { box.value = v; box.dispatchEvent(new Event('input', {bubbles: true})); };
      const node = el('div', {className: 'card space-y-2 handover-in'},
        el('p', {}, el('b', {textContent: `Transfer #${h.id} from ${h.sender}: claimed ${rs(h.amount)}`})), el('p', {textContent: `Sent ${when(h.created_at)} · Pending`}), amount,
        el('div', {className: 'grid gap-2'}, el('button', {type: 'button', className: 'btn-line', textContent: 'Confirm receipt: full amount', onclick: () => set(h.amount / 100)}),
          el('button', {type: 'button', className: 'btn-warn', textContent: 'Report missing: nothing received', onclick: () => set(0)})), diff);
      return {h, node, box, diff};
    });
    const given = [input('ho_amount', 'Cash handed to next salesman (Rs.)', 'number', false), select('ho_to', 'Receiving salesman', colleagues, '', false)];
    const cashMoves = v => {
      const mine = incoming.filter(x => x.h.to_staff === Number(v.staff));
      const out = {receipts: mine.filter(x => x.box.value !== '').map(x => ({move_id: x.h.id, received: n(x.box.value, 100)}))};
      if (n(v.ho_amount, 100) > 0 && Number(v.ho_to)) out.moves = [{client_id: 'ho-' + saleId, type: 'handover', amount: n(v.ho_amount, 100), to_staff: Number(v.ho_to)}];
      return {...out, mine};
    };
    const shift = form('Shift entry', [head('1. Meters'), select('staff', 'Salesman running this shift', of('staff').filter(p => p.active), who), ...reads, head('2. Cash'),
      input('float', 'Opening cash', 'number', false), input('bank', 'Bank amount (Rs.)', 'number', false), select('bank_id', 'Which bank account', accountsOf('bank'), '', false),
      input('digital', 'Digital and card (Rs.)', 'number', false), select('digital_id', 'Which digital account (JazzCash, Easypaisa, app)', accountsOf('digital'), '', false), input('expense', 'Cash expenses (Rs.)', 'number', false), input('note', 'Expense description, required with an expense', 'text', false), select('head', 'Expense category', ['tea and food', 'electricity', 'repair', 'transport', 'cleaning', 'other'].map(x => ({id: x, name: x})), '', false),
      head('3. Udhaar and recovery'), rows('u', 'Udhaar customer', 'customer'), rows('r', 'Recovery customer', 'customer'), rows('s', 'Supplier payment', 'supplier'),
      ...(colleagues.length ? [head('Cash handover'), ...incoming.map(x => x.node), ...given] : []), head('4. Count and review'), input('counted', 'Counted cash (Rs.)'),
      select('shift_type', 'Shift', ['morning', 'evening', 'night'].map(x => ({id: x, name: x})), 'morning'), input('date', 'Shift date', 'date', true, day()), input('reason', 'Reason, only for an old date', 'text', false)], async (v, f) => {
      const sold = lube ? 0 : data.nozzles.reduce((t, z) => t + n(v['c' + z.id], 1000) - z.reading - n(v['t' + z.id], 1000), 0);
      if (!await ask('Review shift', [`${dmy(v.date)}, ${nice(v.shift_type)} shift`, `Sold: ${qty(sold)} ${u}`], {label: press, rows: (shift.oninput(), hisab(live))})) throw Error('Not submitted. Check the entries.');
      if (queued().some(q => q.body.unit === unit.id)) throw Error('Pehle wali pending shift bhejein ya radd karein, phir nayi shift save karein.');
      const body = {note: v.note, head: v.head, id: saleId, unit: unit.id, shift_type: v.shift_type, date: v.date, reason: v.reason, staff_id: Number(v.staff),
        lines: lube ? [] : data.nozzles.map(z => ({nozzle_id: z.id, opening: z.reading, closing: n(v['c' + z.id], 1000), test: n(v['t' + z.id], 1000), test_new: n(v['n' + z.id], 1000)})),
        items: [],
        float: n(v.float, 100), bank: n(v.bank, 100), bank_id: Number(v.bank_id || 0), digital_id: Number(v.digital_id || 0), digital: n(v.digital, 100), expense: n(v.expense, 100), counted: n(v.counted, 100),
        credits: entries(f, 'u'), recoveries: entries(f, 'r'), payments: entries(f, 's')};
      const {mine, ...handover} = cashMoves(v);
      Object.assign(body, handover);
      let r;
      try { r = await api('shifts', body); }
      catch (e) {
        if (!e.net && !(e.status >= 500)) throw e;
        const t = totals(live);
        keep([...queued(), {body, rates: body.lines.map(l => `${l.nozzle_id}:${data.nozzles.find(z => z.id === l.nozzle_id).price}`).join(','), at: Date.now(), sale: t.sale, counted: body.counted, staff: of('staff').find(p => p.id === body.staff_id)?.name || me.name}]);
        saleId = crypto.randomUUID();
        return {queued: true};
      }
      saleId = crypto.randomUUID();
      return r.pending ? 'Sent to the manager for approval' : `Settled. Sales ${rs(r.sales)}, variance ${rs(r.variance)}`;
    }, press);
    shift.querySelector('button.btn').before(sticky);
    shift.oninput = () => {
      const v = Object.fromEntries(new FormData(shift));
      const i = {lines: lube ? [] : data.nozzles.flatMap(z => split({id: z.id, opening: z.reading, closing: v['c' + z.id] ? n(v['c' + z.id], 1000) : z.reading, test: n(v['t' + z.id], 1000), testNew: n(v['n' + z.id], 1000), price: z.price})),
        float: n(v.float, 100), bank: n(v.bank, 100), digital: n(v.digital, 100), expense: n(v.expense, 100), counted: n(v.counted, 100), credits: entries(shift, 'u'), recoveries: entries(shift, 'r'), payments: entries(shift, 's')};
      const {mine, ...handover} = cashMoves(v);
      Object.assign(i, handover);
      for (const x of incoming) {
        x.node.hidden = !mine.includes(x);
        x.diff.textContent = x.box.value === '' ? '' : `Received ${rs(n(x.box.value, 100))} · Disputed ${rs(Math.max(x.h.amount - n(x.box.value, 100), 0))}`;
      }
      // 1. A closing below the opening, or a test above what was sold, can never be saved.
      const bad = lube ? [] : data.nozzles.flatMap(z => { const c = n(v['c' + z.id], 1000), t = n(v['t' + z.id], 1000); return c < z.reading ? [`${z.name}: closing ${qty(c)} ${u} is below the opening ${qty(z.reading)} ${u}`] : t > c - z.reading ? [`${z.name}: test ${qty(t)} ${u} is more than the ${qty(c - z.reading)} ${u} sold`] : []; });
      for (const [k, label] of [['bank', 'bank'], ['digital', 'digital']]) if (n(v[k], 100) > 0 && !v[k + '_id']) bad.push(accountsOf(k).length ? `Choose which ${label} account received the money` : `Ask the owner to add a ${label} account under Accounts first`);
      // A future or too old shift date is warned here; the server refuses it as well.
      const late = !v.date ? 'Enter the shift date as dd/mm/yyyy' : v.date > day() ? `Shift date ${dmy(v.date)} is in the future: choose today or an earlier day` : v.date < day(31) ? 'Shift date is older than 31 days' : '';
      if (late) bad.unshift(late);
      for (const x of mine) if (x.box.value === '') bad.push(`Enter the amount received for transfer #${x.h.id}`); else if (n(x.box.value, 100) > x.h.amount) bad.push(`Transfer #${x.h.id}: received is more than claimed`);
      if (n(v.ho_amount, 100) > 0 && !Number(v.ho_to)) bad.push('Choose who received the handover');
      if (Number(v.ho_to) && Number(v.ho_to) === Number(v.staff)) bad.push('Choose another person to receive the handover');
      // Rows with an amount but no name are not counted anywhere; say so.
      const unnamed = ['u', 'r', 's'].reduce((t, k) => t + [...shift.querySelectorAll('.' + k)].filter(row => n(row.querySelector('input').value, 100) > 0 && !Number(row.querySelector('select').value)).length, 0);
      live = {...i, bank_id: Number(v.bank_id || 0), digital_id: Number(v.digital_id || 0)};
      const t = totals(i), tone = t.variance === 0 ? 'good' : t.variance < 0 ? 'short' : 'over';
      shift.querySelector('button.btn').disabled = !v.staff || !!bad.length; // no salesman, or a wrong reading: Save stays off, reason below
      sticky.replaceChildren(el('span', {textContent: `${qty(litres(i))} ${u} · Sale ${rs(t.sale)} · Expected ${rs(t.expected)}`}),
        el('b', {className: v.counted && v.staff && !bad.length ? tone : '', textContent: !v.staff && !late ? 'Choose the salesman running this shift, then fill the rest' : bad.length ? bad[0] : v.counted ? `Counted ${rs(i.counted)} · ${t.variance === 0 ? 'Balanced' : t.variance < 0 ? 'Short' : 'Excess'} ${rs(Math.abs(t.variance))}` : 'Count cash to see variance'}),
        ...(unnamed ? [el('small', {className: 'short', textContent: `${unnamed} row(s) have an amount without a name: not counted, choose the name or clear it`})] : []));
    };
    shift.oninput();
    return [...(prev && !salesman ? [list('Last counted cash', [rs(prev.counted)])] : []),
      ...(data.accounts?.length ? [] : [el('p', {className: 'card', textContent: me.owner ? 'No bank or digital account yet. Add one under Accounts before recording bank or digital money.' : 'No bank or digital account yet. Ask the owner to add one before recording bank or digital money.'})]), shift];
  },
  Subscription: () => {
    const o = billing.org;
    const decide = (id, approve) => async () => { try { await api('account', {action: 'decide', id, approve}); await refresh(); show('Saved'); } catch (e) { show(e.message, true); } };
    // 46. The licence state in plain words: what today means for the business and what to do next.
    const end = new Date(o.expires_at).toLocaleDateString('en-GB', {timeZone: 'Asia/Karachi'}), left = Math.ceil((new Date(o.expires_at) - Date.now()) / 864e5);
    const state = o.suspended ? ['This business is suspended: view only until the platform owner lifts the suspension. Call 0316-8432329.']
      : o.expired ? [`The ${nice(o.plan)} licence ended on ${end}: view only. Nothing can be saved until a payment is approved.`, 'To continue: pay by Easypaisa or bank, then send the transaction ID below. The licence opens as soon as it is approved.']
      : o.plan === 'trial' ? [`Free trial: ${left} day${left === 1 ? '' : 's'} left, ending on ${end}. No card needed.`, `On ${end} the business becomes view only. Pay before that date and the licence continues without a break: send the transaction ID below.`]
      : [`The ${nice(o.plan)} licence is valid until ${end} (${left} day${left === 1 ? '' : 's'} left).`, `Renew before ${end}: pay by Easypaisa or bank and send the transaction ID below. After the expiry date the business is view only until the payment is approved.`];
    return [stats([['Plan', nice(o.plan)], ['Stations (one site with Fuel, CNG and Lube is one station)', `${o.stations} of ${o.station_limit}`], [o.suspended ? 'Suspended' : o.expired ? 'Expired' : 'Valid until', o.suspended ? 'view only' : end]]),
      list('What this means today', state),
      list('Monthly plans', [...PLANS.map(([id, name, price, n]) => `${name}: ${n} station${n > 1 ? 's' : ''}, Rs. ${price.toLocaleString('en-PK')} per month`),
        'One site counts as one station even when it has Fuel, CNG and Lube businesses.', 'Pay by Easypaisa or bank, then send the transaction ID below. Enterprise: custom price, call 0316-8432329']),
      form('Payment request', [select('plan', 'Plan', PLANS.map(([id, name]) => ({id, name}))), input('ref', 'Transaction ID', 'text')], async v => { await api('account', {action: 'pay', plan: v.plan, ref: v.ref}); return 'Payment pending approval'; }, 'Send request'),
      list('Payment requests', billing.payments.filter(p => !me.platform).map(p => el('p', {textContent: `${nice(p.plan)}, ${p.txn_ref}, ${nice(p.status)}`})))];
  },
  'Licence Manager': () => {
    if (!me.platform) return [];
    const decide = (id, approve) => async () => { try { await api('account', {action: 'decide', id, approve}); await refresh(); show('Saved'); } catch (e) { show(e.message, true); } };
    return [
      list('Payment requests', billing.payments.map(p => el('div', {}, el('p', {textContent: `${p.name}: ${nice(p.plan)}, ${p.txn_ref}, ${nice(p.status)}`}),
        ...(me.platform && p.status === 'pending' ? [el('button', {className: 'btn mr-2', textContent: 'Approve', onclick: decide(p.id, true)}), el('button', {className: 'btn', textContent: 'Reject', onclick: decide(p.id, false)})] : [])))),
      licences(),
    ];
  },
  Approvals: () => queue.length ? queue.map(s => {
    const i = s.input, name = id => data.parties.find(p => p.id === id)?.name || id;
    const t = totals(i);
    const decide = (approve, back = false) => async () => {
      const answer = await ask(back ? 'Send this shift back?' : approve ? 'Approve this shift?' : 'Reject this shift?', [`${s.staff}, ${i.date || when(s.created_at)}`, `Litres/kg: ${qty(litres(i))}`],
        {label: back ? 'Send back' : approve ? 'Approve shift' : 'Reject shift', tone: back ? 'btn-warn' : approve ? 'btn' : 'btn-bad', reason: !approve, rows: hisab(i)});
      if (!answer) return;
      try { await api('approve', {unit: unit.id, id: s.id, approve, back, note: approve ? '' : answer}); }
      catch (e) { show('Decision not saved: ' + e.message, true); return; }
      try { await loadMe(); await refresh(); show(back ? 'Sent back to salesman' : approve ? 'Shift approved and posted' : 'Shift rejected'); }
      catch (e) { show('Decision saved, but the screen could not refresh. Reload to see it.', true); }
    };
    return list(`${s.staff}, ${when(s.created_at)}`, [pill('pending'), `${nice(i.shift_type) || 'Day'} shift, ${dmy(i.date)} ${i.reason || ''}`, ...i.lines.map(l => `${data.nozzles.find(z => z.id === l.nozzle_id)?.name}: ${qty(l.opening)} to ${qty(l.closing)}, test ${qty(l.test)}, rate ${rs(l.price)}`),
      `Sale ${rs(t.sale)}, expected ${rs(t.expected)}, counted ${rs(i.counted)}, variance ${rs(t.variance)}`,
      `Float ${rs(i.float)}, expense ${rs(i.expense)}`, `Bank ${rs(i.bank || 0)} ${accountName(i.bank_id)}`, `Digital ${rs(i.digital)} ${accountName(i.digital_id)}`,
      ...(i.moves || []).map(m => `Handover given to ${(data.colleagues || []).find(c => c.id === m.to_staff)?.name || m.to_staff}: ${rs(m.amount)}`),
      ...(i.receipts || []).map(x => `Handover #${x.move_id} received: ${rs(x.received)}`),
      ...[['Udhaar', i.credits], ['Recovery', i.recoveries], ['Payment', i.payments]].flatMap(([k, a]) => (a || []).map(e => `${k} ${name(e.party_id)}: ${rs(e.amount)}`)),
      el('div', {className: 'grid grid-cols-2 gap-2'}, el('button', {className: 'btn', textContent: 'Approve', onclick: decide(true)}), el('button', {className: 'btn-bad', textContent: 'Reject', onclick: decide(false)}), el('button', {className: 'btn-warn col-span-2', textContent: 'Send back', onclick: decide(false, true)}))]);
  }) : [list('Pending shifts', [emptyState('No shifts are waiting for approval right now')])],
  Accounts: () => {
    const kinds = ['cash', 'bank', 'digital', 'safe'];
    const title = a => a[0].toUpperCase() + a.slice(1);
    const named = cash.accounts.filter(a => a.active);
    // One value per choice: "bank" is the general balance, "bank:3" a named account.
    const acc = [...kinds.map(a => ({id: a, name: a === 'bank' || a === 'digital' ? `${title(a)} (general)` : title(a)})), ...named.map(a => ({id: `${a.type}:${a.id}`, name: `${a.name} (${title(a.type)})`}))];
    const split = v => { const [k, id] = (v || '').split(':'); return [k, Number(id || 0)]; };
    const label = (kind, id) => id ? cash.accounts.find(a => a.id === id)?.name : kind === 'bank' || kind === 'digital' ? `${title(kind)} (general)` : title(kind);
    const general = k => (cash.balances[k] || 0) - sum(cash.accounts.filter(a => a.type === k), 'balance');
    const post = body => api('money', {id: opId, unit: unit.id, party: 0, from: '', to: '', head: '', reason: '', amount: 0, ...body}).then(() => { opId = crypto.randomUUID(); });
    const act = (title, action, fields) => more(title, form(title, [...fields, input('amount', 'Amount (Rs.)')].map(x => x), async v => {
      const [from, from_id] = split(v.from), [to, to_id] = split(v.to);
      await post({action, party: Number(v.party || 0), from, from_id, to, to_id, head: v.head || '', reason: v.reason || '', amount: n(v.amount, 100)});
    }));
    const who = t => select('party', t, of(t));
    const balanceOf = v => { const [k, id] = split(v); return id ? cash.accounts.find(a => a.id === id)?.balance || 0 : k === 'bank' || k === 'digital' ? general(k) : cash.balances[k] || 0; };
    return [stats(acc.map(a => [a.name, rs(balanceOf(a.id))])),
      act('Transfer between accounts', 'transfer', [select('from', 'From', acc), select('to', 'To', acc), input('reason', 'Reason', 'text')]),
      act('Pay supplier', 'pay', [who('supplier'), select('from', 'Paid from', acc)]),
      act('Receive from customer', 'receive', [who('customer'), select('to', 'Received in', acc)]),
      act('Record an expense paid outside a shift', 'expense', [select('head', 'Category', ['tea and food', 'electricity', 'repair', 'transport', 'cleaning', 'other'].map(x => ({id: x, name: x})), 'other'), select('from', 'Paid from', acc), input('reason', 'Description', 'text')]),
      ...(me.owner ? [act('Customer opening udhaar', 'open_party', [who('customer')]), act('Supplier opening payable', 'open_party', [who('supplier')]),
        act('Account opening balance', 'open_account', [select('to', 'Account', acc)]), act('Udhaar limit (0 = no limit)', 'limit', [who('customer')])] : []),
      table('Udhaar aging', ['Customer', 'Balance', '0-30 days', '31-60 days', '60+ days', 'Udhaar limit (0 = no limit)'], cash.aging.map(a => [a.name, standing(a.balance, 'customer'), rs(Math.max(a.balance - a.over30, 0)), rs(a.over30 - a.over60), rs(a.over60), a.credit_limit ? rs(a.credit_limit) : '-'])),
      ...(me.owner ? [more('Add a bank or digital account', form('Add account', [select('type', 'Kind', [{id: 'bank', name: 'Bank'}, {id: 'digital', name: 'Digital (JazzCash, Easypaisa, bank app)'}]), input('name', 'Account name', 'text')], v => post({action: 'add_account', to: v.type, reason: v.name}))),
        more('Close an empty account', form('Close account', [select('sub', 'Account', named)], v => post({action: 'hide_account', from_id: Number(v.sub)})))] : []),
      table('Balance by account', ['Account', 'Balance'], [...kinds.map(k => [label(k, 0), rs(k === 'bank' || k === 'digital' ? general(k) : cash.balances[k] || 0)]), ...cash.accounts.map(a => [`${a.name}${a.active ? '' : ' (closed)'}`, rs(a.balance)])]),
      ...(() => {
        const left = {}, key = e => `${e.account}:${e.sub_id || 0}`;
        const entries = cash.entries.map(e => {
          const k = key(e);
          if (!(k in left)) left[k] = e.sub_id ? cash.accounts.find(a => a.id === e.sub_id).balance : e.account === 'bank' || e.account === 'digital' ? general(e.account) : cash.balances[e.account] || 0;
          const after = left[k]; left[k] = after - e.amount;
          return {k, cells: [when(e.created_at), label(e.account, e.sub_id), e.note, rs(e.amount), rs(after)]};
        });
        const box = el('div');
        const draw = k => box.replaceChildren(table('Account history', ['Date', 'Account', 'Entry', 'Amount', 'Balance after'], entries.filter(x => !k || x.k === k).map(x => x.cells)));
        const pick = ro(el('select', {className: 'field', ariaLabel: 'Show one account', onchange: e => draw(e.target.value)}, el('option', {value: '', textContent: 'All accounts'}),
          ...[...kinds.map(k => [`${k}:0`, label(k, 0)]), ...cash.accounts.map(a => [`${a.type}:${a.id}`, a.name])].map(([value, textContent]) => el('option', {value, textContent}))));
        draw('');
        return [pick, box];
      })()];
  },
  POS: () => {
    const box = el('div', {className: 'space-y-2'});
    const total = el('p', {className: 'font-bold', role: 'status'});
    const add = () => box.append(el('div', {className: 'grid grid-cols-2 gap-2 pos'}, select('', 'Product', data.items, '', false), input('', 'Quantity', 'number', false), el('small', {className: 'col-span-2', role: 'status'})));
    add();
    const paid = select('account', 'Paid into', [...['cash', 'digital', 'bank'].map(x => ({id: x, name: x === 'cash' ? 'Cash' : `${nice(x)} (general)`})), ...(data.accounts || []).map(a => ({id: `${a.type}:${a.id}`, name: `${a.name} (${nice(a.type)})`}))], 'cash');
    const sale = form('Counter sale', [box, el('button', {type: 'button', className: 'btn-add', textContent: 'Add product', onclick: add}), total, input('discount', 'Discount (Rs.)', 'number', false),
      select('customer', 'Udhaar customer (empty if paid now)', of('customer'), '', false), paid], async (v, f) => {
      const items = [...f.querySelectorAll('.pos')].map(r => ({item_id: Number(r.querySelector('select').value), qty: n(r.querySelector('input').value, 1000)})).filter(x => x.item_id || x.qty);
      const r = await manageOps({action: 'sale', sale: {id: saleId, customer: Number(v.customer || 0), account: v.account.split(':')[0], sub: Number(v.account.split(':')[1] || 0), discount: n(v.discount, 100), items}});
      saleId = crypto.randomUUID();
      return `Sale saved: ${rs(r.amount)}`;
    }, 'Complete sale');
    // Live price, stock and cart total before anything is saved; too many pieces block the sale.
    sale.oninput = () => {
      let gross = 0, lines = 0, over = 0;
      [...sale.querySelectorAll('.pos')].forEach(r => {
        const it = data.items.find(x => x.id == r.querySelector('select').value), q = n(r.querySelector('input').value, 1000), s = r.querySelector('small');
        if (!it || !q) { s.textContent = ''; s.className = 'col-span-2'; return; }
        lines++;
        const v = value(q, it.price);
        gross += v;
        const short = it.stock != null && q > it.stock;
        if (short) over++;
        // 46. Stock in plain words: what is left after this sale, and what to do when there is none.
        const stock = it.stock == null ? '' : it.stock <= 0 ? ' · out of stock: record the opening stock in Settings or a purchase first'
          : short ? ` · only ${qty(it.stock)} in stock: lower the quantity` : q === it.stock ? ` · the last ${qty(it.stock)} in stock: nothing left after this sale` : ` · ${qty(it.stock - q)} left after this sale`;
        s.textContent = `${it.name} ${rs(it.price)}/${KINDS[unit.kind][1]} × ${qty(q)} = ${rs(v)}${stock}`;
        s.className = 'col-span-2' + (short ? ' short' : '');
      });
      const disc = n(new FormData(sale).get('discount'), 100), udhaar = !!sale.querySelector('select[name=customer]').value;
      paid.hidden = udhaar; // 6. Udhaar is not paid into an account
      sale.querySelector('button.btn').disabled = !lines || !!over; // empty cart, or more than the stock: Complete sale stays off
      total.textContent = !lines ? 'Choose a product and a quantity to enable Complete sale' : over ? `${over} line(s) ask for more than the stock: fix the quantity to continue` : `Cart: ${lines} line(s), ${rs(gross)}${disc ? ` − discount ${rs(disc)} = ${rs(Math.max(gross - disc, 0))}` : ''}${udhaar ? ' · udhaar' : ''}`;
    };
    sale.oninput();
    if (me.role === 'salesman') return [sale];
    const back = ops.sales.flatMap(s => s.lines.filter(l => l.left > 0).map(l => ({id: s.id + '|' + l.item, name: `${when(s.created_at)} ${l.name}, ${qty(l.left)} left`})));
    // 18. A printed receipt carries the business and the developer line.
    const receipt = s => {
      document.querySelector('.slip')?.remove();
      document.body.append(el('div', {className: 'slip'}, el('h3', {textContent: `${unit.station}: ${KINDS[unit.kind][0]} receipt`}), el('p', {textContent: `${when(s.created_at)} · ${byName(s.actor)} · Receipt ${s.id.slice(0, 8).toUpperCase()}`}),
        ...s.lines.map(l => el('p', {textContent: `${l.name} × ${qty(l.qty)} = ${rs(value(l.qty, l.price))}`})), el('p', {textContent: `Discount ${rs(s.discount)} · Total ${rs(s.total)} · Refunded ${rs(s.refunded)}`}),
        el('p', {textContent: s.customer ? 'Sold on udhaar' : `Paid into ${nice(s.account)}`}), el('p', {textContent: 'Developed by Umar Tech Studio · 0316-8432329'})));
      print();
    };
    return [sale, form('Return', [select('line', 'Sold item', back), input('qty', 'Return quantity')], async v => {
        const [ref, item] = v.line.split('|');
        const r = await manageOps({action: 'return', ref, id: Number(item), value: n(v.qty, 1000)});
        return `Refund ${rs(r.amount)}`;
      }, 'Refund'), table('Recent sales', ['Time (PKT)', 'By', 'Items', 'Discount', 'Total', 'Refunded', 'Receipt'], ops.sales.map(s => [when(s.created_at), byName(s.actor), s.lines.map(l => l.name).join(', '), rs(s.discount), rs(s.total), rs(s.refunded),
        ro(el('button', {className: 'btn-line sm', textContent: 'Print', onclick: () => receipt(s)}))]), 'No counter sales yet')];
  },
  Operations: () => {
    const send = (action, v, value) => manageOps({action, id: Number(v.id), value, text: v.text || '', day: v.day || ''});
    const tanks = data.items.filter(i => i.stock != null), U = KINDS[unit.kind][1];
    // 17. The dip form shows the book stock and the difference before saving.
    const dipInfo = el('p', {className: 'font-bold', role: 'status'});
    const chartOf = id => (ops.charts || []).filter(c => c.item_id == id);
    const litresAt = (c, mm) => { const k = c.findIndex(p => p.mm >= mm); if (k < 0 || (k === 0 && c[0].mm !== mm)) return null; const b = c[k], a = c[k - 1] || b; return Math.round(a.qty + (mm - a.mm) * (b.mm === a.mm ? 0 : (b.qty - a.qty) / (b.mm - a.mm))); };
    const litreBox = input('value', `Measured quantity (${U})`), cmBox = input('cm', 'Dip (cm)'), why = input('text', 'Reason for the difference', 'text', false);
    const dip = form('Tank dip', [select('id', 'Tank', tanks), cmBox, litreBox, why], v => chartOf(v.id).length ? manageOps({action: 'dip', id: Number(v.id), mm: n(v.cm, 10), text: v.text}) : send('dip', v, n(v.value, 1000)), 'Save dip');
    dip.oninput = () => {
      const v = Object.fromEntries(new FormData(dip)), t = tanks.find(x => x.id == v.id), c = chartOf(v.id);
      cmBox.hidden = !c.length; litreBox.hidden = !!c.length; why.hidden = !c.length;
      cmBox.querySelector('input').required = !!c.length; litreBox.querySelector('input').required = !c.length;
      const got = !t ? null : c.length ? (v.cm ? litresAt(c, n(v.cm, 10)) : null) : v.value ? n(v.value, 1000) : null;
      why.querySelector('input').required = !!c.length && got != null && got !== t.stock;
      dipInfo.className = 'font-bold' + (got != null && got < t.stock ? ' short' : '');
      dipInfo.textContent = !t ? 'Choose a tank' : `Book stock ${qty(t.stock)} ${U}` + (got != null ? ` · measured ${qty(got)} ${U} · difference ${qty(got - t.stock)} ${U}` : c.length && v.cm ? ' · this dip is outside the chart' : '');
    };
    dip.append(dipInfo);
    dip.oninput();
    // The chart is this business's own data: pasted from Excel or read from a CSV file.
    const area = el('textarea', {name: 'rows', className: 'field', rows: 6, placeholder: 'cm, litres\n10, 250\n20, 640'}), note = el('p', {role: 'status'});
    const parse = () => area.value.split('\n').map(l => l.trim()).filter(l => /\d/.test(l)).map((l, k) => {
      const p = /[\t;]/.test(l) ? l.split(/[\t;]/).map(x => x.replace(/,/g, '')) : l.split(/[,\s]+/);
      if (p.length !== 2 || p.some(x => x.trim() === '' || !isFinite(x))) throw Error(`Line ${k + 1} needs exactly two numbers (cm, litres): ${l}`);
      return {mm: n(p[0], 10), qty: n(p[1], 1000)};
    });
    const preview = () => {
      try {
        const p = parse(), rate = p.slice(1).map((x, k) => (x.qty - p[k].qty) / (x.mm - p[k].mm)), mid = [...rate].sort((a, b) => a - b)[rate.length >> 1];
        const odd = rate.findIndex(x => x <= 0 || x > mid * 3);
        note.className = odd < 0 ? '' : 'short';
        note.textContent = !p.length ? 'No chart lines yet' : `${p.length} lines: ${p[0].mm / 10} to ${p.at(-1).mm / 10} cm, ${qty(p[0].qty)} to ${qty(p.at(-1).qty)} ${U}` + (odd < 0 ? '' : ` · check the step at ${p[odd + 1].mm / 10} cm`);
      } catch (e) { note.className = 'short'; note.textContent = e.message; }
    };
    const file = el('input', {type: 'file', accept: '.csv,.txt', className: 'field', onchange: async () => { if (file.files[0]) { area.value = await file.files[0].text(); preview(); } }});
    area.oninput = preview;
    // Show the saved chart, so that an edit starts from it and not from an empty box.
    const load = id => { area.value = chartOf(Number(id)).map(p => `${p.mm / 10}, ${p.qty / 1000}`).join('\n'); preview(); };
    const chart = form('Tank dip chart (optional)', [select('id', 'Tank', tanks), el('label', {className: 'block'}, 'CSV file', file), el('label', {className: 'block'}, 'Or paste from Excel: cm and litres', area), note,
      el('small', {textContent: 'Saving replaces this tank’s chart. Saving an empty box removes it.'})], v => manageOps({action: 'chart', id: Number(v.id), points: parse()}), 'Save chart');
    const tank = chart.querySelector('select');
    tank.addEventListener('change', () => load(tank.value));
    load(tank.value);
    // 15. Attendance: one line per staff member for the chosen day; the grid below keeps two weeks.
    const STATUS = [['present', 'P'], ['late', 'L'], ['half_day', 'H'], ['absent', 'A'], ['leave', 'V']];
    const dayBox = ro(dateField('day', 'Day', true, attDay)); // choosing a day only reads
    const grid = el('div');
    const mark = async (staff, d, status) => {
      try { await manageOps({action: 'attendance', id: staff, day: d, text: status}); } // saved only when the server says so
      catch (e) { show('Attendance was not saved: ' + e.message, true); return; }
      try { await refresh(); show('Attendance saved'); }
      catch (e) { show('Attendance saved, but the screen could not refresh. Reload to see it.', true); }
    };
    const draw = () => {
      const d = dayBox.querySelector('input[type=hidden]').value, have = Object.fromEntries((ops.attendance_days || []).filter(a => a.day === d).map(a => [a.staff_id, a.status]));
      grid.replaceChildren(gridTable(`Attendance for ${dmy(d)}`, ['Staff', ...STATUS.map(([k]) => nice(k))], of('staff').map(p => [p.name, ...STATUS.map(([k, letter]) =>
        el('button', {type: 'button', className: have[p.id] === k ? 'btn sm' : 'btn-line sm', textContent: letter, ariaLabel: `${p.name}: ${nice(k)}`, title: nice(k), onclick: () => mark(p.id, d, k)}))]), 'Add staff profiles first'));
      if (me.readonly) lockView(); // new P/L/H buttons must be locked too
    };
    dayBox.oninput = () => { const v = dayBox.querySelector('input[type=hidden]').value; if (v) { attDay = v; draw(); } };
    draw();
    const days = [...new Set((ops.attendance_days || []).map(a => a.day))].sort().reverse();
    const pick = el('div', {className: 'card'}, el('h3', {className: 'font-bold', textContent: 'Mark attendance'}), dayBox, grid);
    return [...(unit.kind === 'cng' ? [] : [dip, chart,
        form('Tank capacity', [select('id', 'Tank', tanks), input('value', `Capacity (${U})`)], v => send('capacity', v, n(v.value, 1000)), 'Save capacity'),
        table('Dip history', ['Time (PKT)', 'Tank', `Measured (${U})`, `Book (${U})`, `Difference (${U})`, 'By', 'Dip (cm)', 'Reason'], ops.dips.map(d => [when(d.created_at), d.item, qty(d.measured), qty(d.book), qty(d.measured - d.book), byName(d.actor), d.mm == null ? '-' : d.mm / 10, d.note || '-']), 'No dips recorded yet')]),
      ...(me.owner && unit.kind !== 'lube' ? [form('Meter reset or replacement', [select('id', 'Nozzle', data.nozzles), input('value', `New meter reading (${U})`), input('text', 'Reason', 'text')], v => send('reset', v, n(v.value, 1000)), 'Save reset'),
        table('Meter resets', ['Time (PKT)', 'Nozzle', `Old (${U})`, `New (${U})`, 'Reason', 'By'], ops.resets.map(x => [when(x.created_at), x.name, qty(x.old_reading), qty(x.new_reading), x.reason, byName(x.actor)]), 'No meter resets yet')] : []),
      pick,
      // 46. The two attendance tables stay real tables on a phone (one line per person, days across),
      // instead of the stacked one-line-per-cell layout that filled three screens.
      gridTable('Attendance, last 14 days', ['Staff', ...days.map(d => dmy(d).slice(0, 5))], of('staff').map(p => { const mine = Object.fromEntries((ops.attendance_days || []).filter(a => a.staff_id === p.id).map(a => [a.day, a.status]));
        return [p.name, ...days.map(d => stChip(mine[d]))]; }), 'No attendance marked yet'),
      gridTable('Attendance this month', ['Staff', 'Present', 'Late', 'Half day', 'Leave', 'Absent'], ops.attendance.map(a => [a.name, ...[a.present, a.late, a.half, a.leave, a.absent].map(String)]), 'No attendance marked yet')];
  },
  Stock: () => {
    const low = data.items.filter(i => i.stock != null && i.reorder > 0 && i.stock <= i.reorder), U = KINDS[unit.kind][1];
    return [table('Current stock', ['Product', `Stock (${U})`, 'Avg cost', 'Sale rate', 'Margin', 'Stock value at cost', `Low stock at (${U})`],
      data.items.map(i => [i.name, qty(i.stock), i.cost ? rs(i.cost) : 'not set', rs(i.price), i.cost ? rs(i.price - i.cost) : '-', i.cost && i.stock != null ? rs(i.stock * i.cost / 1000) : '-', i.reorder ? qty(i.reorder) : '-']), 'No products yet: add them in Settings'),
      ...(low.length ? [list('Low stock', low.map(i => `${i.name}: ${qty(i.stock)} left, alert at ${qty(i.reorder)}`))] : []),
      ...(unit.kind === 'lube' ? [] : [table('Nozzles', ['Nozzle', 'Product', `Meter (${U})`], data.nozzles.map(z => [z.name, z.product, qty(z.reading)]), 'No nozzles yet: add them in Settings')])];
  },
  Purchases: () => {
    const info = el('p', {className: 'font-bold', role: 'status'});
    const f = form('New purchase', [select('supplier', 'Supplier', of('supplier')), select('item', 'Product', data.items), input('invoice', 'Invoice number', 'text'),
      input('qty', `Quantity (${KINDS[unit.kind][1]})`), input('rate', 'Purchase rate (Rs.)'), input('sale', 'New sale rate (empty keeps current)', 'number', false),
      input('carriage', 'Carriage, paid separately', 'number', false), input('tip', 'Driver tip', 'number', false), info], async v => {
      const r = await api('purchase', {id: purchaseId, unit: unit.id, supplier: Number(v.supplier), item: Number(v.item), invoice: v.invoice, qty: n(v.qty, 1000), rate: n(v.rate, 100), sale_rate: n(v.sale, 100), carriage: n(v.carriage, 100), tip: n(v.tip, 100)});
      purchaseId = crypto.randomUUID();
      return `Saved. Bill ${rs(r.total)}`;
    }, 'Save purchase');
    f.oninput = () => {
      // 3 and 6. Before saving: the real old cost and sale rate, the bill, carriage and tip, and the new average cost.
      const v = Object.fromEntries(new FormData(f)), i = data.items.find(x => x.id == v.item);
      if (!i) return info.textContent = '';
      // 46. An invoice number already saved from this supplier: Save stays off and the reason is shown at once.
      const inv = (v.invoice || '').trim(), dup = inv && (hist.purchases || []).find(p => p.supplier_id == v.supplier && String(p.invoice || '').trim().toLowerCase() === inv.toLowerCase());
      f.querySelector('button.btn').disabled = !!dup;
      if (dup) { info.textContent = `Invoice ${dup.invoice} is already saved (${when(dup.created_at)}): each invoice number is saved once. Use the next number, or check the purchase history below.`; return; }
      const rate = n(v.rate, 100), sale = n(v.sale, 100) || i.price, q = n(v.qty, 1000), carriage = n(v.carriage, 100), tip = n(v.tip, 100), bill = value(q, rate);
      const stock = i.stock || 0, newCost = stock > 0 && i.cost > 0 ? Math.round((stock * i.cost + q * rate) / (stock + q)) : rate;
      info.textContent = `Now: cost ${i.cost ? rs(i.cost) : 'not set'}, sale ${rs(i.price)}${i.last_rate ? `, last purchase ${rs(i.last_rate)}` : ', first purchase'} | Bill ${rs(bill)} + carriage ${rs(carriage)} + tip ${rs(tip)} = ${rs(bill + carriage + tip)}`
        + (rate ? ` | Margin on this delivery's rate ${rs(sale - rate)} per ${KINDS[unit.kind][1]}; on the new average cost ${rs(newCost)} it is ${rs(sale - newCost)}` : '') + (i.stock == null ? '' : ` | Stock after ${qty(stock + q)}`);
    };
    // 18. A printed invoice carries the business and the developer line.
    const invoice = p => {
      document.querySelector('.slip')?.remove();
      document.body.append(el('div', {className: 'slip'}, el('h3', {textContent: `${unit.station}: purchase invoice ${p.invoice}`}), el('p', {textContent: `Supplier ${p.supplier} · ${when(p.created_at)}`}),
        el('p', {textContent: `${p.item}: ${qty(p.qty)} ${KINDS[unit.kind][1]} × ${rs(p.rate)} = ${rs(p.total)}`}), el('p', {textContent: `Carriage ${rs(p.carriage)} · Driver tip ${rs(p.tip)} · Grand total ${rs(p.total + p.carriage + p.tip)}`}),
        el('p', {textContent: `Sale rate ${rs(p.sale_rate)} · Average cost after this delivery ${p.cost ? rs(p.cost) : 'historical cost not recorded'}`}), el('p', {textContent: 'Developed by Umar Tech Studio · 0316-8432329'})));
      print();
    };
    return [f, table('Purchase history', ['Time (PKT)', 'Supplier', 'Invoice', 'Product', `Qty (${KINDS[unit.kind][1]})`, 'Old cost', 'New cost', 'Rate', 'Sale rate', 'Margin on new cost', 'Bill', 'Carriage', 'Tip', 'Print'],
      hist.purchases.map(p => [when(p.created_at), p.supplier, p.invoice, p.item, qty(p.qty), p.old_cost ? rs(p.old_cost) : p.old_rate ? 'Not recorded' : 'First purchase', p.cost ? rs(p.cost) : 'Historical cost not recorded', rs(p.rate), rs(p.sale_rate), p.cost ? vr(p.sale_rate - p.cost) : 'Not recorded (no historical cost)', rs(p.total), rs(p.carriage), rs(p.tip),
        ro(el('button', {className: 'btn-line sm', textContent: 'Print', onclick: () => invoice(p)}))]), 'No purchases recorded yet')];
  },
  History: () => {
    const statement = el('div');
    const pick = ro(select('party', 'Supplier or customer statement', data.parties.filter(p => p.type !== 'staff'), '', false));
    pick.onchange = e => {
      const p = data.parties.find(x => x.id == e.target.value);
      statement.replaceChildren(...(p ? [table(`${p.name}: ${standing(p.balance, p.type)}`, ['Time (PKT)', 'Entry', 'Amount', 'Balance'], hist.ledger.filter(l => l.party_id === p.id).map(l => [whenSec(l.created_at), nice(l.note), rs(l.amount), standing(l.balance, p.type)]), 'No entries yet')] : []));
    };
    const filter = ro(dateField('on', 'Show one date (empty shows recent)', false, onDate));
    filter.querySelector('input[type=text]').onchange = () => { onDate = filter.querySelector('input[type=hidden]').value; render(); }; // on change, so typing keeps focus
    return [filter, shortCases(), lateUdhaar(), handoverList(),
      recent(list('Shifts', [...data.shifts].sort((a, b) => new Date(b.created_at) - new Date(a.created_at)).filter(x => !onDate || new Date(x.created_at).toLocaleDateString('en-CA', {timeZone: 'Asia/Karachi'}) === onDate).slice(0, 100).map(x => el('div', {className: 'row shift-card'},
        el('div', {className: 'shift-line'}, el('b', {textContent: x.staff}), pill(x.reversed ? 'reversed' : 'approved')),
        el('p', {className: 'shift-time', textContent: when(x.created_at)}),
        el('div', {className: 'shift-figures'},
          el('p', {}, el('span', {textContent: 'Sale'}), el('b', {textContent: rs(x.sales)})),
          el('p', {className: x.variance < 0 ? 'short' : x.variance > 0 ? 'over' : ''}, el('span', {textContent: x.variance < 0 ? 'Short' : x.variance > 0 ? 'Excess' : 'Balanced'}), el('b', {textContent: rs(Math.abs(x.variance))}))),
        ...(x.reversed ? [] : [el('button', {className: 'shift-reverse', textContent: 'Reverse shift', onclick: async () => {
          const reason = await ask('Reverse this shift?', [`${x.staff}, ${when(x.created_at)}`, `Sale ${rs(x.sales)}`, `Counted ${rs(x.counted)}`, `Variance ${rs(x.variance)}`], {label: 'Reverse shift', tone: 'btn-bad', reason: true});
          if (!reason) return;
          try { await api('reverse', {unit: unit.id, id: x.id, reason}); await refreshAfterSave('Shift reversed'); } catch (e) { show(e.message, true); }
        }})]))))),
stats([['Gross margin this month', rs(hist.gross)], ['Expenses this month', rs(hist.spent)], [hist.gross >= hist.spent ? 'Net profit' : 'Net loss', rs(hist.gross - hist.spent)], ['Sales without cost', String(hist.uncosted)], ['Rate gain or loss, listed changes', rs(sum(hist.rates.map(h => ({v: (h.stock || 0) * (h.new_price - h.old_price) / 1000})), 'v'))]]),
      el('div', {className: 'card'}, pick, statement),
      table('Rate changes', ['Date', 'Product', 'Old', 'New', `Stock then (${KINDS[unit.kind][1]})`, 'Gain or loss on stock', 'New margin', 'By'],
        hist.rates.map(h => [when(h.created_at), h.item, rs(h.old_price), rs(h.new_price), qty(h.stock), h.stock == null ? '-' : vr(h.stock * (h.new_price - h.old_price) / 1000), h.cost ? rs(h.new_price - h.cost) : '-', byName(h.actor)]), 'No rate changes yet'),
      table('Stock history', ['Date', 'Product', 'Type', `Change (${KINDS[unit.kind][1]})`, `Balance (${KINDS[unit.kind][1]})`], hist.stock.map(m => [when(m.created_at), m.item, m.kind, qty(m.qty), qty(m.balance)]), 'No stock movements yet'),
      table('Expenses', ['Date', 'Head', 'Amount'], hist.expenses.map(x => [when(x.created_at), x.category, rs(x.amount)]), 'No expenses yet')];
  },
  Customers: () => party('customer'), Suppliers: () => party('supplier'), Contacts: () => contacts(),
  Staff: () => {
    const p = of('staff').find(x => x.id === profile);
    if (!p) { const add = form('Add staff profile', staffFields(), async v => { const r = await saveStaff(v); return `Saved. Sign in with Station Code ${me.units.find(u => u.id === unit.id)?.code || ''} and Staff ID ${r.staff_id}`; }, 'Save staff'); salaryWarn(add);
      return [table('Staff', ['Name', 'Login Staff ID', 'Role', 'Salary', 'Status'], of('staff').map(x => [ro(el('button', {className: 'btn-line', textContent: x.name, onclick: () => { profile = x.id; payId = crypto.randomUUID(); render(); }})), String(x.staff_code), x.role, rs(x.salary), x.active ? 'Active' : 'Disabled']), 'No staff profiles yet'), add]; }
    const mine = data.shifts.filter(s => s.staff_id === p.id), live = mine.filter(s => !s.reversed);
    // The response covers the whole business: show only this person's entries.
    const loans = data.loans.filter(l => l.staff_id === p.id), pays = (data.payroll || []).filter(r => r.staff_id === p.id);
    const monthOf = d => new Date(d).toLocaleDateString('en-GB', {month: 'long', year: 'numeric', timeZone: 'Asia/Karachi'});
    // "bank" is the general balance, "bank:3" a named account.
    const accounts = [...['cash', 'bank', 'digital', 'safe'].map(x => ({id: x, name: x === 'bank' || x === 'digital' ? `${nice(x)} (general)` : nice(x)})), ...(data.accounts || []).map(a => ({id: `${a.type}:${a.id}`, name: `${a.name} (${nice(a.type)})`}))];
    const from = v => { const [account, sub] = v.split(':'); return {account, sub: Number(sub || 0)}; };
    const edit = form('Edit profile', [...staffFields(p), input('reason', 'Reason, needed if PIN changes', 'text', false), select('active', 'Account', [{id: '1', name: 'Active'}, {id: '0', name: 'Disabled'}], p.active ? '1' : '0')], v => saveStaff(v, {party: p.id, active: v.active === '1'}), 'Save changes');
    salaryWarn(edit);
    // 16. Loans: the owner gives a loan, salary installments repay it, the balance shows here.
    const paid = form('Pay salary or advance', [select('type', 'Type', [{id: 'salary', name: 'Salary'}, {id: 'advance', name: 'Advance'}]), input('amount', `Amount (Rs., remaining salary ${rs(p.remaining)})`),
      input('loan', 'Loan installment to cut from this salary (Rs.)', 'number', false), select('account', 'Paid from', accounts, 'cash')], async v => {
      const r = await manage({action: 'pay', ...from(v.account), party: p.id, type: v.type, amount: n(v.amount, 100), loan: n(v.loan, 100), id: payId}); // a retried request carries the same reference
      payId = crypto.randomUUID();
      return r.already ? 'This payment was already saved earlier' : n(v.loan, 100) > 0 ? `Paid. Cash out ${rs(n(v.amount, 100) - n(v.loan, 100))}, loan installment ${rs(n(v.loan, 100))}` : 'Paid';
    }, 'Pay');
    return [ro(el('button', {className: 'btn', textContent: 'Back to staff', onclick: () => { profile = 0; render(); }})),
      stats([['Salary', rs(p.salary)], [`Salary paid in ${thisMonth()}`, rs(p.paid)], ['Remaining salary', rs(p.remaining)], [`Advances in ${thisMonth()}`, rs(p.adv || 0)], ['Recent variance', rs(sum(live, 'variance')), () => [['Date', 'Salesman', 'Variance'], live.map(s => [when(s.created_at), s.staff, vr(s.variance)])]]]),
      stats([['Loan balance', rs(p.loan)], ['Loan installments paid', rs(p.loan_paid), () => [['Date', 'By', 'Amount'], loans.filter(l => l.kind !== 'loan').map(l => [when(l.created_at), byName(l.actor), rs(l.kind === 'repayment' ? l.amount : -l.amount)])]],
        ['Loan given', rs(p.loan_given), () => [['Date', 'By', 'Amount', 'Note'], loans.filter(l => l.kind === 'loan').map(l => [when(l.created_at), byName(l.actor), rs(l.amount), l.note])]]]),
      paid,
      ...(me.owner ? [form('Give a staff loan', [input('amount', 'Loan amount (Rs.)'), input('reason', 'Purpose', 'text'), select('account', 'Paid from', accounts, 'cash')],
        async v => { const r = await manage({action: 'loan', party: p.id, amount: n(v.amount, 100), reason: v.reason, ...from(v.account), id: payId}); payId = crypto.randomUUID(); return r.already ? 'This loan was already recorded' : 'Loan recorded'; }, 'Give loan')] : []),
      (() => { // the owner may reverse a payment; it is posted back exactly once
        const reverse = r => {
          const b = el('button', {className: 'btn-bad sm', textContent: 'Reverse'});
          b.onclick = async () => {
            if (!await ask(`Reverse this ${nice(r.kind.toLowerCase())} payment?`, [`${staffName(r.staff_id)}: ${nice(r.kind.toLowerCase())} ${rs(r.amount)}${r.loan ? ', loan installment ' + rs(r.loan) : ''}`, `The money goes back to ${paidFrom(r)} and the salary is restored, exactly once.`], {label: 'Reverse payment', tone: 'btn-bad'})) return;
            try { await manage({action: 'undopay', party: r.staff_id, item: r.id}); await refreshAfterSave('Payment reversed'); } catch (e) { show(e.message, true); }
          };
          return b;
        };
        return table('Salary and advance payments', ['Time (PKT)', 'Month counted', 'Type', 'Amount', 'Loan installment', 'From', 'Status', ''], pays.map(r => [when(r.created_at), monthOf(r.created_at), nice(r.kind), rs(r.amount), r.loan ? rs(r.loan) : '-', paidFrom(r), r.reversed ? 'Reversed' : 'Current', me.owner && !r.reversed ? reverse(r) : '-']), 'No salary or advance payments yet');
      })(),
      ro(el('button', {className: 'btn', textContent: 'Print salary slip', onclick: async () => {
        try {
          const o = await api('ops?unit=' + unit.id);
          const a = o.attendance.find(x => x.name === p.name) || {present: 0, late: 0, absent: 0, half: 0, leave: 0};
          document.querySelector('.slip')?.remove();
          document.body.append(el('div', {className: 'slip'}, ...[`${unit.station}: salary slip, ${new Date().toLocaleDateString('en-PK', {month: 'long', year: 'numeric', timeZone: 'Asia/Karachi'})}`, `Name: ${p.name} (Staff ID ${p.staff_code})`,
            `Monthly salary: ${rs(p.salary)}`, `Salary paid this month: ${rs(p.paid)} · Advances this month: ${rs(p.adv || 0)}`, `Remaining salary: ${rs(p.remaining)}`, `Loan balance: ${rs(p.loan)}`,
            `Present ${a.present}, late ${a.late}, half day ${a.half}, leave ${a.leave}, absent ${a.absent}`, 'Signature: ______________', 'Developed by Umar Tech Studio · 0316-8432329'].map(t => el('p', {textContent: t}))));
          print();
        } catch (e) { show(e.message, true); }
      }})),
      list(`${p.name}: shifts`, mine.map(shiftRow)), list('Loan and salary entries', loans.map(l => el('div', {className: 'row'}, el('p', {textContent: `${when(l.created_at)} · ${nice(l.kind)} ${rs(l.amount)}${l.note ? ' · ' + l.note : ''}`}), el('p', {textContent: `by ${byName(l.actor)}`})))), list('Audit trail', data.audit.filter(a => a.staff_id === p.id).map(a => `${when(a.created_at)} ${a.detail} (by ${byName(a.actor)})`)),
      edit];
  },
  'My record': () => [shortCases(), lateUdhaar(), handoverList(), list('Shift requests', data.requests.map(r => el('div', {className: 'row'}, el('p', {textContent: `${when(r.created_at)}${r.decided_at ? ' · ' + r.decided_by : ''} ${r.note}`}), pill(r.status)))), list('My shifts', data.shifts.map(shiftRow))],
  Settings: () => [...(me.staff ? [form('Change my PIN', [input('pin', 'New PIN', 'password')], async v => { await manage({action: 'mypin', pin: v.pin}); return 'PIN changed'; }, 'Save PIN')] : []),
    ...(me.role === 'salesman' || !unit ? [] : [ // a new business with no station yet still reaches backup and restore below
      list('Staff sign in', [`Station Code ${me.units.find(u => u.id === unit.id)?.code || ''} belongs to the whole site ${unit.station}: its Fuel, CNG and Lube businesses share one code.`, 'A person signs in with Station Code + Staff ID + PIN; the Staff ID (on the Staff page) decides which business they enter, so a Fuel staff ID never opens CNG or Lube.']),
      ...(me.owner ? [form('Station name', [input('name', 'Name', 'text', true, unit.station)], async v => { await manage({action: 'rename', name: v.name}); }, 'Save name')] : []),
      ...(me.owner ? [form('Station Code (3 to 10 letters or digits)', [input('code', 'New code', 'text')], async v => { await manage({action: 'stationcode', code: v.code}); }, 'Save code')] : []),
      form('Cash variance limit', [input('limit', 'Flag shifts above (Rs.)', 'number', true, unit.variance_limit / 100)], async v => { await manage({action: 'limit', amount: n(v.limit, 100)}); }, 'Save limit'),
      ...(me.owner && unit.kind === 'lube' ? [form('Salesman discount limit', [input('pct', 'Percent', 'number', true, unit.discount_pct)], async v => { await manage({action: 'discount', amount: Math.round(Number(v.pct))}); }, 'Save limit')] : []),
      form('Product and rate', [input('name', 'Product name (same name changes the rate)', 'text'), input('price', 'Sale rate (Rs.)'), input('cost', 'Purchase cost of existing stock', 'number', false), ...(unit.kind === 'cng' ? [] : [input('qty', 'Opening stock, new product only', 'number', false)]), input('reorder', 'Low stock alert at, 0 = off (same name changes it)', 'number', false)],
        v => manage({action: 'item', name: v.name, price: n(v.price, 100), qty: n(v.qty, 1000), amount: n(v.cost, 100), reorder: n(v.reorder, 1000)}), 'Save product'),
      ...(unit.kind === 'lube' ? [] : [nozzleTable(), form('Add nozzle', [input('name', 'Nozzle name', 'text'), select('item', 'Product', data.items), input('qty', 'Meter reading')],
        v => manage({action: 'nozzle', name: v.name, item: Number(v.item), qty: n(v.qty, 1000)}), 'Save nozzle')])]),
    ...(me.owner ? [ro(el('button', {className: 'btn-line mr-2', textContent: 'Download backup', onclick: () => api('report?backup=1').then(d => download(`${BRAND}-backup-${day()}.json`, 'application/json', JSON.stringify(d))).catch(e => show(e.message, true))}))] : []),
    ro(el('button', {className: 'btn-line mr-2', textContent: 'Light / Dark', onclick: () => { try { localStorage.setItem('light', document.documentElement.classList.toggle('light') ? '1' : ''); } catch {} }})),
    ...(me.owner ? [more('Change password', form('Change password and sign out all devices', [input('password', 'New password, 10+ characters', 'password')], async v => { await api('account', {action: 'password', password: v.password}); sessionStorage.clear(); location.reload(); }))] : []),
    ...(me.owner ? [more('Restore a backup into this business', el('div', {className: 'space-y-2'},
      el('p', {textContent: 'Works only while this business has no stations yet, so nothing existing is ever overwritten. After the restore, set every staff PIN again.'}),
      el('input', {type: 'file', accept: '.json', className: 'field', ariaLabel: 'Backup file', onchange: async e => {
        try {
          const d = JSON.parse(await e.target.files[0].text()), names0 = Object.keys(d);
          const summary = el('p', {textContent: 'This file has: ' + names0.map(k => `${k} ${d[k].length}`).join(', ')});
          e.target.after(summary, el('button', {className: 'btn mt-2', textContent: 'Restore this backup', onclick: async () => {
            const typed = await ask('Restore this backup?', ['Every station, shift, party and entry in the file is copied into this business with new numbers.', 'Type the business name to confirm.'], {label: 'Restore now', tone: 'btn-warn', reason: true, field: 'Business name'});
            if (!typed) return;
            try { const r = await api('report', {action: 'restore', confirm: typed, data: d}); show(r.message || 'Restored'); await loadMe(); go('Dashboard'); } catch (err) { show(err.message, true); }
          }}));
          summary.scrollIntoView({block: 'nearest'});
        } catch { show('Not a ' + BRAND + ' backup file', true); }
      }})))] : []),
    ro(el('button', {className: 'btn-line', textContent: 'Sign out', onclick: async () => { await fetch('/api/login', {method: 'DELETE', headers: {'X-App-Key': token}}).catch(() => {}); sessionStorage.clear(); location.reload(); }}))],
};
function download(name, type, text) {
  el('a', {href: URL.createObjectURL(new Blob([text], {type})), download: name}).click();
}
function saveCsv(name, heads, rows) {
  const cell = v => '"' + String(v).replace(/^[=+@\t\r]|^-(?![\d.]+$)/, "'$&").replace(/"/g, '""') + '"';
  download(name, 'text/csv', '\ufeff' + [[BRAND + ': ' + unit.station + ' ' + KINDS[unit.kind][0], 'Umar Tech Studio 0316-8432329'], heads, ...rows].map(r => r.map(cell).join(',')).join('\n'));
}
const csv = () => saveCsv('shifts.csv', ['Time', 'Salesman', 'Entered by', 'Sales', 'Variance', 'Reversed'], data.shifts.map(s => [when(s.created_at), s.staff, byName(s.entered_by), s.sales / 100, s.variance / 100, s.reversed ? 'yes' : '']));
// A long table gets a search box and shows 25 rows at a time. Nothing is redrawn or recalculated.
function table(...args) {
  const card = plainTable(...args), lines = [...card.querySelectorAll('table tr')].slice(1);
  if (args[0] === 'Recent shifts' && lines.length > 3) {
    let all = false;
    const btn = el('button', {type: 'button', className: 'btn-line show-more'});
    const draw = () => { lines.forEach((line, i) => { line.hidden = !all && i >= 3; }); btn.textContent = all ? 'Show less ▴' : `Show all ${lines.length} ▾`; btn.ariaExpanded = all; };
    btn.onclick = () => { all = !all; draw(); };
    draw(); card.append(btn);
    return card;
  }
  const short = args[0] === 'Account history' && lines.length > 3; // newest 3, the rest on request
  if (lines.length <= 10) return short ? newestThree(card, lines) : card;
  let limit = 25;
  const find = el('input', {type: 'search', className: 'w-full table-find', placeholder: 'Search', ariaLabel: `Search ${args[0]}`});
  const count = el('small', {role: 'status'}), more = el('button', {type: 'button', className: 'btn-line show-more'});
  const draw = () => {
    const q = find.value.trim().toLowerCase();
    let found = 0;
    for (const line of lines) { const match = line.textContent.toLowerCase().includes(q); if (match) found++; line.hidden = !match || found > limit; }
    count.textContent = `${Math.min(found, limit)} of ${found}`;
    more.hidden = found <= limit;
    more.textContent = `Show more (${found - limit} left)`;
  };
  find.oninput = () => { limit = 25; draw(); };
  more.onclick = () => { limit += 25; draw(); };
  const box = card.querySelector('table').parentElement;
  box.classList.add('table-scroll');
  box.before(find, count);
  box.after(more);
  draw();
  return short ? newestThree(card, lines, [find, count, more], draw) : card;
}
let historyOpen = false; // stays as chosen while the account filter redraws the table
function newestThree(card, lines, tools = [], redraw = () => lines.forEach(line => { line.hidden = false; })) {
  card.classList.add('history-card');
  const btn = el('button', {type: 'button', className: 'btn-line show-all'});
  btn.dataset.ro = 'ok'; // reading more is allowed on a read-only account
  const draw = () => {
    tools.forEach(t => t.classList.toggle('ui48-gone', !historyOpen));
    if (historyOpen) redraw(); else lines.forEach((line, i) => { line.hidden = i >= 3; });
    btn.textContent = historyOpen ? 'Show less ▲' : `Show all (${lines.length}) ▼`;
    btn.ariaExpanded = historyOpen;
  };
  btn.onclick = () => { historyOpen = !historyOpen; draw(); if (!historyOpen) card.scrollIntoView({block: 'nearest'}); };
  draw(); card.append(btn);
  return card;
}
function plainTable(title, heads, rows, empty = 'Nothing here yet', action) {
  heads = heads.map(h => h === 'Time' ? 'Time (PKT)' : h);
  const tr = (cells, tag) => el('tr', {className: 'border-b border-white/20'}, ...cells.map((c, i) => { // Money columns are right aligned, the heading included.
    const money = /^[-−+]?\s?Rs\.?\s?[-−]?[\d,.]+$/.test(String((rows[0] || [])[i] ?? '')); const td = el(tag, {className: 'p-2 text-left' + (money ? ' num' : '') + (money && /^\s*[-−]/.test(String(c)) ? ' out' : '')}, nice(c)); td.dataset.label = heads[i]; return td; }));
  return el('div', {className: 'card'}, el('h3', {className: 'font-bold', textContent: title}),
    rows.length ? el('div', {}, el('table', {className: 'stack w-full text-sm'}, tr(heads, 'th'), ...rows.map(r => tr(r, 'td')))) : emptyState(empty),
    ...(action ? [action] : []));
}
// 46. A compact table that never stacks on a phone: short cells side by side, the first column
// stays put while the rest scrolls sideways. For attendance-style day grids.
function gridTable(title, heads, rows, empty) {
  const cell = c => typeof c === 'string' || typeof c === 'number' ? String(c) : c;
  const grid = el('table', {className: 'grid'},
    el('thead', {}, el('tr', {}, ...heads.map(h => el('th', {scope: 'col', textContent: h})))),
    el('tbody', {}, ...rows.map(r => el('tr', {}, ...r.map(c => el('td', {}, cell(c)))))));
  return el('div', {className: 'card'}, el('h3', {className: 'font-bold', textContent: title}), rows.length ? el('div', {className: 'gridwrap'}, grid) : emptyState(empty));
}
const stChip = s => s ? el('i', {className: 'st st-' + s, title: nice(s), textContent: {present: 'P', late: 'L', half_day: 'H', absent: 'A', leave: 'V'}[s] || s}) : el('i', {className: 'st st-none', textContent: '-'});
// One list of the current business's customers, suppliers and staff.
function contacts() {
  const box = el('div', {className: 'space-y-3'});
  const link = (text, href) => el('a', {className: 'btn-line', textContent: text, href, target: href.startsWith('https') ? '_blank' : '', rel: 'noopener'});
  const card = p => {
    const digits = (p.phone || '').replace(/\D/g, ''), intl = digits.startsWith('92') ? digits : '92' + digits.replace(/^0+/, '');
    const mail = el('input', {type: 'email', className: 'field', value: p.email || '', placeholder: 'Email', ariaLabel: `Email for ${p.name}`, maxLength: 254});
    const save = el('button', {type: 'button', className: 'btn-line', textContent: 'Save email', onclick: async () => {
      try { await manage({action: 'email', party: p.id, email: mail.value}); await refresh(); show('Email saved'); } catch (e) { show(e.message); }
    }});
    return el('div', {className: 'card space-y-2'}, el('h3', {textContent: p.name}),
      el('p', {textContent: `${p.type[0].toUpperCase() + p.type.slice(1)} · ${p.phone || 'No phone'} · ${unit.station}`}),
      el('div', {className: 'flex flex-wrap gap-2'}, ...(digits ? [link('Call', 'tel:' + p.phone.replace(/[^\d+]/g, '')), link('WhatsApp', 'https://wa.me/' + intl)] : []), ...(p.email ? [link('Email', 'mailto:' + encodeURIComponent(p.email).replace('%40', '@'))] : [])),
      el('div', {className: 'flex gap-2'}, mail, save));
  };
  const draw = q => {
    const hit = data.parties.filter(p => `${p.name} ${p.phone} ${p.email} ${p.type}`.toLowerCase().includes(q.trim().toLowerCase()));
    box.replaceChildren(...(hit.length ? hit.map(card) : [el('p', {className: 'card', textContent: q ? `No match for “${q}”` : 'No contacts yet. Add customers, suppliers or staff first.'})]));
  };
  draw('');
  return [el('input', {type: 'search', className: 'field', placeholder: 'Search name, phone, email or type', ariaLabel: 'Search contacts', oninput: e => draw(e.target.value)}),
    ro(el('button', {type: 'button', className: 'btn-line', textContent: 'Export email list (CSV)', onclick: () => {
      const rows = data.parties.filter(p => p.email).map(p => [p.name, p.email, p.type, p.phone]);
      if (rows.length) saveCsv('emails.csv', ['Name', 'Email', 'Type', 'Phone'], rows); else show('No emails saved yet');
    }})), box];
}

// Platform owner's list of businesses: nearest expiry first, with search and status filter.
let licQ = '', licF = 'All';
function licences() {
  const box = el('div', {className: 'space-y-3'});
  const left = x => Math.ceil((new Date(x.expires_at) - Date.now()) / 864e5);
  const status = x => x.suspended ? 'Suspended' : left(x) <= 0 ? 'Expired' : x.plan === 'trial' ? 'Trial' : 'Active';
  // 46. Every licence dialog says what it changes before asking for the reason. The reason is
  // for the licence log, which only the platform owner reads.
  const why = 'Reason (written to the licence log)';
  const term = async (x, days, label, tone) => {
    const lines = days === 0 ? [`Today ${x.name} can save entries; its licence ends ${when(x.expires_at)}.`, 'After this it is view only at once: it can read its data but save nothing, and its expiry date is kept. Unsuspend to open it again.']
      : [`Adds ${days} day${days === 1 ? '' : 's'} to the licence of ${x.name}, counted from its expiry date.`, 'If the business is suspended, the suspension is lifted as well.'];
    const reason = await ask(`${label}: ${x.name}?`, lines, {label, tone, reason: true, field: why});
    if (!reason) return;
    try { await api('account', {action: 'term', id: x.id, days, reason}); await refresh(); show('Saved'); } catch (e) { show(e.message, true); }
  };
  const act = async (title, body, lines = []) => {
    const reason = await ask(title, lines, {reason: true, field: why});
    if (!reason) return;
    try { await api('account', {...body, reason}); await refresh(); show('Saved'); } catch (e) { show(e.message, true); }
  };
  const fold = (title, lines) => el('details', {}, el('summary', {textContent: `${title} (${lines.length})`}), ...(lines.length ? lines : ['Nothing yet']).map(t => el('p', {textContent: t})));
  const stationsOf = {trial: 1, basic: 1, growth: 3, pro: 5, enterprise: 100};
  const changePlan = (x, plan) => { const n = stationsOf[plan.value]; return act(`Change ${x.name} to ${nice(plan.value)}?`, {action: 'plan', id: x.id, plan: plan.value},
    [`${nice(plan.value)} allows ${n} station${n === 1 ? '' : 's'}. The expiry date does not change: a trial runs until the date shown above, then needs a payment like any plan.`, 'A business can add a second station only while its plan allows one.']); };
  const addNote = x => act(`Note for ${x.name}`, {action: 'note', id: x.id}, ['A note for your own record, kept in the audit log below with the date. The business never sees it.', 'Use it for things like "paid by bank, waiting for approval" or "called, promises to pay Friday".']);
  const unsuspend = x => act(`Unsuspend ${x.name}?`, {action: 'unsuspend', id: x.id}, ['The business can save entries again from its next screen.', 'Its licence goes back to the expiry date it had before the suspension; extend it separately if that date is near.']);
  const card = x => {
    const plan = el('select', {className: 'field', ariaLabel: `Plan for ${x.name}`}, ...['trial', 'basic', 'growth', 'pro', 'enterprise'].map(v => el('option', {value: v, textContent: nice(v)})));
    plan.value = x.plan;
    const days = el('input', {type: 'number', min: 1, max: 366, value: 30, className: 'field', ariaLabel: `Days to extend ${x.name}`});
    return el('div', {className: 'card space-y-2'}, el('h3', {textContent: x.name}),
      el('p', {textContent: x.emails || 'No owner email'}),
      el('p', {textContent: `${status(x)} · ${nice(x.plan)} · ${x.stations} of ${x.station_limit} stations · until ${when(x.expires_at)}`}),
      ...(left(x) > 0 && left(x) <= 7 ? [el('p', {className: 'short', textContent: `Warning: ${left(x)} day(s) left`})] : []),
      ...(x.log?.length ? [el('small', {textContent: `Latest: ${x.log[0].detail}`})] : []),
      el('p', {textContent: `Last owner login: ${x.last_login ? when(x.last_login) : 'not recorded yet'}`}),
      el('div', {className: 'flex gap-2'}, plan, el('button', {type: 'button', className: 'btn-line', textContent: 'Change plan', onclick: () => changePlan(x, plan)}),
        el('button', {type: 'button', className: 'btn-line', textContent: 'Add note', onclick: () => addNote(x)})),
      fold('Payment history', billing.payments.filter(p => p.org_id === x.id).map(p => `${when(p.created_at)}: ${nice(p.plan)}, ${p.txn_ref}, ${nice(p.status)}`)),
      fold('Audit log', (x.log || []).map(l => `${when(l.created_at)}: ${l.actor}: ${l.detail}`)),
      el('div', {className: 'flex gap-2'}, days, el('button', {type: 'button', className: 'btn', textContent: 'Extend', onclick: () => { const d = Number(days.value); if (Number.isInteger(d) && d >= 1 && d <= 366) term(x, d, `Extend ${d} days`, 'btn'); else show('Enter 1 to 366 days', true); }})),
      el('div', {className: 'grid grid-cols-2 gap-2'},
        el('button', {type: 'button', className: 'btn-line', textContent: 'Unlock + reset link', onclick: async () => { if (!await ask(`Unlock and send a reset link to ${x.name}?`, [])) return; api('account', {action: 'unlock', id: x.id}).then(r => show(r.message)).catch(e => show(e.message, true)); }}),
        x.suspended
          ? el('button', {type: 'button', className: 'btn', textContent: 'Unsuspend', onclick: () => unsuspend(x)})
          : el('button', {type: 'button', className: 'btn-bad', textContent: 'Suspend', onclick: () => term(x, 0, 'Suspend', 'btn-bad')})));
  };
  const search = el('input', {type: 'search', className: 'field', placeholder: 'Search business or email', ariaLabel: 'Search licences', value: licQ, oninput: () => draw()});
  const filter = el('select', {className: 'field', ariaLabel: 'Filter by status', onchange: () => draw()}, ...['All', 'Trial', 'Active', 'Expired', 'Suspended'].map(t => el('option', {value: t, textContent: t})));
  filter.value = licF;
  function draw() {
    licQ = search.value; licF = filter.value;
    const q = search.value.trim().toLowerCase();
    const hit = billing.orgs.filter(x => `${x.name} ${x.emails} ${x.plan}`.toLowerCase().includes(q) && (filter.value === 'All' || status(x) === filter.value)).sort((a, b) => new Date(a.expires_at) - new Date(b.expires_at));
    box.replaceChildren(...(hit.length ? hit.map(card) : [el('p', {className: 'card', textContent: 'No business matches'})]));
  }
  draw();
  return el('div', {className: 'space-y-3'}, search, filter, box);
}

const khataDay = t => new Date(t).toLocaleDateString('en-CA', {timeZone: 'Asia/Karachi'});
function khataSummary(p, type, owes) {
  const t = (hist.khataTotals || []).find(x => x.party_id === p.id), cust = type === 'customer';
  const ago = at => { const d = Math.round((new Date(khataDay(Date.now())) - new Date(khataDay(at))) / 864e5); return d <= 0 ? 'today' : `${d} day${d === 1 ? '' : 's'} ago`; };
  const day = at => new Date(at).toLocaleDateString('en-GB', {timeZone: 'Asia/Karachi'});
  return stats([[p.name, p.phone || 'No phone'], [owes, rs(Math.abs(p.balance))],
    ...(t ? [[cust ? 'Total udhaar' : 'Total payable', rs(t.balance + t.paid)], [cust ? 'Total recovery' : 'Total paid', rs(t.paid)],
      [cust ? 'Customer since' : 'Supplier since', `${day(t.first_at)} · ${ago(t.first_at)}`], [cust ? 'Last recovery' : 'Last payment', t.last_paid ? `${day(t.last_paid)} · ${ago(t.last_paid)}` : 'None yet']] : [])]);
}
// One khata with a date range. Udhaar and recovery sit in separate columns.
function khata(p, type) {
  const cust = type === 'customer', all = hist.ledger.filter(l => l.party_id === p.id), out = el('div', {className: 'space-y-3'});
  const from = el('input', {type: 'date', className: 'field'}), to = el('input', {type: 'date', className: 'field'});
  const draw = () => {
    const rows = all.filter(l => (!from.value || khataDay(l.created_at) >= from.value) && (!to.value || khataDay(l.created_at) <= to.value));
    const sum = sign => rows.reduce((n, l) => n + (Math.sign(l.amount) === sign ? Math.abs(l.amount) : 0), 0);
    const oldest = rows[rows.length - 1];
    out.replaceChildren(
      rows.length ? el('div', {className: 'card period'}, ...[['Pehle ka balance', oldest.balance - oldest.amount], [cust ? 'Udhaar' : 'Maal', sum(1)], [cust ? 'Recovery' : 'Payment', sum(-1)], ['Aakhri balance', rows[0].balance]].map(([k, v]) => el('p', {}, el('span', {textContent: k}), el('b', {textContent: rs(v)})))) : el('p', {textContent: 'In tareekhon mein koi entry nahi'}),
      table('Ledger', ['Time (PKT)', 'Entry', cust ? 'Udhaar diya' : 'Payable', cust ? 'Recovery mili' : 'Paid', 'Balance'], rows.map(l => [whenSec(l.created_at), nice(l.note), l.amount > 0 ? rs(l.amount) : '-', l.amount < 0 ? rs(-l.amount) : '-', standing(l.balance, type)]), 'No entries'));
  };
  from.onchange = to.onchange = draw;
  draw();
  return el('div', {className: 'space-y-3'}, el('div', {className: 'grid grid-cols-2 gap-2'}, el('label', {}, 'Kab se', from), el('label', {}, 'Kab tak', to)),
    ...(hist.ledger.length >= 500 ? [el('small', {textContent: 'Sirf station ki aakhri 500 entries load hoti hain; purani tareekh ki list adhoori ho sakti hai.'})] : []), out);
}
function party(type) {
  const label = type === 'customer' ? 'Customers' : 'Suppliers';
  const p = of(type).find(x => x.id === profile);
  if (p) {
    const owes = p.balance === 0 ? 'Settled' : p.balance > 0 ? (type === 'customer' ? 'Udhaar' : 'Payable') : 'Advance';
    // One tap opens WhatsApp with the balance; local numbers become +92.
    const digits = (p.phone || '').replace(/\D/g, '');
    const wa = type === 'customer' && digits && p.balance > 0 ? el('a', {className: 'btn-line', target: '_blank', rel: 'noopener', textContent: 'WhatsApp reminder',
      href: 'https://wa.me/' + (digits.startsWith('92') ? digits : '92' + digits.replace(/^0+/, '')) + '?text=' + encodeURIComponent(`Assalam o alaikum. Aap ka ${unit.station} par balance ${rs(p.balance)} hai. Meharbani farma kar ada kar dein. Shukriya.`)}) : null;
    return [ro(el('button', {className: 'btn-line', textContent: 'Back to ' + label.toLowerCase(), onclick: () => { profile = 0; render(); }})),
      khataSummary(p, type, owes),
      ...(wa ? [el('div', {}, wa)] : []),
      khata(p, type),
      more('Edit details', form('Save ' + type + ' details', [input('name', 'Name', 'text', true, p.name), input('phone', 'Phone', 'tel', false, p.phone)], v => manage({action: 'editparty', party: p.id, name: v.name, phone: v.phone})))];
  }
  const rows = el('div');
  const draw = q => rows.replaceChildren(table(label, ['Name', 'Phone', 'Balance'], of(type).filter(x => (x.name + ' ' + x.phone).toLowerCase().includes(q.toLowerCase())).map(x => [ro(el('button', {className: 'btn-line', textContent: x.name, onclick: () => { profile = x.id; render(); }})), x.phone || '-', standing(x.balance, type) + (x.credit_limit && x.balance > x.credit_limit ? ' · over udhaar limit' : '')]), q ? `No match for “${q}”` : `No ${label.toLowerCase()} yet`));
  draw('');
  return [el('input', {className: 'field', type: 'search', placeholder: 'Search name or phone', ariaLabel: 'Search ' + label, oninput: e => draw(e.target.value)}), rows,
    more('+ Add ' + type, form('Add ' + type, [input('name', 'Name', 'text'), input('phone', 'Phone', 'tel', false)], v => manage({action: 'party', type, name: v.name, phone: v.phone})))];
}


const names = () => me.role === 'salesman' ? ['Shift Wizard', ...(unit.kind === 'lube' ? ['POS'] : []), 'My record', 'Settings'] : [...(me.owner ? ['Owner dashboard', 'Subscription', ...(me.platform ? ['Licence Manager'] : [])] : []), ...(unit ? ['Dashboard', 'Shift Wizard', 'Approvals', 'Accounts', 'Stock', ...(unit.kind !== 'lube' ? ['Rate change'] : []), 'Purchases', 'History', 'Reports', 'Operations', ...(unit.kind === 'lube' ? ['POS'] : []), 'Customers', 'Suppliers', 'Staff', 'Contacts', 'Settings'] : me.owner ? ['Settings'] : [])];
function render() {
  hideBoot();
  $('#nav').replaceChildren(...navList(go));
  bottomNav();
  const open = page === shown ? [...$('#view').querySelectorAll(':scope > details[open] > summary')].map(x => x.textContent) : [];
  $('#view').classList.toggle('enter', page !== shown); shown = page; // animate only on page change
  const kids = pages[page]();
  $('#view').dataset.page = page;
  // 46. The subscription page must stay usable while read-only (that is where a payment request
  // is sent) and the licence console belongs to the platform owner; everything else is locked.
  if (page === 'Subscription' || page === 'Licence Manager') kids.forEach(k => { k.dataset.ro = 'ok'; });
  $('#view').replaceChildren(el('h2', {className: 'text-2xl font-bold', textContent: page === 'Subscription' || page === 'Licence Manager' ? page : page === 'Owner dashboard' ? 'All stations' : page === 'History' ? 'History' : page === 'Settings' && !unit ? 'Settings' : (page === 'Staff' && profile && of('staff').find(x => x.id === profile)?.name) || page}),
    ...(unit && !['Subscription', 'Licence Manager', 'Owner dashboard'].includes(page) ? [el('p', {className: 'station-sub', textContent: `${unit.station}: ${KINDS[unit.kind][0]}`})] : []),
    ...(me.readonly && page !== 'Subscription' ? [readonlyBanner()] : []), ...(['Dashboard', 'Shift Wizard'].includes(page) ? queueCard() : []), ...(unit && unit.kind !== 'lube' && page === 'Shift Wizard' && me.role === 'salesman' ? [rateCard()] : []), ...kids); // the heading first, then the banner
  for (const x of $('#view').querySelectorAll(':scope > details > summary')) if (open.includes(x.textContent)) x.parentElement.open = true;
  if (me.readonly) lockView();
}
// ---- Rate change: schedule, meter readings at the pump, owner approval, audit ----
let rates = {};
function rateCard() {
  const u = unit.id, box = el('div', {className: 'card space-y-2'});
  const act = async body => { try { await api('rate', {unit: u, ...body}); rates = await api('rate?unit=' + u); await refresh(); render(); show('Saved'); } catch (e) { show(e.message, true); } };
  const btn = (text, fn, cls = 'btn') => el('button', {type: 'button', className: cls, textContent: text, onclick: fn});
  const draw = () => {
    if (rates.unit_id !== u) return;
    const open = rates.changes.filter(c => c.status !== 'approved');
    const cards = open.map(c => {
      const head = el('p', {className: 'font-bold', textContent: `${c.item}: → ${rs(c.new_price)} · ${when(c.effective_at)}`});
      if (c.status === 'read') return el('div', {className: 'space-y-2'}, head, ...c.nozzles.map(z => el('p', {textContent: `${z.name}: ${qty(z.reading)}`})), el('p', {textContent: `Reading: ${byName(c.read_by)} · ${when(c.changed_at)} ${c.late_reason}`}),
        ...(me.owner ? [btn('Manzoor', () => act({action: 'approve', id: c.id})), btn('Wapas', () => act({action: 'back', id: c.id}), 'btn-line')] : [el('p', {textContent: 'Owner ki manzoori baqi hai'})]));
      if (!c.due) return el('div', {className: 'space-y-2'}, head, ...(me.owner ? [btn('Radd', () => act({action: 'cancel', id: c.id}), 'btn-line')] : []));
      const boxes = c.nozzles.map(z => [z.nozzle_id, input('r' + z.nozzle_id, `${z.name} reading, rate badalte waqt`)]);
      const why = input('reason', 'Wajah (der se darj karein to)', 'text', false);
      return el('div', {className: 'space-y-2'}, head, ...boxes.map(b => b[1]), ...(me.owner ? [why] : []), btn('Reading bhejo', () => {
        const got = boxes.map(([id, b]) => [id, b.querySelector('input').value]);
        if (got.some(g => g[1] === '')) return show('Har nozzle ki reading likhein', true);
        act({action: 'read', id: c.id, reason: why.querySelector('input').value, readings: Object.fromEntries(got.map(([id, v]) => [id, n(v, 1000)]))});
      }));
    });
    let plan = [];
    if (me.owner && rates.items.length) plan = [more('Naya rate schedule karein', form('Rate change', [select('item', 'Product', rates.items), input('price', 'Naya rate (Rs.)'), input('date', 'Kis din se', 'date', true, day()), input('time', 'Waqt', 'time')], v => api('rate', {unit: u, action: 'schedule', item: Number(v.item), price: n(v.price, 100), at: `${v.date} ${v.time}`}), 'Schedule karo'))];
    box.replaceChildren(el('h3', {className: 'font-bold', textContent: 'Rate change'}), ...cards, ...plan,
      ...(rates.audit.length ? [more('Rate change audit', table('Audit', ['Time (PKT)', 'Change', 'By', 'Detail'], rates.audit.map(a => [when(a.created_at), a.change_id, byName(a.actor), a.detail]), ''))] : []));
  };
  draw();
  api('rate?unit=' + u).then(r => { const fresh = JSON.stringify(r) !== JSON.stringify(rates); rates = r; if (fresh) draw(); }).catch(() => {});
  return box;
}
// ---- Offline shifts: kept on this phone until the server accepts them ----
const queueKey = () => 'offq:' + (me.owner ? me.name : me.staff);
const queued = () => { try { return JSON.parse(localStorage.getItem(queueKey()) || '[]'); } catch { return []; } };
// A failed write must be reported: the salesman would otherwise believe the shift is kept.
function keep(list) { try { localStorage.setItem(queueKey(), JSON.stringify(list)); } catch { throw Error('Phone mein save nahi ho saki. Entry likh kar rakhein.'); } }
let sending = false;
async function sendQueued(force) {
  if (sending || !me || !token || !navigator.onLine) return;
  sending = true;
  let sent = 0;
  for (const q of queued()) {
    if (q.error && force !== q.body.id) continue; // a conflict waits for a person
    let error = '';
    const body = {...q.body};
    if (body.date < day() && !body.reason) body.reason = 'offline entry, sent later';
    try { await request('shifts', body, {'X-Retry': '1', 'X-Rates': q.rates}); sent++; }
    catch (e) {
      if (e.net || e.status >= 500 || e.status === 401 || e.status === 402) break; // try again later
      error = e.message;
    }
    keep(queued().flatMap(x => x.body.id !== q.body.id ? [x] : error ? [{...x, error}] : []));
    if (error) { await refresh().catch(() => {}); render(); } // the card shows the server's present readings
  }
  sending = false;
  if (sent) { await refresh().catch(() => {}); render(); show(`${sent} offline shift server par post ho gayi`); }
}
function queueCard() {
  return queued().filter(q => q.body.unit === unit?.id).map(q => el('div', {className: 'card space-y-2', role: 'status'},
    el('h3', {className: 'font-bold', textContent: q.error ? 'Takrao: shift post nahi hui' : 'Pending: server par nahi gayi'}),
    el('p', {textContent: `${dmy(q.body.date)} ${nice(q.body.shift_type)} · ${q.staff} · Sale ${rs(q.sale)} · Counted ${rs(q.counted)}`}),
    ...q.body.lines.map(l => { const z = data.nozzles?.find(n => n.id === l.nozzle_id); return el('p', {textContent: `${z?.name || 'Nozzle'}: phone ${qty(l.opening)} se ${qty(l.closing)}${q.error && z ? `, server opening ${qty(z.reading)}` : ''}`}); }),
    ...(q.error ? [el('p', {className: 'short', textContent: q.error})] : []),
    el('div', {className: 'flex gap-2'}, el('button', {type: 'button', className: 'btn', textContent: 'Dobara bhejo', onclick: () => sendQueued(q.body.id)}),
      el('button', {type: 'button', className: 'btn-bad', textContent: 'Radd karo', onclick: async () => {
        if (await ask('Pending shift radd karein?', ['Yeh entry phone se mit jayegi aur server par nahi jayegi.'], {label: 'Radd karo', tone: 'btn-bad'})) { keep(queued().filter(x => x.body.id !== q.body.id)); render(); }
      }}))));
}
window.addEventListener('online', () => sendQueued());
setInterval(() => sendQueued(), 30000);
// ---- 46. Read-only: the subscription expired, or the platform owner suspended the business ----
const readonlyNote = () => me.suspended ? 'This business is suspended: view only, nothing can be saved. Call 0316-8432329.' : 'Subscription expired: view only, nothing can be saved. Send a payment request under Subscription.';
function readonlyBanner() {
  return el('div', {className: 'ro-banner', role: 'status'}, el('b', {textContent: me.suspended ? 'Business suspended: view only' : 'Subscription expired: view only'}),
    el('span', {textContent: `Your data is safe: it can be read, printed and exported, but nothing can be saved until ${me.suspended ? 'the platform owner lifts the suspension (0316-8432329)' : 'a payment is approved'}.`}),
    ...(me.owner && !me.suspended ? [ro(el('button', {type: 'button', className: 'btn-line', textContent: 'Send a payment request', onclick: () => go('Subscription')}))] : []));
}
// ro marks a control that only reads (search, export, print, navigation), so it stays on while read-only.
const ro = x => { x.dataset.ro = 'ok'; return x; };
function lockView() {
  const v = $('#view');
  v.querySelectorAll('input, select, textarea').forEach(x => { if (!x.closest('[data-ro="ok"]') && x.type !== 'search') x.disabled = true; });
  v.querySelectorAll('button').forEach(b => { if (!b.closest('[data-ro="ok"]')) b.disabled = true; });
}
function readonlyChanged() { if ($('#app').classList.contains('hidden')) return; render(); } // the banner in the view says it; no toast on top of it
// applyMe takes the business list and the read-only state from /api/state.
function applyMe(fresh) {
  const before = JSON.stringify((me?.units || []).map(u => u.id));
  me = fresh; me.readonly = !!(me.expired || me.suspended);
  if (before !== JSON.stringify(me.units.map(u => u.id))) $('#unit').replaceChildren(...me.units.map(u => el('option', {value: u.id, textContent: `${u.station}: ${KINDS[u.kind][0]}`})));
  unit = me.units.find(u => u.id == (unit?.id || sessionStorage.getItem('u'))) || me.units[0];
  if (unit) { $('#unit').value = unit.id; sessionStorage.setItem('u', unit.id); }
  if (me.readonly) document.body.dataset.readonly = '1'; else delete document.body.dataset.readonly;
}
let visit = 0, shown, meFresh = false;
const cache = {};
let stationCopy = {};
// ---- 46. One rule for every screen: open at once from what this business showed last, stay ----
// usable, and redraw only when the fresh answer differs. The skeleton (and inert) is only for a
// screen this business has never shown, so data of one business is never shown under another.
const KEYS = ['data', 'billing', 'queue', 'report', 'ops', 'cash', 'hist'];
const cacheKey = (u, p) => `${u}|${p}${p === 'Reports' ? `|${range.from}|${range.to}` : ''}`;
const sigOf = got => JSON.stringify(Object.fromEntries(Object.entries(got).filter(([k]) => k !== 'me')));
// Purchases against each supplier's khata for the same range. Carriage and tip are expenses, not the supplier's bill.
function supplierMatch() {
  const by = {};
  const row = name => (by[name] ||= {bill: 0, booked: 0, paid: 0, other: 0});
  for (const p of report.purchases) row(p.supplier).bill += p.total;
  for (const l of report.supplier) {
    const s = row(l.name);
    if (String(l.note).startsWith('purchase ')) s.booked += l.amount;
    else if (l.amount < 0 && l.note !== 'reversal') s.paid -= l.amount;
    else s.other += l.amount;
  }
  return table('Purchases and supplier khata', ['Supplier', 'Purchases', 'Added to khata', 'Match', 'Paid', 'Other entries', 'Khata change'],
    Object.entries(by).map(([name, s]) => [name, rs(s.bill), rs(s.booked), s.bill === s.booked ? 'Yes' : 'No: ' + rs(s.bill - s.booked), rs(s.paid), rs(s.other), rs(s.booked - s.paid + s.other)]), 'No supplier entries in this range');
}
function audit() {
  const heads = ['Saved', 'Shift date', 'Shift', 'Salesman', 'Entered by', 'Approved by', 'Sales', 'Variance', 'Reversed by', 'Reason'];
  const rows = report.audit.map(r => [when(r.created_at), dmy(r.shift_date), r.shift_type || '-', r.staff, byName(r.entered_by), byName(r.approved_by) || 'Posted directly', r.sales, r.variance, r.reversed_by || '-', (r.reason || '-').replace('Shift reversed: ', '')]);
  const view = rows.map(r => r.map((c, i) => i === 6 ? rs(c) : i === 7 ? vr(c) : c));
  return el('div', {className: 'space-y-2'}, table('Shift audit', heads, view, 'No shifts in this range',
    ro(el('button', {className: 'btn-line', textContent: 'Export shift audit CSV', onclick: () => saveCsv('shift-audit.csv', heads, rows.map(r => r.map((c, i) => i === 6 || i === 7 ? c / 100 : c)))}))));
}
function credit() {
  const out = el('div', {className: 'space-y-3'});
  const mkfield = (label, hint) => { const f = el('input', {className: 'field', type: 'search', placeholder: hint, ariaLabel: label, oninput: () => draw()}); return {f, w: el('label', {className: 'block'}, label, f)}; };
  const who = mkfield('Salesman', 'Type to filter'), party = mkfield('Customer or supplier', 'Type to filter');
  const has = (text, box) => text.toLowerCase().includes(box.f.value.toLowerCase());
  const block = (title, heads, rows, sums, empty) => {
    const total = heads.map((h, i) => i === 0 ? 'Total' : sums.includes(i) ? rows.reduce((t, r) => t + r[i], 0) : '');
    const all = rows.length ? [...rows, total] : [];
    const btn = ro(el('button', {className: 'btn-line', textContent: 'Export ' + title + ' CSV', onclick: () => saveCsv(title + '.csv', heads, all.map(r => r.map(c => typeof c === 'number' ? c / 100 : c)))}));
    return [table(title, heads, all.map(r => r.map(c => typeof c === 'number' ? rs(c) : c)), empty, btn)];
  };
  const draw = () => {
    const hit = report.credit.filter(r => has(r.salesman, who) && has(r.name, party));
    out.replaceChildren(
      ...block('Udhaar and recovery', ['Date', 'Salesman / entered by', 'Customer', 'Credit', 'Recovery', 'Balance'], hit.filter(r => r.type === 'customer').reverse().map(r => [when(r.created_at), byName(r.salesman), r.name, Math.max(r.amount, 0), Math.max(-r.amount, 0), r.balance]), [3, 4], 'No udhaar or recovery in this range'),
      ...block('Supplier payments', ['Date', 'Salesman', 'Supplier', 'Amount'], hit.filter(r => r.type === 'supplier').reverse().map(r => [when(r.created_at), byName(r.salesman), r.name, -r.amount]), [3], 'No supplier payments in this range'));
  };
  draw();
  return el('div', {className: 'space-y-2'}, who.w, party.w, out);
}
// P0-03: the skeleton names the business being loaded, so old data is never mistaken for the new one.
const skeleton = label => $('#view').replaceChildren(el('h2', {className: 'text-2xl font-bold', textContent: label, role: 'status'}),
  ...[1, 2, 3].map(() => el('div', {className: 'card skeleton'}, el('span', {className: 'spin', role: 'status', ariaLabel: 'Loading'}))));
const thisMonth = () => new Date().toLocaleDateString('en-GB', {month: 'long', year: 'numeric', timeZone: 'Asia/Karachi'});
function go(p, push = true) {
  page = p; profile = 0;
  window.scrollTo(0, 0);
  if (push && ROUTES[p]) { history.pushState({p}, '', '#' + ROUTES[p]); depth++; } // depth counts screens opened inside the app
  $('#back')?.classList.toggle('hidden', depth < 1);
  const v = $('#view'), hit = cache[cacheKey(unit?.id, p)];
  bottomNav();
  document.querySelectorAll('#nav button').forEach(b => (b.ariaCurrent = b.textContent.replace(/ \(\d+\)$/, '') === p ? 'page' : null));
  if (hit) { ({data, billing, queue, report, ops, cash, hist} = hit); render(); v.inert = false; }
  else if (['Dashboard', 'Shift Wizard', 'Stock', 'Staff', 'Contacts', 'Settings'].includes(p) && unit && stationCopy.u === unit.id) { data = stationCopy.data; try { render(); v.inert = false; } catch { skeleton(`Loading ${page}`); v.inert = true; } }
  else { skeleton(`Loading ${page}${unit ? ' for ' + unit.station + ': ' + KINDS[unit.kind][0] : ''}…`); v.inert = true; } // never shown for this business: nothing to use until fresh data arrives
  document.body.classList.add('loading');
  const n = visit + 1;
  refresh().catch(e => {
    if (n !== visit) return;
    v.inert = false; document.body.classList.remove('loading');
    if (hit) show('This screen could not be refreshed: ' + e.message, true); // what is shown is the last answer for this business
    else v.replaceChildren(el('div', {className: 'card space-y-2', role: 'alert'}, el('p', {textContent: 'Could not load: ' + e.message}), el('button', {className: 'btn', textContent: 'Retry', onclick: () => go(page, false)})));
  });
}
async function refresh() {
  const mine = ++visit;
  document.body.classList.add('loading');
  if (!names().includes(page)) page = names().includes('Dashboard') ? 'Dashboard' : names()[0];
  if (page === 'POS' && unit.kind !== 'lube') page = names().includes('Dashboard') ? 'Dashboard' : names()[0];
  if (ROUTES[page]) history.replaceState({p: page}, '', '#' + ROUTES[page]); // the URL always names the screen shown
  const asked = page, u = unit?.id, want = {}; // after the fallback above, or the first load never renders
  if (!meFresh) want.me = 'state'; // 46. the business list and read-only state travel with the screen data in one parallel round
  meFresh = false;
  // Fetch in parallel and assign only if this is still the current screen.
  if (['Subscription', 'Licence Manager'].includes(page)) want.billing = 'account';
  else if (page === 'Owner dashboard') want.data = 'state?view=owner';
  else if (u) want.data = 'state?unit=' + u; // no station yet: Settings shows only owner tools
  if (page === 'Shift Wizard' && unit && unit.kind !== 'lube') rates = await api('rate?unit=' + u).catch(() => rates);
  if (page === 'Approvals') want.queue = 'approve?unit=' + u;
  if (page === 'Reports') want.report = `report?unit=${u}&from=${range.from}&to=${range.to}`;
  if (page === 'Operations' || (page === 'POS' && me.role !== 'salesman') || (page === 'Dashboard' && unit?.kind === 'lube')) want.ops = 'ops?unit=' + u;
  if (page === 'Accounts') want.cash = 'money?unit=' + u;
  if (['Purchases', 'History', 'Customers', 'Suppliers'].includes(page)) want.hist = 'history?unit=' + u;
  const got = Object.fromEntries(await Promise.all(Object.entries(want).map(async ([k, path]) => [k, await api(path)])));
  // P0-03: data that names another business is never rendered under this one.
  for (const [k, v] of Object.entries(got)) if (v && v.unit_id != null && Number(v.unit_id) !== Number(u)) throw Error(`the server answered for another business (${k}); please retry`);
  if (mine !== visit || asked !== page) return;
  if (got.me) { applyMe(got.me); if (String(unit?.id) !== String(u)) { go(page, false); return; } } // the business list changed under us: load the current one
  if (['Subscription', 'Licence Manager'].includes(page)) got.data = [];
  ({data = data, billing = billing, queue = queue, report = report, ops = ops, cash = cash, hist = hist} = got);
  if (page === 'Reports') for (const t of ['customer', 'supplier']) report[t] = report.khata.filter(r => r.type === t);
  if (want.data === 'state?unit=' + u) stationCopy = {u, data};
  const key = cacheKey(u, page), hit = cache[key];
  cache[key] = {sig: sigOf(got), ro: me.readonly, ...Object.fromEntries(KEYS.map(k => [k, {data, billing, queue, report, ops, cash, hist}[k]]))};
  $('#view').inert = false;
  document.body.classList.remove('loading');
  // 46. Redraw only when something changed: a screen opened from cache keeps its place (scroll, a
  // half-filled form) whenever the fresh answer equals the one it was drawn from.
  if (!hit || hit.sig !== cache[key].sig || hit.ro !== me.readonly) render();
  warm(u);
}
// 46. After a screen is shown, the other screens of this business are read quietly in the
// background, one at a time, so the first visit to each of them opens at once too.
let warming = null;
async function warm(u) {
  if (!u || warming === u || !token) return;
  warming = u;
  const jobs = [['Approvals', 'approve?unit=' + u, 'queue'], ['Accounts', 'money?unit=' + u, 'cash'], ['Operations', 'ops?unit=' + u, 'ops'], ['Purchases', 'history?unit=' + u, 'hist'], ['Reports', `report?unit=${u}&from=${range.from}&to=${range.to}`, 'report']];
  for (const [p, path, k] of jobs) {
    if (warming !== u || !token || cache[cacheKey(u, p)] || !names().includes(p) || stationCopy.u !== u) continue;
    const fresh = await request(path).catch(() => null); // a background read: no progress bar, a miss is simply not cached
    if (!fresh || (fresh.unit_id != null && Number(fresh.unit_id) !== Number(u)) || warming !== u) continue;
    if (p === 'Reports') for (const t of ['customer', 'supplier']) fresh[t] = fresh.khata.filter(r => r.type === t); // the same derived lists refresh() makes
    const shape = {data: stationCopy.data, [k]: fresh};
    cache[cacheKey(u, p)] = {sig: sigOf(shape), ro: me.readonly, data: stationCopy.data, [k]: fresh};
  }
  if (warming === u) warming = null;
}
async function loadMe() { meFresh = true; applyMe(await api('state')); }
async function enter() { await loadMe(); watchNotices(); page = names().includes(fromHash()) ? fromHash() : page || 'Dashboard'; $('#msg').replaceChildren(); sessionStorage.setItem('t', token); $('#auth').classList.add('hidden'); $('#app').classList.remove('hidden'); $('#bottom').classList.remove('hidden'); go(page, false); sendQueued(); } // opened at a deep link: that is the first screen, so no Back arrow yet
// Notices: checked every 30 seconds while the app is on screen. "Read" is remembered on this device.
let notices = [], seen, watching, audio;
const store = {get: k => { try { return localStorage.getItem(k); } catch { return null; } }, set: (k, v) => { try { localStorage.setItem(k, v); } catch {} }};
const readKey = () => 'read:' + (me.owner ? 'owner' : me.staff);
const readSet = () => { try { return new Set(JSON.parse(store.get(readKey()) || '[]')); } catch { return new Set(); } };
const markRead = keys => { store.set(readKey(), JSON.stringify([...new Set([...readSet(), ...keys])].slice(-300))); drawBell(); };
const unread = () => notices.filter(x => !readSet().has(x.k));
function drawBell() { const c = $('#bell .count'), total = unread().length; c.textContent = total; c.hidden = !total; $('#bell').ariaLabel = `Notifications, ${total} unread`; }
function beep() {
  if (!store.get('sound') || !audio) return;
  const o = audio.createOscillator(), g = audio.createGain();
  g.gain.value = 0.08; o.frequency.value = 880; o.connect(g).connect(audio.destination); o.start(); o.stop(audio.currentTime + 0.18);
}
async function checkNotices() {
  if (document.hidden || !token) return;
  pollState(); // 46. the read-only state follows the server within 30 seconds: no reload after a suspend or unsuspend
  try { notices = await api('notify'); } catch { return; } // a missed check is retried in 30 seconds
  if (seen && unread().some(x => !seen.has(x.k))) beep();
  seen = new Set(notices.map(x => x.k));
  drawBell();
}
// 46. /api/state every 30 seconds while the app is on screen: a suspension or its lifting shows at once.
async function pollState() {
  try {
    const fresh = await request('state');
    if (!token || !fresh || !fresh.units) return;
    const was = me.readonly;
    applyMe(fresh);
    if (was !== me.readonly) { meFresh = true; await refresh(); if (!me.readonly) show('The business is open again: entries can be saved.'); } // read-only: the banner says it
  } catch {} // a missed poll is retried in 30 seconds
}
function watchNotices() { clearInterval(watching); seen = null; checkNotices(); watching = setInterval(checkNotices, 30000); }
document.addEventListener('visibilitychange', checkNotices);
function openNotices() {
  const d = el('dialog', {className: 'modal sheet space-y-2', onclose: () => d.remove()});
  const sound = el('button', {type: 'button', className: 'btn-line', textContent: store.get('sound') ? 'Sound on' : 'Sound off', onclick: () => {
    store.set('sound', store.get('sound') ? '' : '1'); audio = audio || new AudioContext(); audio.resume();
    sound.textContent = store.get('sound') ? 'Sound on' : 'Sound off'; beep();
  }});
  const read = readSet();
  d.append(el('button', {type: 'button', className: 'dialog-x', textContent: '✕', ariaLabel: 'Close notifications', onclick: () => d.close()}),
    el('h3', {className: 'text-lg font-bold', textContent: 'Notifications'}),
    ...(notices.length ? notices.map(x => el('button', {type: 'button', className: 'notice' + (read.has(x.k) ? '' : ' new'), onclick: () => {
      markRead([x.k]); d.close();
      const u = me.units.find(y => y.id === x.unit); if (u) { unit = u; $('#unit').value = u.id; sessionStorage.setItem('u', u.id); }
      if (names().includes(x.page)) go(x.page);
    }}, el('b', {textContent: x.title}), el('span', {textContent: [x.detail, x.label].filter(Boolean).join(' · ')}), el('small', {textContent: when(x.at)}))) : [el('p', {textContent: 'No notifications right now.'})]),
    el('div', {className: 'grid grid-cols-2 gap-2'}, sound, el('button', {type: 'button', className: 'btn-line', textContent: 'Mark all read', onclick: () => { markRead(notices.map(x => x.k)); d.close(); }})),
    el('button', {type: 'button', className: 'btn w-full', textContent: 'Close', onclick: () => d.close()}));
  document.body.append(d); d.showModal();
}
$('#bell').onclick = () => { if (store.get('sound')) { audio = audio || new AudioContext(); audio.resume(); } openNotices(); };
$('#menu').onclick = openMenu;
// v48: the toast sits under the real header height (one row from 361 px, two rows up to 360 px, taller with a large system font)
const topBar = $('aside.top'), headerHeight = () => document.documentElement.style.setProperty('--header-h', topBar.getBoundingClientRect().height + 'px');
if (typeof ResizeObserver === 'function') new ResizeObserver(headerHeight).observe(topBar); else headerHeight();
$('#back').onclick = () => history.back();
// The phone's Back button returns to the previous screen without reloading.
let depth = 0;
window.addEventListener('popstate', () => { if (!me) return; // sign-in screen: nothing to navigate
  depth = Math.max(0, depth - 1); const p = fromHash(); if (p && names().includes(p) && p !== page) go(p, false); else if (!p) go('Dashboard', false); $('#back')?.classList.toggle('hidden', depth < 1); });
document.querySelectorAll('.theme').forEach(b => b.onclick = theme);
$('#out').onclick = async () => { await fetch('/api/login', {method: 'DELETE', headers: {'X-App-Key': token}}).catch(() => {}); sessionStorage.clear(); location.reload(); };
$('#unit').onchange = e => { unit = me.units.find(u => u.id == e.target.value); sessionStorage.setItem('u', unit.id); saleId = crypto.randomUUID(); purchaseId = crypto.randomUUID();
  const v = $('#view'); v.inert = true; skeleton(`Loading ${unit.station}: ${KINDS[unit.kind][0]}…`); // posting is impossible until fresh data arrives
  range = {from: day(30), to: day()}; onDate = ''; profile = 0; // 13. filters do not travel to the next business
  go(page === 'Owner dashboard' ? 'Dashboard' : page); };
const signIn = body => async e => {
  e.preventDefault();
  try { token = (await api('login', body(Object.fromEntries(new FormData(e.target))))).token; await enter(); } catch (x) { fail(e.target, x.message); }
};
const ownerForm = action => async e => {
  e.preventDefault();
  try {
    const r = await api('account', {action, ...Object.fromEntries(new FormData(e.target))});
    if (!r.token) return show(r.message);
    token = r.token; await enter();
  } catch (x) { fail(e.target, x.message); }
};
$('#ownerIn').onsubmit = ownerForm('login');
$('#signUp').onsubmit = ownerForm('register');
$('#forgot').onsubmit = ownerForm('forgot');
const [linkKind, linkToken] = location.hash.slice(1).split('=');
if (linkToken) {
  history.replaceState(null, '', location.pathname);
  const use = extra => api('account', {action: linkKind, token: linkToken, ...extra}).then(r => show(r.message)).catch(e => show(e.message, true));
  if (linkKind === 'verify') use({});
  if (linkKind === 'reset') {
    showAuth('reset');
    $('#reset').onsubmit = e => { e.preventDefault(); use({password: new FormData(e.target).get('password')}); };
  }
}
$('#staffIn').onsubmit = signIn(v => ({station: v.station.trim().toUpperCase(), staff_id: Number(v.staff), pin: v.pin}));
if (token) enter().catch(e => {
  if (/could not reach|timed out/.test(e.message)) show('You are signed in, but the business list did not load. Check your signal.', true, () => location.reload());
  else { sessionStorage.clear(); token = null; hideBoot(); show('Please sign in again'); }
});
if ('serviceWorker' in navigator) navigator.serviceWorker.register('/sw.js').catch(() => {});
// The splash never lasts more than 3 seconds and never delays data that is ready.
function hideBoot() { $('#boot')?.remove(); }
if (!token) hideBoot();
else setTimeout(() => { if ($('#boot')) { hideBoot(); show('Still loading. The network or server is slow.'); } }, 3000);

// Sign-in screen: one form at a time, and feature cards that swipe.
function showAuth(id) {
  document.querySelectorAll('.auth-form').forEach(f => f.classList.toggle('hidden', f.id !== id));
  document.querySelectorAll('.auth-tabs button').forEach(b => b.setAttribute('aria-pressed', String((b.dataset.auth === 'staffIn') === (id === 'staffIn'))));
  try { localStorage.setItem('authTab', id === 'staffIn' ? 'staffIn' : 'ownerIn'); } catch {}
}
document.querySelectorAll('[data-auth]').forEach(b => (b.onclick = () => showAuth(b.dataset.auth)));
document.querySelectorAll('[data-slide]').forEach(b => (b.onclick = () => { const t = document.querySelector('.feat-track'); t.scrollBy({left: Number(b.dataset.slide) * t.firstElementChild.offsetWidth, behavior: 'smooth'}); }));
if (linkKind !== 'reset') { let tab; try { tab = localStorage.getItem('authTab'); } catch {} showAuth(tab || 'staffIn'); }
if (location.hash === '#setup') { showAuth('signUp'); document.querySelector('.setup').classList.remove('hidden'); }

// A new tab takes the sign-in from a tab that is already open (same site only; nothing is stored on disk).
if ('BroadcastChannel' in window) {
  const tabs = new BroadcastChannel('pump-nigran');
  tabs.onmessage = e => {
    if (e.data === 'who') { if (token) tabs.postMessage({t: token}); }
    else if (e.data?.t && !token) { token = e.data.t; enter().catch(() => { token = null; sessionStorage.removeItem('t'); $('#app').classList.add('hidden'); $('#bottom').classList.add('hidden'); $('#auth').classList.remove('hidden'); }); }
  };
  if (!token && !location.search && (!location.hash || fromHash())) tabs.postMessage('who');
}

// What is left of each shift's cash short. The shift itself is never rewritten.
function shortParts(s) {
  const a = (data.adjustments || []).find(x => x.shift_id === s.id) || {late: 0, assigned: 0};
  const original = Math.max(-s.variance, 0);
  return {original, late: a.late, assigned: a.assigned, left: original - a.late - a.assigned};
}
// A button that saves once: it stays off until the server answers.
function once(label, tone, run) {
  const b = el('button', {type: 'button', className: tone, textContent: label});
  b.onclick = async () => {
    b.disabled = true;
    try { if (await run() !== false && !await refreshAfterSave('Saved')) return; } catch (e) { show(e.message, true); }
    b.disabled = false;
  };
  return b;
}
// Late udhaar against a short shift: request first, then the owner approves.
const listCopy = {}; // last answer of each list, kept while the new one is on its way
function liveList(name, load, draw) {
  const key = `${token}|${unit.id}|${name}`, note = el('p', {role: 'status', className: 'empty:hidden'}), body = el('div', {className: 'space-y-3'});
  const paint = rows => body.replaceChildren(...draw(rows));
  const get = () => {
    note.replaceChildren(listCopy[key] ? 'Updating…' : 'Loading…');
    body.inert = !!listCopy[key]; // old rows can be read, not acted on
    load().then(rows => { paint(listCopy[key] = rows); body.inert = false; note.replaceChildren(); })
      .catch(e => note.replaceChildren(`Could not update this list: ${e.message} `, el('button', {type: 'button', className: 'btn-line', textContent: 'Retry', onclick: get})));
  };
  if (listCopy[key]) paint(listCopy[key]);
  get();
  return el('div', {className: 'space-y-2'}, note, body);
}
function lateUdhaar() {
  const u = unit.id;
  let id = crypto.randomUUID();
  const short = data.shifts.filter(s => !s.reversed && shortParts(s).left > 0).map(s => ({id: s.id, name: `${when(s.created_at)} · ${s.staff} · remaining short ${rs(shortParts(s).left)}`}));
  const add = form('Late udhaar', [select('shift', 'Short shift', short), select('customer', 'Customer', data.parties.filter(p => p.type === 'customer')), input('amount', 'Amount (Rs.)'), input('reason', 'Reason', 'text')],
    async v => { await api('late', {unit: u, action: 'request', client_id: id, shift_id: v.shift, customer_id: Number(v.customer), amount: n(v.amount, 100), reason: v.reason}); id = crypto.randomUUID(); return 'Sent to the owner for approval'; }, 'Send for approval');
  const decide = (x, action) => once(action === 'approve' ? 'Approve' : 'Reject', action === 'approve' ? 'btn' : 'btn-bad', async () => {
    const reason = await ask(`${action === 'approve' ? 'Approve' : 'Reject'} late udhaar?`, [`${x.salesman}: ${x.customer}, ${rs(x.amount)}`], {label: action === 'approve' ? 'Approve' : 'Reject', reason: true});
    if (!reason) return false;
    await api('late', {unit: u, action, id: x.id, reason});
  });
  const box = liveList('late', () => api('late', {unit: u, action: 'list'}), rows => rows.map(x => el('div', {className: 'row'},
    el('p', {textContent: `${x.salesman} · ${x.customer} · ${rs(x.amount)}`}), pill(x.status),
    el('p', {textContent: `Shift (original date) ${when(x.shift_at)} · recorded ${when(x.created_at)} by ${byName(x.created_by)}`}), el('p', {textContent: x.reason}),
    ...(x.decided_by ? [el('p', {textContent: `${nice(x.status)} by ${byName(x.decided_by)} ${when(x.decided_at)}${x.decision_note ? ': ' + x.decision_note : ''}`})] : []),
    ...(x.status === 'pending' && me.owner ? [decide(x, 'approve'), decide(x, 'reject')] : []))));
  return more('Late udhaar (cash short)', el('div', {}, add, box));
}
// Each short shift: original, adjustments, what remains, explanations and the owner's decision.
function shortCases() {
  const u = unit.id;
  const send = body => api('receivable', {unit: u, ...body});
  const action = (title, fields, body, press) => {
    let id = crypto.randomUUID();
    return more(title, form(title, fields, async v => { await send({...body(v), client_id: id}); id = crypto.randomUUID(); }, press));
  };
  const text = (cls, t) => el('p', {className: cls, textContent: t});
  const line = (k, v, cls = '') => el('div', {className: 'sc-line ' + cls}, el('span', {textContent: k}), el('b', {textContent: v}));
  const box = liveList('short', () => send({action: 'list'}), entries => {
    // A shift that has left the recent list stays here while money is still owed on it.
    const older = [...new Map(entries.filter(e => e.kind === 'assign' && e.owed > 0 && !data.shifts.some(s => s.id === e.shift_id))
      .map(e => [e.shift_id, {id: e.shift_id, staff: e.salesman, created_at: e.shift_at, older: true}])).values()];
    const cases = [...data.shifts.filter(s => !s.reversed && s.variance < 0), ...older].map(s => {
      const p = s.older ? {left: 0} : shortParts(s), mine = entries.filter(e => e.shift_id === s.id).reverse();
      const owing = mine.reduce((t, e) => t + (e.kind === 'assign' ? e.owed : 0), 0);
      const [state, tone] = p.left > 0 ? ['Open', 'pending'] : owing > 0 ? ['Owed by staff', 'pending'] : ['Settled', 'approved'];
      const history = mine.map(e => {
        const kind = {explanation: 'Explanation', explanation_rejected: 'Explanation rejected', assign: 'Staff receivable', recovery: 'Recovery', reversal: 'Reversal'}[e.kind];
        return el('div', {className: 'sc-entry' + (e.reversed ? ' sc-void' : '')},
          el('div', {className: 'sc-line'}, el('b', {textContent: kind + (e.reversed ? ' · REVERSED' : '')}), el('b', {textContent: e.amount ? ' ' + rs(e.amount) : ''})),
          ...(e.kind === 'assign' && !e.reversed ? [text('sc-owed', e.owed > 0 ? `still owed ${rs(e.owed)}` : 'fully recovered')] : []),
          text('sc-note', e.note), text('sc-muted', `${byName(e.actor)} · ${when(e.created_at)}`),
          ...(me.owner && e.kind === 'assign' && e.owed > 0 ? [action('Record recovery', [input('amount', `Amount received (Rs., owed ${rs(e.owed)})`), select('account', 'Received into', [{id: 'cash', name: 'cash'}, {id: 'safe', name: 'safe'}], 'cash'), input('reason', 'Note', 'text')],
            v => ({action: 'recover', ref: e.client_id, amount: n(v.amount, 100), account: v.account, reason: v.reason}), 'Save recovery')] : []),
          ...(me.owner && ['assign', 'recovery'].includes(e.kind) && !e.reversed && (e.kind === 'recovery' || e.owed === e.amount) ? [action(`Reverse this ${kind.toLowerCase()}`, [input('reason', 'Reason', 'text')], v => ({action: 'reverse', ref: e.client_id, reason: v.reason}), 'Reverse')] : []));
      });
      const actions = p.left > 0 ? [
        ...(me.owner ? [action('Assign to staff receivable', [el('p', {textContent: 'No cash leaves the station and nothing is cut from salary.'}), input('amount', 'Amount (Rs.)', 'number', true, p.left / 100), input('reason', 'Finding of your investigation', 'text')],
          v => ({action: 'assign', shift_id: s.id, amount: n(v.amount, 100), reason: v.reason}), 'Assign')] : []),
        action('Add explanation or evidence', [input('reason', 'What happened', 'text')], v => ({action: 'explain', shift_id: s.id, reason: v.reason}), 'Save explanation'),
        ...(me.owner ? [action('Reject explanation', [input('reason', 'Why it is rejected', 'text')], v => ({action: 'reject_explanation', shift_id: s.id, reason: v.reason}), 'Reject explanation')] : [])] : [];
      const card = el('div', {className: 'card short-case'},
        el('div', {className: 'sc-head'}, el('div', {}, el('b', {textContent: s.staff}), text('sc-muted', when(s.created_at))), el('span', {className: 'pill pill-' + tone, textContent: state})),
        s.older ? text('sc-muted', 'Older shift with money still owed. Its short figures are in Reports.')
          : el('div', {className: 'sc-sum'}, line('Original cash short', rs(p.original)), line('Approved late udhaar adjustment', '− ' + rs(p.late)), line('Moved to staff receivable', '− ' + rs(p.assigned)),
              line('Remaining cash short', rs(p.left), 'sc-total ' + (p.left > 0 ? 'sc-due' : 'sc-clear'))),
        ...(history.length ? [text('sc-title', 'History'), ...history] : []),
        ...(actions.length ? [text('sc-title', 'Decide'), ...actions] : []));
      return {card, rank: p.left > 0 || owing > 0 ? 0 : 1};
    }).sort((x, y) => x.rank - y.rank).map(x => x.card);
    const owed = entries.filter(e => e.kind === 'assign').reduce((t, e) => t + e.owed, 0);
    return [el('div', {className: 'card sc-owed-total'}, el('span', {textContent: 'Staff receivable still owed'}), el('b', {textContent: rs(owed)})),
      ...(cases.length ? cases : [el('p', {textContent: 'No cash short in the recent shifts'})])];
  });
  return more('Cash short cases and staff receivable', box);
}
// Handovers: claimed, received and disputed side by side. Only the owner decides a difference.
function handoverList() {
  const u = unit.id;
  const cards = (data.transfers || []).map(h => {
    const status = h.status === 'disputed' ? (h.received_amount > 0 ? 'partial, disputed' : 'disputed') : h.status;
    let id = crypto.randomUUID();
    return el('div', {className: 'card space-y-2 transfer'},
      el('p', {}, el('b', {textContent: `Transfer #${h.id}: ${h.sender} to ${h.receiver}`})), el('span', {className: 'pill pill-' + {pending: 'pending', confirmed: 'approved', disputed: 'rejected', reversed: 'reversed'}[h.status], textContent: status}),
      el('p', {textContent: `Sent ${when(h.created_at)}${h.from_shift_at ? ` · outgoing shift ${when(h.from_shift_at)}` : ''}${h.to_shift_at ? ` · received in shift ${when(h.to_shift_at)}` : ''}`}),
      el('p', {textContent: `Claimed ${rs(h.amount)} · Received ${h.received_amount == null ? 'not yet' : rs(h.received_amount)} · Disputed ${h.received_amount == null ? '-' : rs(h.outstanding)}`}),
      ...(h.status === 'pending' ? [el('p', {textContent: 'The receiving salesman counts it in under Shift Wizard.'})] : []),
      ...(h.status === 'disputed' && me.owner ? [more('Resolve difference', form('Owner decision', [
        select('outcome', 'What was found', [{id: 'received_later', name: 'Money received later'}, {id: 'sender_liable', name: `${h.sender} is responsible (recorded as staff loan)`}, {id: 'receiver_liable', name: `${h.receiver} is responsible (recorded as staff loan)`}]),
        input('amount', 'Amount (Rs.)', 'number', true, h.outstanding / 100), input('reason', 'Reason', 'text')],
        async v => { await api('handover', {unit: u, move_id: h.id, client_id: id, outcome: v.outcome, amount: n(v.amount, 100), reason: v.reason}); id = crypto.randomUUID(); }, 'Save decision'))] : []));
  });
  return more('Cash handovers', el('div', {className: 'space-y-3'}, ...(cards.length ? cards : [el('p', {textContent: 'No handovers yet'})])));
}

// The sign-in forms are plain HTML, so they get their Show button here.
for (const i of document.querySelectorAll('input[type=password]')) {
  if (i.nextElementSibling?.className === 'peek') continue;
  const b = el('button', {type: 'button', className: 'peek', textContent: 'Show', ariaLabel: 'Show password'});
  b.onclick = () => { const hidden = i.type === 'password'; i.type = hidden ? 'text' : 'password'; b.textContent = hidden ? 'Hide' : 'Show'; b.ariaLabel = hidden ? 'Hide password' : 'Show password'; };
  i.after(b);
}
