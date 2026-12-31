try { if (localStorage.getItem('light')) document.documentElement.classList.add('light'); } catch {}
const $ = s => document.querySelector(s);
const el = (tag, props = {}, ...kids) => { const e = Object.assign(document.createElement(tag), props); e.append(...kids); return e; };
const rs = p => 'Rs. ' + (p / 100).toLocaleString('en-PK', {minimumFractionDigits: 2});
const qty = v => v == null ? 'piped' : (v / 1000).toLocaleString();
const when = d => new Date(d).toLocaleString('en-PK');
const n = (v, k) => Math.round(Number(v || 0) * k);
const sum = (a, k) => a.reduce((t, x) => t + x[k], 0);
const KINDS = {fuel: ['Fuel', 'L'], cng: ['CNG', 'kg'], lube: ['Lube', 'pcs']};
const manageOps = body => api('ops', {unit: unit.id, ...body});
let ops, billing, queue, cash, opId = crypto.randomUUID(), hist, purchaseId = crypto.randomUUID();
let token = sessionStorage.getItem('t'), me, unit, data, page, profile, saleId = crypto.randomUUID(), timer;
const show = t => { $('#msg').textContent = t; clearTimeout(timer); timer = setTimeout(() => $('#msg').textContent = '', 8000); };

async function api(path, body) {
  const r = await fetch('/api/' + path, {method: body ? 'POST' : 'GET', headers: {'X-App-Key': token || ''}, body: body && JSON.stringify(body)});
  const d = await r.json().catch(() => ({}));
  if (!r.ok) throw Error(d.error || 'Request failed');
  return d;
}
const manage = body => api('manage', {unit: unit?.id, ...body});
const input = (name, label, type = 'number', required = true, value = '') =>
  el('label', {className: 'block'}, label, el('input', {name, type, required, step: 'any', min: 0, value, className: 'field'}));
const select = (name, label, rows, value = '', required = true) => {
  const s = el('select', {name, required, className: 'field'}, el('option', {value: '', textContent: 'Choose'}), ...rows.map(r => el('option', {value: r.id, textContent: r.name})));
  s.value = value;
  return el('label', {className: 'block'}, label, s);
};
function form(title, fields, save) {
  const button = el('button', {className: 'btn', textContent: 'Save'});
  const f = el('form', {className: 'card'}, el('h3', {className: 'font-bold', textContent: title}), ...fields, button);
  f.onsubmit = async e => {
    e.preventDefault(); button.disabled = true;
    try { const note = await save(Object.fromEntries(new FormData(f)), f); await refresh(); show(note || 'Saved'); }
    catch (err) { show(err.message); }
    button.disabled = false;
  };
  return f;
}
const list = (title, rows) => el('div', {className: 'card'}, el('h3', {className: 'font-bold', textContent: title}),
  ...(rows.length ? rows : ['Nothing yet']).map(t => typeof t === 'string' ? el('p', {textContent: t}) : t));
const stats = pairs => el('div', {className: 'grid grid-cols-2 lg:grid-cols-4 gap-3'}, ...pairs.map(([k, v]) =>
  el('div', {className: 'card'}, el('p', {textContent: k}), el('p', {className: 'text-xl font-bold break-words', textContent: v}))));
const of = type => data.parties.filter(p => p.type === type);
const shiftRow = s => `${s.reversed ? '[REVERSED] ' : ''}${when(s.created_at)} ${s.staff}: ${rs(s.sales)}, variance ${rs(s.variance)}${Math.abs(s.variance) > unit.variance_limit ? ' (check)' : ''}, entered by ${s.entered_by}`;
function rows(key, label, type) {
  const box = el('div', {className: 'space-y-2'});
  const add = () => box.append(el('div', {className: 'grid grid-cols-2 gap-2 ' + key}, select('', label, of(type), '', false), input('', 'Amount', 'number', false)));
  add();
  return el('div', {}, box, el('button', {type: 'button', className: 'underline py-2', textContent: 'Add another ' + label.toLowerCase(), onclick: add}));
}
const entries = (f, key) => [...f.querySelectorAll('.' + key)].map(r => ({party_id: Number(r.querySelector('select').value), amount: n(r.querySelector('input').value, 100)})).filter(e => e.party_id || e.amount);

function staffFields(p = {}) {
  const roles = [{id: 'salesman', name: 'Salesman'}, ...(me.owner ? [{id: 'manager', name: 'Manager'}] : [])];
  return [input('name', 'Name', 'text', true, p.name), input('phone', 'Phone', 'tel', false, p.phone), select('role', 'Role', roles, p.role || 'salesman'),
    input('salary', 'Monthly salary (Rs.)', 'number', true, p.salary ? p.salary / 100 : 0),
    Object.assign(input('pin', p.id ? 'New PIN (leave empty to keep)' : 'PIN, 4 to 6 digits', 'password', !p.id), {inputMode: 'numeric'})];
}
const saveStaff = (v, extra) => manage({action: 'staff', name: v.name, phone: v.phone, role: v.role, pin: v.pin, reason: v.reason || '', amount: n(v.salary, 100), ...extra});

const day = (back = 0) => new Date(Date.now() - back * 864e5).toLocaleDateString('en-CA', {timeZone: 'Asia/Karachi'});
let range = {from: day(30), to: day()}, report, detail = 'shifts';
const REPORTS = {
  shifts: ['Sales', 'sales', ['Time', 'Salesman', 'Sales', 'Expected', 'Counted', 'Variance'], r => [r.staff, r.sales, r.expected, r.counted, r.variance]],
  purchases: ['Purchases', 'total', ['Time', 'Supplier', 'Invoice', 'Quantity', 'Rate', 'Total'], r => [r.supplier, r.invoice, qty(r.qty), r.rate, r.total]],
  expenses: ['Expenses', 'amount', ['Time', 'Head', 'Amount'], r => [r.category, r.amount]],
  pos: ['Counter sales', 'net', ['Time', 'By', 'Discount', 'Total', 'Refunded', 'Net'], r => [r.actor, r.discount, r.total, r.refunded, r.net]],
  customer: ['Customer khata change', 'amount', ['Time', 'Customer', 'Entry', 'Amount'], r => [r.name, r.note, r.amount]],
  supplier: ['Supplier khata change', 'amount', ['Time', 'Supplier', 'Entry', 'Amount'], r => [r.name, r.note, r.amount]],
  money: ['Money movement', 'amount', ['Time', 'Account', 'Entry', 'Amount'], r => [r.account, r.note, r.amount]],
};
const pages = {
  Reports: () => {
    const [title, , heads, cells] = REPORTS[detail];
    const money = v => typeof v === 'number' ? v / 100 : v;
    const rows = report[detail].map(r => [when(r.created_at), ...cells(r).map(money)]);
    const pick = el('form', {className: 'card grid grid-cols-2 gap-2'}, input('from', 'From', 'date', true, range.from), input('to', 'To', 'date', true, range.to), el('button', {className: 'btn col-span-2', textContent: 'Show'}));
    pick.onsubmit = e => { e.preventDefault(); range = Object.fromEntries(new FormData(pick)); refresh().catch(x => show(x.message)); };
    return [pick, el('div', {className: 'grid grid-cols-2 lg:grid-cols-3 gap-3'}, ...Object.entries(REPORTS).map(([k, [label, key]]) =>
        el('button', {className: 'card text-left' + (k === detail ? ' ring-2 ring-white' : ''), onclick: () => { detail = k; render(); }}, el('p', {textContent: label}), el('p', {className: 'font-bold break-words', textContent: rs(sum(report[k], key))})))),
      el('button', {className: 'btn', textContent: 'Download CSV', onclick: () => saveCsv(`${detail}_${range.from}_${range.to}.csv`, heads, rows)}),
      table(title, heads, rows)];
  },
  'Owner dashboard': () => [stats([['Sales today', rs(sum(data, 'sales'))], ['Variance today', rs(sum(data, 'variance'))], ['Customers owe', rs(sum(data, 'receivable'))], ['Owed to suppliers', rs(sum(data, 'payable'))]]),
    el('div', {className: 'grid md:grid-cols-3 gap-3'}, ...data.map(u => list(`${u.station}: ${KINDS[u.kind][0]}`, [`Sales ${rs(u.sales)}`, `Variance ${rs(u.variance)}`, `Shifts to check: ${u.flagged}`, `Udhaar ${rs(u.receivable)}`, `Payable ${rs(u.payable)}`]))),
    form('Add station', [input('name', 'Station name', 'text')], async v => { await manage({action: 'station', name: v.name}); await loadMe(); })],
  Dashboard: () => [stats([['Recent sales', rs(sum(data.shifts.filter(s => !s.reversed), 'sales'))], ['Customers owe', rs(sum(of('customer'), 'balance'))], ['Suppliers', rs(sum(of('supplier'), 'balance'))], ['Staff', String(of('staff').length)]]),
    list('Recent shifts', data.shifts.slice(0, 20).map(shiftRow)),
    el('button', {className: 'btn', textContent: 'Download shifts (CSV)', onclick: csv}),
    form('Reverse a wrong shift', [select('id', 'Shift', data.shifts.filter(s => !s.reversed).map(s => ({id: s.id, name: `${when(s.created_at)} ${s.staff} ${rs(s.sales)}`}))), input('reason', 'Reason', 'text')],
      async v => { await api('reverse', {unit: unit.id, id: v.id, reason: v.reason}); return 'Shift reversed. Enter the correct shift now.'; })],
  'Shift Wizard': () => {
    const lube = unit.kind === 'lube', u = KINDS[unit.kind][1];
    const reads = lube ? [el('p', {textContent: 'Record product sales in POS. Do not include POS cash in counted cash here.'})]
      : data.nozzles.flatMap(z => [input('c' + z.id, `${z.name} closing (opening ${qty(z.reading)} ${u}, ${rs(z.price)})`), input('t' + z.id, `${z.name} test ${u}`, 'number', false)]);
    const who = me.role === 'salesman' ? me.staff : '';
    const prev = data.shifts.find(s => !s.reversed);
    return [...(prev && me.role !== 'salesman' ? [list('Last counted cash', [rs(prev.counted)])] : []), form('Shift', [select('staff', 'Salesman running this shift', of('staff').filter(p => p.active), who), ...reads,
      input('float', 'Opening cash', 'number', false), input('digital', 'Digital and card', 'number', false), input('expense', 'Cash expenses', 'number', false),
      rows('u', 'Udhaar customer', 'customer'), rows('r', 'Recovery customer', 'customer'), rows('s', 'Supplier payment', 'supplier'), input('counted', 'Counted cash'),
      select('shift_type', 'Shift', [{id: 'day', name: 'Day'}, {id: 'night', name: 'Night'}], 'day'), input('date', 'Shift date', 'date', true, day()), input('reason', 'Reason, only for an old date', 'text', false)], async (v, f) => {
      const r = await api('shifts', {id: saleId, unit: unit.id, shift_type: v.shift_type, date: v.date, reason: v.reason, staff_id: Number(v.staff),
        lines: lube ? [] : data.nozzles.map(z => ({nozzle_id: z.id, opening: z.reading, closing: n(v['c' + z.id], 1000), test: n(v['t' + z.id], 1000)})),
        items: [],
        float: n(v.float, 100), digital: n(v.digital, 100), expense: n(v.expense, 100), counted: n(v.counted, 100),
        credits: entries(f, 'u'), recoveries: entries(f, 'r'), payments: entries(f, 's')});
      saleId = crypto.randomUUID();
      return r.pending ? 'Manager کی منظوری کے لیے بھیج دی گئی' : `Settled. Sales ${rs(r.sales)}, variance ${rs(r.variance)}`;
    })];
  },
  Subscription: () => {
    const o = billing.org;
    const decide = (id, approve) => async () => { try { await api('account', {action: 'decide', id, approve}); await refresh(); show('Saved'); } catch (e) { show(e.message); } };
    return [stats([['Plan', o.plan], ['Stations', `${o.stations} of ${o.station_limit}`], [o.expired ? 'Expired' : 'Valid until', new Date(o.expires_at).toLocaleDateString('en-PK')]]),
      list('Monthly plans', ['Basic: 1 station, Rs. 1,999', 'Growth: 3 stations, Rs. 4,499', 'Pro: 5 stations, Rs. 7,499', 'Pay by Easypaisa or bank, then send the transaction ID below. Enterprise: 0316-8432329']),
      form('Payment request', [select('plan', 'Plan', ['basic', 'growth', 'pro'].map(x => ({id: x, name: x}))), input('ref', 'Transaction ID', 'text')], async v => { await api('account', {action: 'pay', plan: v.plan, ref: v.ref}); return 'Payment pending approval'; }),
      list('Payment requests', billing.payments.map(p => el('div', {}, el('p', {textContent: `${p.name}: ${p.plan}, ${p.txn_ref}, ${p.status}`}),
        ...(me.platform && p.status === 'pending' ? [el('button', {className: 'btn mr-2', textContent: 'Approve', onclick: decide(p.id, true)}), el('button', {className: 'btn', textContent: 'Reject', onclick: decide(p.id, false)})] : [])))),
      ...(me.platform ? [table('Organizations', ['Name', 'Plan', 'Stations', 'Limit', 'Expires'], billing.orgs.map(x => [x.name, x.plan, String(x.stations), String(x.station_limit), when(x.expires_at)]))] : [])];
  },
  Approvals: () => queue.length ? queue.map(s => {
    const i = s.input, name = id => data.parties.find(p => p.id === id)?.name || id;
    const decide = approve => async () => {
      try { await api('approve', {unit: unit.id, id: s.id, approve, note: reason.value}); await refresh(); show(approve ? 'Approved' : 'Rejected'); } catch (e) { show(e.message); }
    };
    const reason = el('input', {className: 'field', placeholder: 'Reason (needed to reject)', ariaLabel: 'Reason'});
    return list(`${s.staff}, ${when(s.created_at)}`, [`${i.shift_type || 'day'} shift, ${i.date || ''} ${i.reason || ''}`, ...i.lines.map(l => `${data.nozzles.find(z => z.id === l.nozzle_id)?.name}: ${qty(l.opening)} to ${qty(l.closing)}, test ${qty(l.test)}, rate ${rs(l.price)}`),
      ...(i.items || []).map(x => `${data.items.find(z => z.id === x.item_id)?.name}: ${qty(x.qty)}`),
      `Float ${rs(i.float)}, digital ${rs(i.digital)}, expense ${rs(i.expense)}, counted ${rs(i.counted)}`,
      ...[['Udhaar', i.credits], ['Recovery', i.recoveries], ['Payment', i.payments]].flatMap(([t, a]) => (a || []).map(e => `${t} ${name(e.party_id)}: ${rs(e.amount)}`)),
      reason, el('div', {className: 'flex gap-2'}, el('button', {className: 'btn', textContent: 'Approve', onclick: decide(true)}), el('button', {className: 'btn', textContent: 'Reject', onclick: decide(false)}))]);
  }) : [list('Pending shifts', [])],
  Accounts: () => {
    const acc = ['cash', 'bank', 'digital', 'safe'].map(a => ({id: a, name: a}));
    const act = (title, action, fields) => form(title, [...fields, input('amount', 'Amount (Rs.)')].map(x => x), async v => {
      await api('money', {id: opId, unit: unit.id, action, party: Number(v.party || 0), from: v.from || '', to: v.to || '', reason: v.reason || '', amount: n(v.amount, 100)});
      opId = crypto.randomUUID();
    });
    const who = t => select('party', t, of(t));
    return [stats(acc.map(a => [a.name, rs(cash.balances[a.id] || 0)])),
      act('Transfer between accounts', 'transfer', [select('from', 'From', acc), select('to', 'To', acc), input('reason', 'Reason', 'text')]),
      act('Pay supplier', 'pay', [who('supplier'), select('from', 'Paid from', acc)]),
      act('Receive from customer', 'receive', [who('customer'), select('to', 'Received in', acc)]),
      ...(me.owner ? [act('Customer opening udhaar', 'open_party', [who('customer')]), act('Supplier opening payable', 'open_party', [who('supplier')]),
        act('Account opening balance', 'open_account', [select('to', 'Account', acc)]), act('Credit limit (0 = none)', 'limit', [who('customer')])] : []),
      table('Udhaar aging', ['Customer', 'Balance', 'Over 30 days', 'Over 60 days', 'Limit'], cash.aging.map(a => [a.name, rs(a.balance), rs(a.over30), rs(a.over60), a.credit_limit ? rs(a.credit_limit) : '-'])),
      table('Account history', ['Date', 'Account', 'Entry', 'Amount'], cash.entries.map(e => [when(e.created_at), e.account, e.note, rs(e.amount)]))];
  },
  POS: () => {
    const box = el('div', {className: 'space-y-2'});
    const add = () => box.append(el('div', {className: 'grid grid-cols-2 gap-2 pos'}, select('', 'Product', data.items, '', false), input('', 'Quantity', 'number', false)));
    add();
    const sale = form('Counter sale', [box, el('button', {type: 'button', className: 'underline py-2', textContent: 'Add product', onclick: add}), input('discount', 'Discount (Rs.)', 'number', false),
      select('customer', 'Udhaar customer (empty if paid now)', of('customer'), '', false), select('account', 'Paid into', ['cash', 'digital', 'bank'].map(x => ({id: x, name: x})), 'cash')], async (v, f) => {
      const items = [...f.querySelectorAll('.pos')].map(r => ({item_id: Number(r.querySelector('select').value), qty: n(r.querySelector('input').value, 1000)})).filter(x => x.item_id || x.qty);
      const r = await manageOps({action: 'sale', sale: {id: saleId, customer: Number(v.customer || 0), account: v.account, discount: n(v.discount, 100), items}});
      saleId = crypto.randomUUID();
      return `Sale saved: ${rs(r.amount)}`;
    });
    if (me.role === 'salesman') return [sale];
    const back = ops.sales.flatMap(s => s.lines.filter(l => l.left > 0).map(l => ({id: s.id + '|' + l.item, name: `${when(s.created_at)} ${l.name}, ${qty(l.left)} left`})));
    return [sale, form('Return', [select('line', 'Sold item', back), input('qty', 'Return quantity')], async v => {
        const [ref, item] = v.line.split('|');
        const r = await manageOps({action: 'return', ref, id: Number(item), value: n(v.qty, 1000)});
        return `Refund ${rs(r.amount)}`;
      }), table('Recent sales', ['Date', 'By', 'Items', 'Discount', 'Total', 'Refunded'], ops.sales.map(s => [when(s.created_at), s.actor, s.lines.map(l => l.name).join(', '), rs(s.discount), rs(s.total), rs(s.refunded)]))];
  },
  Operations: () => {
    const send = (action, v, value) => manageOps({action, id: Number(v.id), value, text: v.text || '', day: v.day || ''});
    const tanks = data.items.filter(i => i.stock != null);
    return [...(unit.kind === 'cng' ? [] : [form('Tank dip', [select('id', 'Tank', tanks), input('value', 'Measured quantity')], v => send('dip', v, n(v.value, 1000))),
        form('Tank capacity', [select('id', 'Tank', tanks), input('value', 'Capacity')], v => send('capacity', v, n(v.value, 1000))),
        table('Dip history', ['Date', 'Tank', 'Measured', 'Book', 'Difference', 'By'], ops.dips.map(d => [when(d.created_at), d.item, qty(d.measured), qty(d.book), qty(d.measured - d.book), d.actor]))]),
      ...(me.owner && unit.kind !== 'lube' ? [form('Meter reset or replacement', [select('id', 'Nozzle', data.nozzles), input('value', 'New meter reading'), input('text', 'Reason', 'text')], v => send('reset', v, n(v.value, 1000))),
        table('Meter resets', ['Date', 'Nozzle', 'Old', 'New', 'Reason', 'By'], ops.resets.map(x => [when(x.created_at), x.name, qty(x.old_reading), qty(x.new_reading), x.reason, x.actor]))] : []),
      form('Attendance', [select('id', 'Staff', of('staff')), input('day', 'Date', 'date', true, day()), select('text', 'Status', ['present', 'late', 'absent'].map(x => ({id: x, name: x})), 'present')], v => send('attendance', v, 0)),
      table('Attendance this month', ['Staff', 'Present', 'Late', 'Absent'], ops.attendance.map(a => [a.name, String(a.present), String(a.late), String(a.absent)]))];
  },
  Stock: () => [table('Current stock', ['Product', 'Stock', 'Avg cost', 'Sale rate', 'Margin', 'Stock value at cost'],
    data.items.map(i => [i.name, qty(i.stock), i.cost ? rs(i.cost) : 'not set', rs(i.price), i.cost ? rs(i.price - i.cost) : '-', i.cost && i.stock != null ? rs(i.stock * i.cost / 1000) : '-'])),
    ...(unit.kind === 'lube' ? [] : [list('Nozzles', data.nozzles.map(z => `${z.name} (${z.product}): ${qty(z.reading)}`))])],
  Purchases: () => {
    const info = el('p', {className: 'font-bold', role: 'status'});
    const f = form('New purchase', [select('supplier', 'Supplier', of('supplier')), select('item', 'Product', data.items), input('invoice', 'Invoice number', 'text'),
      input('qty', `Quantity (${KINDS[unit.kind][1]})`), input('rate', 'Purchase rate (Rs.)'), input('sale', 'New sale rate (empty keeps current)', 'number', false),
      input('carriage', 'Carriage, paid separately', 'number', false), input('tip', 'Driver tip', 'number', false), info], async v => {
      const r = await api('purchase', {id: purchaseId, unit: unit.id, supplier: Number(v.supplier), item: Number(v.item), invoice: v.invoice, qty: n(v.qty, 1000), rate: n(v.rate, 100), sale_rate: n(v.sale, 100), carriage: n(v.carriage, 100), tip: n(v.tip, 100)});
      purchaseId = crypto.randomUUID();
      return `Saved. Bill ${rs(r.total)}`;
    });
    f.oninput = () => {
      const v = Object.fromEntries(new FormData(f)), i = data.items.find(x => x.id == v.item);
      if (!i) return info.textContent = '';
      const rate = n(v.rate, 100), sale = n(v.sale, 100) || i.price, q = n(v.qty, 1000);
      info.textContent = `Old purchase rate ${i.last_rate ? rs(i.last_rate) : 'none'} | Bill ${rs(q * rate / 1000)}` + (rate ? ` | Margin ${rs(sale - rate)} per unit` : '') + (i.stock == null ? '' : ` | Stock after ${qty(i.stock + q)}`);
    };
    return [f, table('Purchase history', ['Date', 'Supplier', 'Invoice', 'Product', 'Qty', 'Old rate', 'Rate', 'Sale rate', 'Margin', 'Bill', 'Carriage', 'Tip'],
      hist.purchases.map(p => [when(p.created_at), p.supplier, p.invoice, p.item, qty(p.qty), rs(p.old_rate), rs(p.rate), rs(p.sale_rate), rs(p.sale_rate - p.rate), rs(p.total), rs(p.carriage), rs(p.tip)]))];
  },
  History: () => {
    const statement = el('div');
    const pick = select('party', 'Supplier or customer statement', data.parties.filter(p => p.type !== 'staff'), '', false);
    pick.onchange = e => {
      const p = data.parties.find(x => x.id == e.target.value);
      statement.replaceChildren(...(p ? [table(`${p.name}: balance ${rs(p.balance)}`, ['Date', 'Entry', 'Amount'], hist.ledger.filter(l => l.party_id === p.id).map(l => [when(l.created_at), l.note, rs(l.amount)]))] : []));
    };
    return [stats([['Gross margin this month', rs(hist.gross)], ['Expenses this month', rs(hist.spent)], [hist.gross >= hist.spent ? 'Net profit' : 'Net loss', rs(hist.gross - hist.spent)], ['Sales without cost', String(hist.uncosted)], ['Rate gain or loss, listed changes', rs(sum(hist.rates.map(h => ({v: (h.stock || 0) * (h.new_price - h.old_price) / 1000})), 'v'))]]),
      el('div', {className: 'card'}, pick, statement),
      table('Rate changes', ['Date', 'Product', 'Old', 'New', 'Stock then', 'Gain or loss on stock', 'New margin', 'By'],
        hist.rates.map(h => [when(h.created_at), h.item, rs(h.old_price), rs(h.new_price), qty(h.stock), h.stock == null ? '-' : rs(h.stock * (h.new_price - h.old_price) / 1000), h.cost ? rs(h.new_price - h.cost) : '-', h.actor])),
      table('Stock history', ['Date', 'Product', 'Type', 'Change', 'Balance'], hist.stock.map(m => [when(m.created_at), m.item, m.kind, qty(m.qty), qty(m.balance)])),
      table('Expenses', ['Date', 'Head', 'Amount'], hist.expenses.map(x => [when(x.created_at), x.category, rs(x.amount)]))];
  },
  Customers: () => party('customer'), Suppliers: () => party('supplier'),
  Staff: () => {
    const p = of('staff').find(x => x.id === profile);
    if (!p) return [list('Staff', of('staff').map(s => el('button', {className: 'block w-full text-left underline py-2', textContent: `${s.name} (ID ${s.id}, ${s.role}${s.active ? '' : ', disabled'})`, onclick: () => { profile = s.id; render(); }}))),
      form('Add staff profile', staffFields(), async v => { const r = await saveStaff(v); return `Saved. Login Staff ID is ${r.staff_id}`; })];
    const mine = data.shifts.filter(s => s.staff_id === p.id);
    return [el('button', {className: 'btn', textContent: 'Back to staff', onclick: () => { profile = 0; render(); }}),
      stats([['Salary', rs(p.salary)], ['Paid this month', rs(p.paid)], ['Remaining', rs(p.salary - p.paid)], ['Recent variance', rs(sum(mine, 'variance'))]]),
      form('Pay salary or advance', [select('type', 'Type', [{id: 'salary', name: 'Salary'}, {id: 'advance', name: 'Advance'}]), input('amount', 'Amount (Rs.)'), select('account', 'Paid from', ['cash', 'bank', 'digital', 'safe'].map(x => ({id: x, name: x})), 'cash')], v => manage({action: 'pay', account: v.account, party: p.id, type: v.type, amount: n(v.amount, 100)})),
      el('button', {className: 'btn', textContent: 'Print salary slip', onclick: async () => {
        try {
          const a = (await api('ops?unit=' + unit.id)).attendance.find(x => x.name === p.name) || {present: 0, late: 0, absent: 0};
          document.querySelector('.slip')?.remove();
          document.body.append(el('div', {className: 'slip'}, ...[`${unit.station}: salary slip, ${new Date().toLocaleDateString('en-PK', {month: 'long', year: 'numeric'})}`, `Name: ${p.name} (ID ${p.id})`,
            `Monthly salary: ${rs(p.salary)}`, `Paid and advances this month: ${rs(p.paid)}`, `Remaining: ${rs(p.salary - p.paid)}`, `Present ${a.present}, late ${a.late}, absent ${a.absent}`, 'Signature: ______________', 'Developed by Umar Tech Studio · 0316-8432329'].map(t => el('p', {textContent: t}))));
          print();
        } catch (e) { show(e.message); }
      }}),
      list(`${p.name}: shifts`, mine.map(shiftRow)), list('Audit trail', data.audit.filter(a => a.staff_id === p.id).map(a => `${when(a.created_at)} ${a.detail} (by ${a.actor})`)),
      form('Edit profile', [...staffFields(p), input('reason', 'Reason, needed if PIN changes', 'text', false), select('active', 'Account', [{id: '1', name: 'Active'}, {id: '0', name: 'Disabled'}], p.active ? '1' : '0')], v => saveStaff(v, {party: p.id, active: v.active === '1'}))];
  },
  'My record': () => [list('Shift requests', data.requests.map(r => `${when(r.created_at)}: ${r.status}${r.decided_at ? ' by ' + r.decided_by + ', ' + when(r.decided_at) : ''} ${r.note}`)), list('My shifts', data.shifts.map(shiftRow))],
  Settings: () => [...(me.staff ? [form('Change my PIN', [input('pin', 'New PIN', 'password')], async v => { await manage({action: 'mypin', pin: v.pin}); return 'PIN changed'; })] : []),
    ...(me.role === 'salesman' ? [] : [
      ...(me.owner ? [form('Station name', [input('name', 'Name', 'text', true, unit.station)], async v => { await manage({action: 'rename', name: v.name}); await loadMe(); })] : []),
      form('Cash variance limit', [input('limit', 'Flag shifts above (Rs.)', 'number', true, unit.variance_limit / 100)], async v => { await manage({action: 'limit', amount: n(v.limit, 100)}); await loadMe(); }),
      form('Product and rate', [input('name', 'Product name (same name changes the rate)', 'text'), input('price', 'Sale rate (Rs.)'), input('cost', 'Purchase cost of existing stock', 'number', false), ...(unit.kind === 'cng' ? [] : [input('qty', 'Opening stock, new product only', 'number', false)])],
        v => manage({action: 'item', name: v.name, price: n(v.price, 100), qty: n(v.qty, 1000), amount: n(v.cost, 100)})),
      ...(unit.kind === 'lube' ? [] : [form('Add nozzle', [input('name', 'Nozzle name', 'text'), select('item', 'Product', data.items), input('qty', 'Meter reading')],
        v => manage({action: 'nozzle', name: v.name, item: Number(v.item), qty: n(v.qty, 1000)}))])]),
    ...(me.owner ? [el('button', {className: 'btn mr-2', textContent: 'Download backup', onclick: () => api('report?backup=1').then(d => download(`fuelpro-backup-${day()}.json`, 'application/json', JSON.stringify(d))).catch(e => show(e.message))})] : []),
    el('button', {className: 'btn mr-2', textContent: 'Light / Dark', onclick: () => { try { localStorage.setItem('light', document.documentElement.classList.toggle('light') ? '1' : ''); } catch {} }}),
    el('button', {className: 'btn', textContent: 'Sign out', onclick: async () => { await fetch('/api/login', {method: 'DELETE', headers: {'X-App-Key': token}}).catch(() => {}); sessionStorage.clear(); location.reload(); }})],
};
function download(name, type, text) {
  el('a', {href: URL.createObjectURL(new Blob([text], {type})), download: name}).click();
}
function saveCsv(name, heads, rows) {
  const cell = v => '"' + String(v).replace(/^[=+@\t\r]|^-(?![\d.]+$)/, "'$&").replace(/"/g, '""') + '"';
  download(name, 'text/csv', '\ufeff' + [['FuelPro: ' + unit.station + ' ' + KINDS[unit.kind][0], 'Umar Tech Studio 0316-8432329'], heads, ...rows].map(r => r.map(cell).join(',')).join('\n'));
}
const csv = () => saveCsv('shifts.csv', ['Time', 'Salesman', 'Entered by', 'Sales', 'Variance', 'Reversed'], data.shifts.map(s => [when(s.created_at), s.staff, s.entered_by, s.sales / 100, s.variance / 100, s.reversed ? 'yes' : '']));
function table(title, heads, rows) {
  const tr = (cells, tag) => el('tr', {className: 'border-b border-white/20'}, ...cells.map(c => el(tag, {className: 'whitespace-nowrap p-2 text-left', textContent: c})));
  return el('div', {className: 'card'}, el('h3', {className: 'font-bold', textContent: title}),
    rows.length ? el('div', {className: 'overflow-x-auto'}, el('table', {className: 'w-full text-sm'}, tr(heads, 'th'), ...rows.map(r => tr(r, 'td')))) : el('p', {textContent: 'Nothing yet'}));
}
const party = type => [list(type === 'customer' ? 'Customers' : 'Suppliers', of(type).map(p => `${p.name} ${p.phone}: ${rs(p.balance)}`)),
  form('Add ' + type, [input('name', 'Name', 'text'), input('phone', 'Phone', 'tel', false)], v => manage({action: 'party', type, name: v.name, phone: v.phone})),
  form('Edit ' + type, [select('party', 'Record', of(type)), input('name', 'Correct name', 'text'), input('phone', 'Phone', 'tel', false)], v => manage({action: 'editparty', party: Number(v.party), name: v.name, phone: v.phone}))];

const names = () => me.role === 'salesman' ? ['Shift Wizard', ...(unit.kind === 'lube' ? ['POS'] : []), 'My record', 'Settings'] : [...(me.owner ? ['Owner dashboard', 'Subscription'] : []), ...(unit ? ['Dashboard', 'Shift Wizard', 'Approvals', 'Accounts', 'Stock', 'Purchases', 'History', 'Reports', 'Operations', ...(unit.kind === 'lube' ? ['POS'] : []), 'Customers', 'Suppliers', 'Staff', 'Settings'] : [])];
function render() {
  $('#nav').replaceChildren(...names().map(p => el('button', {className: 'whitespace-nowrap rounded-lg px-3 py-2 text-left ' + (p === page ? 'bg-white text-slate-900' : ''), textContent: p, onclick: () => go(p)})));
  $('#view').replaceChildren(el('h2', {className: 'text-2xl font-bold', textContent: page === 'Subscription' ? 'Subscription' : page === 'Owner dashboard' ? 'All stations' : `${unit.station}: ${KINDS[unit.kind][0]}`}), ...pages[page]());
}
async function refresh() {
  if (!names().includes(page)) page = names()[0];
  if (page === 'POS' && unit.kind !== 'lube') page = names()[0];
  if (page === 'Subscription') billing = await api('account');
  data = page === 'Owner dashboard' || page === 'Subscription' ? (page === 'Subscription' ? [] : await api('state?view=owner')) : await api('state?unit=' + unit.id);
  if (me.expired) show('Subscription expired: view only');
  if (page === 'Approvals') queue = await api('approve?unit=' + unit.id);
  if (page === 'Reports') {
    report = await api(`report?unit=${unit.id}&from=${range.from}&to=${range.to}`);
    for (const t of ['customer', 'supplier']) report[t] = report.khata.filter(r => r.type === t);
  }
  if (page === 'Operations' || (page === 'POS' && me.role !== 'salesman')) ops = await api('ops?unit=' + unit.id);
  if (page === 'Accounts') cash = await api('money?unit=' + unit.id);
  if (page === 'Purchases' || page === 'History') hist = await api('history?unit=' + unit.id);
  render();
}
function go(p) { page = p; profile = 0; $('#view').replaceChildren(); refresh().catch(e => show(e.message)); }
async function loadMe() {
  me = await api('state');
  $('#unit').replaceChildren(...me.units.map(u => el('option', {value: u.id, textContent: `${u.station}: ${KINDS[u.kind][0]}`})));
  unit = me.units.find(u => u.id === unit?.id) || me.units[0];
  if (unit) $('#unit').value = unit.id;
}
async function enter() { await loadMe(); sessionStorage.setItem('t', token); $('#auth').classList.add('hidden'); $('#app').classList.remove('hidden'); await refresh(); }
$('#unit').onchange = e => { unit = me.units.find(u => u.id == e.target.value); saleId = crypto.randomUUID(); purchaseId = crypto.randomUUID(); go(page === 'Owner dashboard' ? 'Dashboard' : page); };
const signIn = body => async e => {
  e.preventDefault();
  try { token = (await api('login', body(Object.fromEntries(new FormData(e.target))))).token; await enter(); } catch (x) { show(x.message); }
};
const ownerForm = action => async e => {
  e.preventDefault();
  try {
    const r = await api('account', {action, ...Object.fromEntries(new FormData(e.target))});
    if (!r.token) return show(r.message);
    token = r.token; await enter();
  } catch (x) { show(x.message); }
};
$('#ownerIn').onsubmit = ownerForm('login');
$('#signUp').onsubmit = ownerForm('register');
$('#forgot').onsubmit = ownerForm('forgot');
const [linkKind, linkToken] = location.hash.slice(1).split('=');
if (linkToken) {
  history.replaceState(null, '', location.pathname);
  const use = extra => api('account', {action: linkKind, token: linkToken, ...extra}).then(r => show(r.message)).catch(e => show(e.message));
  if (linkKind === 'verify') use({});
  if (linkKind === 'reset') {
    $('#reset').classList.remove('hidden');
    $('#reset').onsubmit = e => { e.preventDefault(); use({password: new FormData(e.target).get('password')}); };
  }
}
$('#staffIn').onsubmit = signIn(v => ({staff_id: Number(v.staff), pin: v.pin}));
if (token) enter().catch(() => { sessionStorage.clear(); token = null; show('Please sign in again'); });
