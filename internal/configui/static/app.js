(() => {
'use strict';

const PREFS_KEY = 'mcp-config-prefs';
const DEFAULT_PREFS = { theme: 'system', saveMode: 'download', defaultTab: 'yaml', mask: true, includeDefaults: false,
  expandAdvanced: false, preload: true, bin: 'neo4j-mcp-canary', fileBase: 'neo4j-mcp' };
const prefs = { ...DEFAULT_PREFS };
try { Object.assign(prefs, JSON.parse(localStorage.getItem(PREFS_KEY) || '{}')); } catch { /* storage unavailable */ }
function savePrefs() { try { localStorage.setItem(PREFS_KEY, JSON.stringify(prefs)); } catch { /* storage unavailable */ } }
const bin = () => prefs.bin.trim() || DEFAULT_PREFS.bin;
const base = () => prefs.fileBase.trim().replace(/[\\/:*?"<>|\s]+/g, '-') || DEFAULT_PREFS.fileBase;
const MASK = '********';
const FILE_ONLY_KEYS = ['neo4j_instances', 'custom_tools'];
const PARAM_TYPES = ['string', 'integer', 'number', 'boolean'];

const $ = (sel, root = document) => root.querySelector(sel);
function h(tag, attrs, ...kids) {
  const el = document.createElement(tag);
  for (const [k, v] of Object.entries(attrs || {})) {
    if (v === false || v == null) continue;
    if (k === 'class') el.className = v;
    else if (k.startsWith('on')) el.addEventListener(k.slice(2), v);
    else el.setAttribute(k, v === true ? '' : v);
  }
  for (const kid of kids.flat()) {
    if (kid == null || kid === false) continue;
    el.append(kid.nodeType ? kid : document.createTextNode(kid));
  }
  return el;
}

let schema;
let fields = [];
const byName = {};
const values = {};            // explicit, non-default values only
const touched = new Set();
let showAllErrors = false;
let tab = 'yaml';
let query = '';
const ui = {};                // name -> { root, set(), err, dot, reset }
const sections = {};          // group id -> { root, count, collapsed }
const ins = { items: [], sel: -1, problems: { instances: [], general: [] }, seq: 0, timer: null, ready: false, pending: false };
const MULTI_HIDDEN = new Set(['URI', 'Username', 'Password', 'Database', 'EmbeddingProvider', 'EmbeddingConfiguration']);
const ct = { tools: [], sel: -1, problems: { tools: [], general: [] }, seq: 0, timer: null, loaded: 0, ready: false, pending: false };

const field = (n) => byName[n];
const def = (f) => f.default || '';
const eff = (n) => (values[n] !== undefined ? values[n] : def(field(n)));
const test = (c) => !c || c.equals.includes(eff(c.field));

function groupOf(id) { return schema.groups.find((g) => g.id === id); }
const multi = () => ins.items.length > 0;
const showMulti = () => multi() || eff('TransportMode') === 'http';
function visible(f) {
  if (multi() && MULTI_HIDDEN.has(f.name)) return false;
  return test(groupOf(f.group).showWhen) && test(f.showWhen);
}
function isSecret(f) { return f.type === 'secret'; }

function setValue(name, v) {
  const f = field(name);
  v = (v || '').trim();
  if (v === '' || v === def(f)) delete values[name];
  else values[name] = v;
  touched.add(name);
  update();
}

/* ---------- validation ---------- */

function validate() {
  const errors = {};
  const warnings = [];
  for (const f of fields) {
    if (!visible(f)) continue;
    const v = eff(f.name);
    if ((f.required || (f.group === 'tls' && f.type === 'path')) && v === '') {
      errors[f.name] = f.required ? 'Required.' : 'Required when TLS is enabled.';
      continue;
    }
    if (v === '') continue;
    if (f.type === 'int') {
      if (!/^\d+$/.test(v) || Number(v) > 2147483647) errors[f.name] = 'Enter a whole number, 0 or more.';
      else if (f.name === 'HTTPPort' && (Number(v) < 1 || Number(v) > 65535)) errors[f.name] = 'Port must be between 1 and 65535.';
    } else if (f.type === 'enum' && !f.options.includes(v)) {
      errors[f.name] = 'Choose one of: ' + f.options.join(', ') + '.';
    } else if (f.name === 'EmbeddingConfiguration' && !v.split(',').every((p) => p.includes('='))) {
      errors[f.name] = 'Use key=value pairs separated by commas.';
    }
  }
  if (visible(field('EmbeddingConfiguration')) && eff('EmbeddingConfiguration') === '') {
    errors.EmbeddingConfiguration = 'Required when a provider is set. Keys differ per provider.';
  }
  const http = eff('TransportMode') === 'http';
  if (http && !['127.0.0.1', 'localhost', '::1'].includes(eff('HTTPHost')) && eff('HTTPTLSEnabled') !== 'true') {
    warnings.push('The server will accept connections from other machines without TLS. Credentials would travel unencrypted unless a proxy adds TLS.');
  }
  if (http && eff('HTTPAllowedOrigins').split(',').map((s) => s.trim()).includes('*')) {
    warnings.push('Allowed origins is *, so any website can call this server from a browser.');
  }
  if (eff('ReadOnly') !== 'true' && eff('EnabledTools') === '') {
    warnings.push('Read-only mode is off, so agents can change data. Turn it on unless you need writes.');
  }
  return { errors, warnings };
}

/* ---------- output ---------- */

function entries() {
  const out = [];
  const ordered = schema.groups.flatMap((g) => fields.filter((f) => f.group === g.id));
  for (const f of ordered) {
    if (!visible(f)) continue;
    let v = values[f.name];
    if (v === undefined && showDefaultsOn() && f.default) v = f.default;
    if (v !== undefined) out.push({ f, v });
  }
  return out;
}
const showDefaultsOn = () => $('#defaults').checked;
const typed = (f, v) => (f.type === 'bool' ? v === 'true' : f.type === 'int' ? Number(v) : v);
const shown = (f, v, mask) => (mask && isSecret(f) ? MASK : v);
const sh = (s) => (/^[A-Za-z0-9_@%+=:,./-]+$/.test(s) ? s : "'" + s.replace(/'/g, "'\\''") + "'");

function yamlScalar(f, v, mask) {
  const s = shown(f, v, mask);
  if (f.type === 'bool' || (f.type === 'int' && s === v)) return String(typed(f, s));
  return JSON.stringify(s);
}

function build(fmt, mask) {
  const list = entries();
  if (fmt === 'yaml') {
    const lines = ['# Neo4j MCP server configuration'];
    let last = '';
    for (const { f, v } of list) {
      if (f.group !== last) { lines.push('', '# ' + groupOf(f.group).title); last = f.group; }
      lines.push(f.configKey + ': ' + yamlScalar(f, v, mask));
    }
    if (ins.items.length) lines.push('', '# Multi-server mode', 'neo4j_instances:', ...ins.items.flatMap((i) => instanceYaml(i, mask)));
    if (ct.tools.length) lines.push('', '# Custom tools', 'custom_tools:', ...ct.tools.flatMap(toolYaml));
    return lines.join('\n') + '\n';
  }
  if (fmt === 'json') {
    const o = {};
    for (const { f, v } of list) o[f.configKey] = isSecret(f) && mask ? MASK : typed(f, v);
    if (ins.items.length) o.neo4j_instances = ins.items.map((i) => toServerInstance(i, mask ? 'mask' : 'real'));
    if (ct.tools.length) o.custom_tools = ct.tools.map(toServerTool);
    return JSON.stringify(o, null, 2) + '\n';
  }
  if (fmt === 'env') {
    return list.map(({ f, v }) => 'export ' + f.envVar + '=' + sh(shown(f, v, mask))).join('\n') + (list.length ? '\n' : '');
  }
  if (fmt === 'flags') {
    const envPart = [];
    const flagPart = [];
    for (const { f, v } of list) {
      if (!f.flag || isSecret(f)) envPart.push(f.envVar + '=' + sh(shown(f, v, mask)));
      else flagPart.push('--' + f.flag + '=' + sh(v));
    }
    const parts = [...envPart, bin(), ...flagPart];
    return parts.join(' \\\n  ') + '\n';
  }
  if (fmt === 'client') {
    const server = {};
    if (multi()) {
      const servers = {};
      for (const i of ins.items) servers[i.name || '(unnamed)'] = { url: baseUrl() + '/' + (i.name || '(unnamed)') + '/mcp' };
      return JSON.stringify({ mcpServers: servers }, null, 2) + '\n';
    }
    if (eff('TransportMode') === 'http') {
      server.url = baseUrl() + '/mcp';
    } else {
      server.command = bin();
      const env = {};
      for (const { f, v } of list) env[f.envVar] = shown(f, v, mask);
      server.env = env;
    }
    return JSON.stringify({ mcpServers: { neo4j: server } }, null, 2) + '\n';
  }
  return '';
}

function baseUrl() {
  const tls = eff('HTTPTLSEnabled') === 'true';
  let host = eff('HTTPHost');
  if (host === '0.0.0.0' || host === '::') host = 'localhost';
  return (tls ? 'https' : 'http') + '://' + host + ':' + (eff('HTTPPort') || (tls ? '443' : '80'));
}

const TABS = [
  { id: 'yaml', label: 'Config file', file: () => base() + '.yaml', type: 'text/yaml',
    usage: (f) => 'Save as ' + f + ' and start the server with: ' + bin() + ' --config-file ' + f },
  { id: 'json', label: 'JSON', file: () => base() + '.json', type: 'application/json',
    usage: (f) => 'The same file as JSON. Start with: ' + bin() + ' --config-file ' + f },
  { id: 'env', label: 'Environment', file: () => base() + '.env.sh', type: 'text/x-shellscript',
    usage: () => 'Run these in your shell, or put them in your container or service definition, before starting ' + bin() + '.' },
  { id: 'flags', label: 'Command line', file: () => 'run-' + base() + '.sh', type: 'text/x-shellscript',
    usage: () => 'Secrets and settings without a flag are passed as environment variables so they stay out of the process list.' },
  { id: 'client', label: 'MCP client', file: () => base() + '-client.json', type: 'application/json',
    usage: () => eff('TransportMode') === 'http'
      ? 'Point an MCP client at the server. Most clients also need credentials sent as headers.'
      : 'Add this to your MCP client’s server list (Claude Desktop, VS Code and others use this shape).' },
];

/* ---------- controls ---------- */

function helpTip(f) {
  const rows = [['Env var', f.envVar], ['Flag', f.flag ? '--' + f.flag : 'none'], ['Config key', f.configKey],
    ['Default', f.default || f.defaultText || 'none']];
  const id = 'tip-' + f.name;
  return h('span', { class: 'help' },
    h('button', { type: 'button', 'aria-label': 'Help for ' + f.label, 'aria-describedby': id, onclick: (e) => {
      const wrap = e.currentTarget.parentElement;
      const open = !wrap.classList.contains('open');
      document.querySelectorAll('.help.open').forEach((x) => x.classList.remove('open'));
      wrap.classList.toggle('open', open);
    } }, '?'),
    h('span', { class: 'tip', role: 'tooltip', id },
      h('span', {}, f.help),
      h('dl', {}, rows.flatMap(([k, v]) => [h('dt', {}, k), h('dd', {}, h('code', {}, v))]))));
}

function control(f) {
  const id = 'f-' + f.name;
  const placeholder = f.default || f.example || '';
  const onInput = (e) => setValue(f.name, e.target.value);
  const blur = () => { touched.add(f.name); update(); };

  if (f.type === 'bool') {
    const cb = h('input', { type: 'checkbox', id, role: 'switch', onchange: (e) => setValue(f.name, String(e.target.checked)) });
    const txt = h('span', {});
    return { el: h('label', { class: 'switch' }, cb, h('span', { class: 'track' }), txt),
      set: () => { cb.checked = eff(f.name) === 'true'; txt.textContent = cb.checked ? 'On' : 'Off'; } };
  }
  if (f.type === 'enum') {
    if (f.options.length <= 3 && !f.allowEmpty) {
      const radios = f.options.map((o) => h('input', { type: 'radio', name: id, value: o, onchange: () => setValue(f.name, o) }));
      const el = h('div', { class: 'seg', role: 'radiogroup', 'aria-labelledby': id + '-l' },
        f.options.map((o, i) => h('label', {}, radios[i], o)));
      return { el, set: () => radios.forEach((r) => { r.checked = r.value === eff(f.name); }) };
    }
    const sel = h('select', { id, onchange: onInput },
      f.allowEmpty ? h('option', { value: '' }, 'Not set') : null,
      f.options.map((o) => h('option', { value: o }, o + (o === f.default ? ' (default)' : ''))));
    return { el: sel, set: () => { sel.value = eff(f.name); } };
  }
  if (f.type === 'tools') return toolPicker(f);
  if (f.type === 'categories') return categoryPicker(f);

  const secret = isSecret(f);
  const input = h('input', { type: secret ? 'password' : 'text', id, placeholder, autocomplete: 'off', spellcheck: 'false',
    inputmode: f.type === 'int' ? 'numeric' : false, oninput: onInput, onblur: blur });
  let el = input;
  if (secret) {
    const btn = h('button', { type: 'button', class: 'btn', onclick: () => {
      input.type = input.type === 'password' ? 'text' : 'password';
      btn.textContent = input.type === 'password' ? 'Show' : 'Hide';
    } }, 'Show');
    el = h('div', { class: 'row' }, input, btn);
  }
  return { el, set: () => { input.value = values[f.name] || ''; }, input };
}

function firstSentence(t) {
  const i = t.search(/\.(\s|$)/);
  return i < 0 ? t : t.slice(0, i + 1);
}

function splitList(v) { return v.split(',').map((s) => s.trim()).filter(Boolean); }

function toolPicker(f) {
  const cats = [...new Set(schema.tools.map((t) => t.category))];
  const boxes = [];
  const wrap = h('div', { class: 'pick', id: 'f-' + f.name }, cats.map((c) => {
    const ts = schema.tools.filter((t) => t.category === c);
    const d = h('details', {}, h('summary', {}, c, h('span', { class: 'badge' }, String(ts.length))),
      ts.map((t) => {
        const cb = h('input', { type: 'checkbox', value: t.name, onchange: commit });
        boxes.push(cb);
        return h('label', { class: 'item' + (t.readOnly ? ' ro' : '') }, cb, h('span', {}, t.name), h('small', {}, t.title));
      }));
    return d;
  }));
  if (!boxes.length) wrap.append(h('p', { class: 'empty' }, 'No tool list available.'));
  function commit() { setValue(f.name, boxes.filter((b) => b.checked).map((b) => b.value).join(',')); }
  return { el: wrap, set: () => {
    const on = new Set(splitList(eff(f.name)));
    boxes.forEach((b) => { b.checked = on.has(b.value); });
    wrap.querySelectorAll('details').forEach((d) => { if (d.querySelector('input:checked')) d.open = true; });
  } };
}

function categoryPicker(f) {
  const cats = [...new Set(schema.tools.map((t) => t.category))];
  const boxes = cats.map((c) => h('input', { type: 'checkbox', value: c, onchange: commit }));
  function commit() { setValue(f.name, boxes.filter((b) => b.checked).map((b) => b.value).join(',')); }
  return { el: h('div', { class: 'cats', id: 'f-' + f.name }, boxes.map((b, i) => h('label', { class: 'check' }, b, cats[i]))),
    set: () => { const on = new Set(splitList(eff(f.name))); boxes.forEach((b) => { b.checked = on.has(b.value); }); } };
}

/* ---------- rendering ---------- */

function renderForm() {
  const form = $('#groups');
  form.textContent = '';
  for (const g of schema.groups) {
    const gf = fields.filter((f) => f.group === g.id);
    const count = h('span', { class: 'tag' });
    const chev = h('button', { type: 'button', class: 'chev', 'aria-expanded': String(!g.advanced), 'aria-label': (g.advanced ? 'Expand ' : 'Collapse ') + g.title, onclick: () => toggle(g.id) }, g.advanced ? '▸' : '▾');
    const body = h('div', { class: 'fields', id: 'sec-' + g.id + '-body' });
    const root = h('section', { class: 'section' + (g.advanced ? ' collapsed' : ''), id: 'sec-' + g.id, 'aria-labelledby': 'sec-' + g.id + '-h' },
      h('header', {}, h('div', { class: 'grow' }, h('h2', { id: 'sec-' + g.id + '-h' }, g.title), h('p', {}, g.description)),
        g.advanced ? h('span', { class: 'tag' }, 'Advanced') : null, count, chev),
      body);
    sections[g.id] = { root, count, chev, body };
    for (const f of gf) {
      const c = control(f);
      const dot = h('span', { class: 'dot', 'aria-hidden': 'true', hidden: true });
      const reset = h('button', { type: 'button', class: 'link', hidden: true, 'aria-label': 'Reset ' + f.label + ' to its default', onclick: () => { delete values[f.name]; update(); } }, 'Reset');
      const err = h('p', { class: 'err-text', id: 'err-' + f.name, hidden: true });
      const meta = h('div', { class: 'meta' }, h('code', {}, f.envVar));
      const labelEl = f.type === 'tools' || f.type === 'categories' || (f.type === 'enum' && f.options.length <= 3 && !f.allowEmpty)
        ? h('span', { class: 'name', id: 'f-' + f.name + '-l' }, f.label)
        : h('label', { for: 'f-' + f.name, id: 'f-' + f.name + '-l' }, f.label);
      const secretSet = !!(schema.current && schema.current.secretsSet && schema.current.secretsSet.includes(f.name));
      const row = h('div', { class: 'field', 'data-name': f.name },
        h('div', {}, h('div', { class: 'lbl' }, labelEl, f.required ? h('span', { class: 'tag req' }, 'Required') : null, helpTip(f), dot, reset),
          h('p', { class: 'desc' }, firstSentence(f.help)), meta),
        h('div', { class: 'ctl' }, c.el, secretSet ? h('p', { class: 'hint' }, 'The running server has a value for this. It is not shown; enter it again if you need it in your output.') : null, err));
      if (c.input) c.input.setAttribute('aria-describedby', 'err-' + f.name);
      if (f.required && c.input) c.input.setAttribute('aria-required', 'true');
      body.append(row);
      ui[f.name] = { root: row, set: c.set, err, dot, reset, input: c.input };
    }
    form.append(root);
  }
  form.append(h('p', { class: 'empty', id: 'none', hidden: true }, 'No settings match your search.'));
}

function toggle(id, force) {
  const s = sections[id];
  if (!s.chev) return;
  const collapsed = force !== undefined ? !force : !s.root.classList.contains('collapsed');
  s.root.classList.toggle('collapsed', collapsed);
  s.chev.setAttribute('aria-expanded', String(!collapsed));
  s.chev.setAttribute('aria-label', (collapsed ? 'Expand ' : 'Collapse ') + groupOf(id).title);
  s.chev.textContent = collapsed ? '▸' : '▾';
}

function matches(f) {
  if (!query) return true;
  return [f.label, f.help, f.envVar, f.flag, f.configKey, groupOf(f.group).title].join(' ').toLowerCase().includes(query);
}

function update() {
  const { errors, warnings } = validate();
  const errCount = {};
  const modCount = {};
  let anyShown = false;
  for (const g of schema.groups) {
    const s = sections[g.id];
    let shownFields = 0;
    for (const f of fields.filter((x) => x.group === g.id)) {
      const u = ui[f.name];
      const vis = visible(f);
      const match = matches(f);
      u.root.hidden = !(vis && match);
      u.root.classList.toggle('match', !!query && match);
      if (vis && match) shownFields++;
      u.set();
      const mod = values[f.name] !== undefined;
      u.dot.hidden = !mod; u.reset.hidden = !mod;
      if (vis && mod) modCount[g.id] = (modCount[g.id] || 0) + 1;
      const msg = vis ? errors[f.name] : '';
      if (msg && vis) errCount[g.id] = (errCount[g.id] || 0) + 1;
      const showErr = msg && (showAllErrors || touched.has(f.name));
      u.err.hidden = !showErr; u.err.textContent = showErr ? msg : '';
      const inp = u.input || u.root.querySelector('input,select');
      if (inp && inp.type !== 'checkbox' && inp.type !== 'radio') inp.setAttribute('aria-invalid', showErr ? 'true' : 'false');
    }
    const gv = test(g.showWhen) && shownFields > 0;
    s.root.hidden = !gv;
    if (gv) anyShown = true;
    if (query && gv) toggle(g.id, true);
    s.count.textContent = modCount[g.id] ? modCount[g.id] + ' changed' : '';
    s.count.hidden = !modCount[g.id];
  }
  $('#none').hidden = anyShown;
  ui.TransportMode.root.querySelectorAll('input').forEach((i) => { i.disabled = multi(); });
  const mn = $('#multi-note');
  if (mn) mn.hidden = !multi();
  sections.instances.root.hidden = !showMulti();
  renderNav(errCount, modCount, Object.keys(errors).length + customProblemCount() + instProblemCount() ? h('span', { class: 'badge err', title: 'Needs attention' }, String(Object.keys(errors).length + customProblemCount() + instProblemCount())) : null);
  renderStatus(errors, warnings);
  renderCustomSummary();
  renderLoaded();
  renderOutput();
}

function renderNav(errCount, modCount, reviewBadge) {
  const nav = $('#nav');
  const active = nav.querySelector('[aria-current=true]');
  const activeId = active ? active.dataset.id : '';
  nav.textContent = '';
  let advHeader = false;
  for (const g of schema.groups) {
    if (!test(g.showWhen)) continue;
    if (g.advanced && !advHeader) { nav.append(h('span', { class: 'adv' }, 'Advanced')); advHeader = true; }
    const n = errCount[g.id] ? h('span', { class: 'badge err', title: 'Needs attention' }, String(errCount[g.id]))
      : modCount[g.id] ? h('span', { class: 'badge mod', title: 'Changed' }, String(modCount[g.id])) : null;
    nav.append(h('a', { href: '#sec-' + g.id, 'data-id': g.id, 'aria-current': g.id === activeId ? 'true' : false,
      onclick: (e) => { e.preventDefault(); toggle(g.id, true); sections[g.id].root.scrollIntoView(); } }, h('span', {}, g.title), n));
  }
  const ctProblems = customProblemCount();
  const inProblems = instProblemCount();
  nav.append(h('span', { class: 'sep' }));
  for (const [id, title, badge] of [
    showMulti() ? ['instances', 'Multi-server', inProblems ? h('span', { class: 'badge err', title: 'Needs attention' }, String(inProblems)) : ins.items.length ? h('span', { class: 'badge mod' }, String(ins.items.length)) : null] : null,
    ['custom', 'Custom tools', ctProblems ? h('span', { class: 'badge err', title: 'Needs attention' }, String(ctProblems)) : ct.tools.length ? h('span', { class: 'badge mod' }, String(ct.tools.length)) : null],
    ['review', 'Review & export', reviewBadge],
  ].filter(Boolean)) {
    nav.append(h('a', { href: '#sec-' + id, 'data-id': id, 'aria-current': id === activeId ? 'true' : false,
      onclick: (e) => { e.preventDefault(); sections[id].root.scrollIntoView(); } }, h('span', {}, title), badge));
  }
  nav.append(h('button', { type: 'button', class: 'nav-settings', onclick: openSettings }, h('span', { class: 'gear', 'aria-hidden': 'true' }, '⚙'), 'Settings'));
}

function renderStatus(errors, warnings) {
  const st = $('#status');
  const sig = JSON.stringify([errors, warnings, customProblemList(), instProblemList()]);
  if (st.dataset.sig === sig) return;
  st.dataset.sig = sig;
  const names = Object.keys(errors);
  const cps = customProblemList();
  const ips = instProblemList();
  const total = names.length + cps.length + ips.length;
  st.textContent = '';
  st.classList.toggle('bad', total > 0);
  if (!total) {
    st.append('Configuration is valid.');
  } else {
    st.append(total === 1 ? '1 item needs attention' : total + ' items need attention',
      h('ul', {}, names.map((n) => h('li', {}, h('button', { type: 'button', class: 'link', onclick: () => jump(n) }, field(n).label), ': ', errors[n])),
        ips.map((p) => h('li', {}, h('button', { type: 'button', class: 'link', onclick: () => jumpInstance(p.index) }, 'Server ' + (p.name || '(unnamed)')), ': ', p.msg)),
        cps.map((p) => h('li', {}, h('button', { type: 'button', class: 'link', onclick: () => jumpTool(p.index) }, 'Custom tool ' + (p.name || '(unnamed)')), ': ', p.msg))));
  }
  let w = $('#warns');
  if (w) w.remove();
  if (warnings.length) {
    st.after(h('div', { class: 'warns', id: 'warns' }, warnings.map((m) => h('p', {}, m))));
  }
}

function jump(name) {
  touched.add(name);
  const g = field(name).group;
  toggle(g, true);
  update();
  const u = ui[name];
  u.root.scrollIntoView({ block: 'center' });
  const inp = u.root.querySelector('input,select');
  if (inp) inp.focus({ preventScroll: true });
}

function renderOutput() {
  const t = TABS.find((x) => x.id === tab);
  $('#tabs').querySelectorAll('button').forEach((b) => b.setAttribute('aria-selected', String(b.dataset.id === tab)));
  $('#usage').textContent = t.usage(t.file()) + ((ct.tools.length || multi()) && ['env', 'flags'].includes(tab) || (ct.tools.length && tab === 'client')
    ? ' Your ' + (multi() ? 'servers' + (ct.tools.length ? ' and custom tools' : '') : 'custom tools') + ' are not included: they can only be defined in a config file.' : '');
  $('#preview').textContent = build(tab, $('#mask').checked) || '(nothing set yet)';
  const hasSecret = entries().some(({ f }) => isSecret(f)) || ins.items.some(instanceHasLiteralSecret);
  $('#secret-note').hidden = !hasSecret;
  $('#secret-note').textContent = tab === 'yaml' || tab === 'json'
    ? 'This file contains a secret in plain text. Restrict its permissions, keep it out of version control, or supply that value as an environment variable instead.'
    : 'Copied and downloaded output contains your real secret values.';
}

/* ---------- actions ---------- */

function toast(msg) {
  const t = $('#toast');
  t.textContent = msg;
  t.classList.add('show');
  clearTimeout(toast.id);
  toast.id = setTimeout(() => t.classList.remove('show'), 2200);
}

function guard() {
  const { errors } = validate();
  if (Object.keys(errors).length || customProblemCount() || instProblemCount()) {
    showAllErrors = true;
    update();
    toast('Output generated with unresolved issues');
  }
}

async function copy() {
  guard();
  const text = build(tab, false);
  try {
    await navigator.clipboard.writeText(text);
  } catch {
    const ta = h('textarea', { style: 'position:fixed;opacity:0' });
    ta.value = text;
    document.body.append(ta);
    ta.select();
    document.execCommand('copy');
    ta.remove();
  }
  toast('Copied to clipboard');
}

const DB = 'mcp-config-ui';
function idb() {
  return new Promise((res, rej) => {
    const r = indexedDB.open(DB, 1);
    r.onupgradeneeded = () => r.result.createObjectStore('kv');
    r.onsuccess = () => res(r.result);
    r.onerror = () => rej(r.error);
  });
}
async function idbGet(k) { const d = await idb(); return new Promise((res) => { const q = d.transaction('kv').objectStore('kv').get(k); q.onsuccess = () => res(q.result); q.onerror = () => res(undefined); }); }
async function idbSet(k, v) { const d = await idb(); return new Promise((res, rej) => { const tx = d.transaction('kv', 'readwrite'); if (v === undefined) tx.objectStore('kv').delete(k); else tx.objectStore('kv').put(v, k); tx.oncomplete = res; tx.onerror = () => rej(tx.error); }); }

const canPickFolder = typeof window.showDirectoryPicker === 'function';
const canAskWhere = typeof window.showSaveFilePicker === 'function';

function browserDownload(name, text, type) {
  const url = URL.createObjectURL(new Blob([text], { type }));
  const a = h('a', { href: url, download: name });
  document.body.append(a);
  a.click();
  a.remove();
  URL.revokeObjectURL(url);
  toast('Downloaded ' + name);
}

async function saveFile(name, text, type) {
  if (prefs.saveMode === 'folder') {
    try {
      const dir = await idbGet('dir');
      if (!dir) throw new Error('no folder chosen');
      if ((await dir.queryPermission({ mode: 'readwrite' })) !== 'granted' && (await dir.requestPermission({ mode: 'readwrite' })) !== 'granted') {
        throw new Error('permission denied');
      }
      let exists = true;
      try { await dir.getFileHandle(name); } catch { exists = false; }
      if (exists && !confirm(name + ' already exists in ' + dir.name + '. Replace it?')) return;
      const w = await (await dir.getFileHandle(name, { create: true })).createWritable();
      await w.write(text);
      await w.close();
      toast('Saved ' + name + ' to ' + dir.name);
      return;
    } catch (e) {
      toast('Could not save to your folder (' + e.message + '); downloading instead');
    }
  } else if (prefs.saveMode === 'ask' && canAskWhere) {
    try {
      const fh = await showSaveFilePicker({ suggestedName: name });
      const w = await fh.createWritable();
      await w.write(text);
      await w.close();
      toast('Saved ' + fh.name);
    } catch (e) {
      if (e.name !== 'AbortError') toast('Could not save: ' + e.message);
    }
    return;
  }
  browserDownload(name, text, type);
}

function download() {
  guard();
  const t = TABS.find((x) => x.id === tab);
  return saveFile(t.file(), build(tab, false), t.type);
}

function parseConfig(text) {
  const out = {};
  const unsupported = [];
  text = text.trim();
  if (text.startsWith('{')) {
    for (const [k, v] of Object.entries(JSON.parse(text))) {
      if (FILE_ONLY_KEYS.includes(k.toLowerCase())) unsupported.push(k);
      else out[k.toLowerCase()] = v == null ? '' : String(v);
    }
    return { out, unsupported };
  }
  for (const raw of text.split(/\r?\n/)) {
    if (!raw.trim() || raw.trim().startsWith('#')) continue;
    const m = /^([A-Za-z0-9_.-]+)\s*:\s*(.*)$/.exec(raw);
    if (!m || /^\s/.test(raw)) continue;
    let v = m[2].trim();
    if (/^(["']).*\1/.test(v)) v = v.slice(1, v.lastIndexOf(v[0]));
    else v = v.replace(/\s+#.*$/, '');
    const key = m[1].toLowerCase();
    if (FILE_ONLY_KEYS.includes(key)) unsupported.push(m[1]);
    else out[key] = v;
  }
  return { out, unsupported };
}

async function doImport() {
  const msg = $('#import-msg');
  let parsed;
  try {
    parsed = parseConfig($('#import-text').value);
  } catch (e) {
    msg.textContent = 'Could not read that: ' + e.message;
    return;
  }
  const keyed = {};
  for (const f of fields) { keyed[f.configKey] = f; keyed[f.envVar.toLowerCase()] = f; }
  const next = {};
  const unknown = [];
  for (const [k, v] of Object.entries(parsed.out)) {
    const f = keyed[k];
    if (!f) { unknown.push(k); continue; }
    const val = f.type === 'bool' ? String(/^(true|1|yes|on)$/i.test(v)) : v;
    if (val !== '' && val !== def(f)) next[f.name] = val;
  }
  let imported = null;
  const text = $('#import-text').value;
  if (parsed.unsupported.includes('custom_tools') || parsed.unsupported.some((k) => k.toLowerCase() === 'custom_tools')) {
    try {
      imported = await importBlock(text, 'custom_tools', 'custom-tools/parse', fromServerTool);
    } catch (e) {
      msg.textContent = 'Could not read custom_tools: ' + e.message;
      return;
    }
    parsed.unsupported = parsed.unsupported.filter((k) => k.toLowerCase() !== 'custom_tools');
  }
  let importedInst = null;
  if (parsed.unsupported.some((k) => k.toLowerCase() === 'neo4j_instances')) {
    try {
      importedInst = await importBlock(text, 'neo4j_instances', 'instances/parse', fromServerInstance);
    } catch (e) {
      msg.textContent = 'Could not read neo4j_instances: ' + e.message;
      return;
    }
    parsed.unsupported = parsed.unsupported.filter((k) => k.toLowerCase() !== 'neo4j_instances');
  }
  if (!Object.keys(next).length && !parsed.unsupported.length && !imported && !importedInst) {
    msg.textContent = 'No known settings found. Keys look like neo4j_uri or neo4j_read_only.';
    return;
  }
  for (const k of Object.keys(values)) delete values[k];
  Object.assign(values, next);
  if (imported) { ct.tools = imported; ct.sel = imported.length ? 0 : -1; renderCustom(); validateTools(); }
  if (importedInst) {
    ins.items = importedInst; ins.sel = importedInst.length ? 0 : -1;
    if (importedInst.length) values.TransportMode = 'http';
    renderInstances(); validateInstances();
  }
  showAllErrors = true;
  $('#import-dlg').close();
  update();
  const notes = [];
  if (parsed.unsupported.length) notes.push(parsed.unsupported.join(', ') + ' was skipped');
  if (unknown.length) notes.push(unknown.length + ' unknown key' + (unknown.length > 1 ? 's' : '') + ' skipped');
  toast('Imported ' + Object.keys(next).length + ' settings' + (imported ? ', ' + imported.length + ' custom tools' : '') + (importedInst ? ', ' + importedInst.length + ' servers' : '') + (notes.length ? '; ' + notes.join('; ') : ''));
}

function trackNav() {
  let pending = false;
  addEventListener('scroll', () => {
    if (pending) return;
    pending = true;
    requestAnimationFrame(() => {
      pending = false;
      let cur = '';
      for (const id of [...schema.groups.map((g) => g.id), 'instances', 'custom', 'review']) {
        const s = sections[id].root;
        if (!s.hidden && s.getBoundingClientRect().top < 140) cur = id;
      }
      document.querySelectorAll('#nav a').forEach((a) => a.setAttribute('aria-current', String(a.dataset.id === cur)));
    });
  }, { passive: true });
}

const dark = matchMedia('(prefers-color-scheme: dark)');
function applyTheme() {
  const t = prefs.theme === 'system' ? (dark.matches ? 'dark' : 'light') : prefs.theme;
  document.documentElement.dataset.theme = t;
}
dark.addEventListener('change', applyTheme);

/* ---------- settings ---------- */

async function folderName() {
  try { const d = await idbGet('dir'); return d ? d.name : ''; } catch { return ''; }
}

function renderSettings() {
  const body = $('#settings-body');
  body.textContent = '';
  const row = (label, hint, control, id) => h('div', { class: 'srow' },
    h('div', {}, h('div', { class: 'lbl' }, h('label', { for: id, id: id + '-l' }, label)), h('p', { class: 'desc' }, hint)), h('div', { class: 'ctl' }, control));
  const seg = (name, options, current, onpick, id) => h('div', { class: 'seg', role: 'radiogroup', 'aria-labelledby': id + '-l' },
    options.map(([v, label, disabled]) => h('label', { class: disabled ? 'dis' : '' }, h('input', { type: 'radio', name, value: v, checked: current === v, disabled: disabled || false,
      onchange: () => onpick(v) }), label)));
  const sw = (key, apply) => {
    const cb = h('input', { type: 'checkbox', role: 'switch', checked: !!prefs[key], onchange: (e) => { prefs[key] = e.target.checked; savePrefs(); apply(); } });
    return h('label', { class: 'switch' }, cb, h('span', { class: 'track' }), h('span', {}, prefs[key] ? 'On' : 'Off'));
  };
  const text = (key, ph, id) => {
    const el = h('input', { type: 'text', id, placeholder: ph, autocomplete: 'off', spellcheck: 'false' });
    el.value = prefs[key] === DEFAULT_PREFS[key] ? '' : prefs[key];
    el.addEventListener('input', () => { prefs[key] = el.value || DEFAULT_PREFS[key]; savePrefs(); update(); });
    return el;
  };

  const folderLine = h('p', { class: 'hint' });
  const folderBtns = h('div', { class: 'row' });
  const paintFolder = async () => {
    const name = await folderName();
    folderLine.textContent = !canPickFolder ? 'Choosing a folder needs a Chromium-based browser (Chrome, Edge, Brave) on localhost or HTTPS.'
      : name ? 'Folder: ' + name + '. Files with the same name are replaced after you confirm.' : 'No folder chosen yet.';
    folderBtns.textContent = '';
    if (canPickFolder) {
      folderBtns.append(h('button', { type: 'button', class: 'btn', onclick: async () => {
        try { await idbSet('dir', await showDirectoryPicker({ mode: 'readwrite', id: 'mcp-config' })); } catch (e) { if (e.name !== 'AbortError') toast(e.message); return; }
        prefs.saveMode = 'folder'; savePrefs(); renderSettings();
      } }, name ? 'Change folder…' : 'Choose folder…'));
      if (name) folderBtns.append(h('button', { type: 'button', class: 'btn danger', onclick: async () => { await idbSet('dir'); if (prefs.saveMode === 'folder') prefs.saveMode = 'download'; savePrefs(); renderSettings(); } }, 'Forget folder'));
    }
  };

  body.append(
    h('h3', {}, 'Appearance'),
    row('Theme', 'System follows your operating system and changes with it.',
      seg('theme', [['light', 'Light'], ['dark', 'Dark'], ['system', 'System']], prefs.theme, (v) => { prefs.theme = v; savePrefs(); applyTheme(); }, 'set-theme'), 'set-theme'),
    row('Start from the running server', 'Fill in the settings this server runs with, except secrets. Applies when the page loads and on Reset all.',
      sw('preload', () => { renderSettings(); }), 'set-preload'),
    row('Expand advanced sections', 'Open HTTP authentication, per-request tool selection and similar sections when the page loads.',
      sw('expandAdvanced', () => { for (const g of schema.groups) if (g.advanced) toggle(g.id, prefs.expandAdvanced); renderSettings(); }), 'set-adv'),

    h('h3', {}, 'Saving files'),
    row('Default save location', 'Where Download puts the file.',
      seg('save', [['download', 'Browser downloads'], ['ask', 'Ask each time', !canAskWhere], ['folder', 'A chosen folder', !canPickFolder]], prefs.saveMode,
        (v) => { prefs.saveMode = v; savePrefs(); renderSettings(); }, 'set-save'), 'set-save'),
    h('div', { class: 'srow' }, h('div', {}), h('div', { class: 'ctl' }, folderLine, folderBtns)),
    row('File name', 'Base name for downloaded files, for example neo4j-mcp gives neo4j-mcp.yaml.', text('fileBase', DEFAULT_PREFS.fileBase, 'set-base'), 'set-base'),

    h('h3', {}, 'Output defaults'),
    row('Starting format', 'Which tab Review & export opens on.',
      h('select', { id: 'set-tab', onchange: (e) => { prefs.defaultTab = e.target.value; tab = e.target.value; savePrefs(); update(); } },
        TABS.map((t) => h('option', { value: t.id, selected: prefs.defaultTab === t.id }, t.label))), 'set-tab'),
    row('Hide secrets on screen', 'Mask passwords and tokens in the preview. Copy and Download still use the real values.',
      sw('mask', () => { $('#mask').checked = prefs.mask; update(); renderSettings(); }), 'set-mask'),
    row('Include default values', 'Write every setting, even those left at their default.',
      sw('includeDefaults', () => { $('#defaults').checked = prefs.includeDefaults; update(); renderSettings(); }), 'set-defs'),
    row('Server command', 'Used in the command line, MCP client and usage hints. Change it if you run the binary under another name or path.', text('bin', DEFAULT_PREFS.bin, 'set-bin'), 'set-bin'),

    h('div', { class: 'srow end' }, h('button', { type: 'button', class: 'btn danger', onclick: async () => {
      Object.assign(prefs, DEFAULT_PREFS); savePrefs(); await idbSet('dir');
      applyTheme(); $('#mask').checked = prefs.mask; $('#defaults').checked = prefs.includeDefaults; tab = prefs.defaultTab;
      renderSettings(); update(); toast('Settings reset');
    } }, 'Reset settings')));
  paintFolder();
}

function openSettings() { renderSettings(); $('#settings-dlg').showModal(); }

/* ---------- custom tools ---------- */

function blankTool() { return { name: '', description: '', category: '', access: 'read', statement: '', params: [], touched: false, loaded: false }; }
function blankParam() { return { name: '', type: 'string', description: '', required: false, enumText: '', defaultText: '' }; }

function fromServerTool(t) {
  return { name: t.name || '', description: t.description || '', category: t.category || '', access: t.access || 'read',
    statement: t.statement || '', touched: true, loaded: true,
    params: (t.parameters || []).map((p) => ({ name: p.name || '', type: p.type || 'string', description: p.description || '',
      required: !!p.required, enumText: (p.enum || []).join(', '), defaultText: p.default == null ? '' : String(p.default) })) };
}

function coerce(type, v) {
  if (type === 'integer' || type === 'number') { const n = Number(v); return v !== '' && Number.isFinite(n) ? n : v; }
  if (type === 'boolean') return v === 'true' ? true : v === 'false' ? false : v;
  return v;
}

function toServerTool(t) {
  const o = { name: t.name, description: t.description, category: t.category, access: t.access, statement: t.statement.trim() };
  if (t.params.length) {
    o.parameters = t.params.map((p) => {
      const q = { name: p.name, type: p.type, description: p.description };
      if (p.required) q.required = true;
      const en = p.enumText.split(',').map((x) => x.trim()).filter(Boolean);
      if (en.length) q.enum = en.map((x) => coerce(p.type, x));
      if (p.defaultText !== '') q.default = coerce(p.type, p.defaultText);
      return q;
    });
  }
  return o;
}

function yamlStr(s, indent) {
  if (!s.includes('\n')) return JSON.stringify(s);
  return '|-\n' + s.split('\n').map((l) => (l ? indent + '  ' + l : '')).join('\n');
}

function toolYaml(t) {
  const o = toServerTool(t);
  const i = '      ';
  const lines = ['  - name: ' + JSON.stringify(o.name), '    description: ' + yamlStr(o.description, '    '),
    '    category: ' + JSON.stringify(o.category), '    access: ' + o.access, '    statement: ' + yamlStr(o.statement, '    ')];
  if (o.parameters) {
    lines.push('    parameters:');
    for (const p of o.parameters) {
      lines.push('      - name: ' + JSON.stringify(p.name), i + '  type: ' + p.type, i + '  description: ' + yamlStr(p.description, i + '  '));
      if (p.required) lines.push(i + '  required: true');
      if (p.enum) lines.push(i + '  enum: ' + JSON.stringify(p.enum));
      if (p.default !== undefined) lines.push(i + '  default: ' + JSON.stringify(p.default));
    }
  }
  return lines;
}

function customProblemCount() { return ct.problems.tools.reduce((n, p) => n + (p ? p.length : 0), 0) + ct.problems.general.length; }
function customProblemList() {
  return ct.problems.tools.flatMap((ps, index) => (ps || []).map((msg) => ({ index, name: (ct.tools[index] || {}).name, msg })));
}

function validateTools() {
  clearTimeout(ct.timer);
  const seq = ++ct.seq;
  ct.pending = true;
  ct.timer = setTimeout(async () => {
    if (!ct.tools.length) { ct.pending = false; ct.problems = { tools: [], general: [] }; update(); renderCustomProblems(); return; }
    try {
      const res = await fetch('custom-tools/validate', { method: 'POST', headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(ct.tools.map(toServerTool)) });
      if (!res.ok || seq !== ct.seq) return;
      ct.problems = await res.json();
      ct.ready = true;
      ct.pending = false;
    } catch { return; }
    refreshSelect();
    renderCustomProblems();
    update();
  }, 250);
}

function customChanged() {
  ct.tools[ct.sel].touched = true;
  refreshSelect();
  validateTools();
  update();
}

async function importBlock(text, key, endpoint, convert) {
  text = text.trim();
  let body;
  if (text.startsWith('{')) {
    const o = JSON.parse(text);
    const k = Object.keys(o).find((x) => x.toLowerCase() === key);
    body = JSON.stringify({ [key]: o[k] });
  } else {
    const lines = text.split(/\r?\n/);
    const startIdx = lines.findIndex((l) => new RegExp('^' + key + '\\s*:', 'i').test(l));
    let endIdx = lines.findIndex((l, i) => i > startIdx && /^[A-Za-z_]/.test(l));
    if (endIdx < 0) endIdx = lines.length;
    body = lines.slice(startIdx, endIdx).join('\n');
  }
  const res = await fetch(endpoint, { method: 'POST', body });
  if (!res.ok) throw new Error((await res.text()).trim());
  return (await res.json()).map(convert);
}

function toolLabel(t, i) {
  const bad = (ct.problems.tools[i] || []).length ? '  ⚠' : '';
  return (t.name || '(unnamed)') + ' — ' + (t.category || 'no category') + ', ' + t.access + bad;
}

let ctEls = {};

function refreshSelect() {
  if (!ctEls.sel) return;
  [...ctEls.sel.options].forEach((o, i) => { if (ct.tools[i]) o.textContent = toolLabel(ct.tools[i], i); });
}

function renderCustomSummary() {
  const tag = $('#ct-tag');
  tag.hidden = !ct.tools.length;
  tag.textContent = ct.tools.length + (ct.tools.length === 1 ? ' tool' : ' tools') + (ct.loaded ? ' · ' + ct.loaded + ' from server config' : '');
}

function renderCustomProblems() {
  if (!ctEls.problems) return;
  const t = ct.tools[ct.sel];
  const ps = t ? (ct.problems.tools[ct.sel] || []) : [];
  ctEls.problems.textContent = '';
  ctEls.problems.className = '';
  if (!t || !(t.touched || t.loaded)) return;
  if (ps.length) {
    ctEls.problems.className = 'ct-problems';
    ctEls.problems.append(ps.length === 1 ? '1 problem' : ps.length + ' problems', h('ul', {}, ps.map((m) => h('li', {}, m.replace(/^custom_tools\[\d+\] \([^)]*\): /, '')))));
  } else if (ct.ready && !ct.pending) {
    ctEls.problems.className = 'ct-ok';
    ctEls.problems.textContent = 'This tool is valid.';
  }
}

function selectTool(i) { ct.sel = i; renderCustom(); }

function jumpTool(i) { selectTool(i); sections.custom.root.scrollIntoView(); }

function addTool(base) {
  const t = base || blankTool();
  ct.tools.push(t);
  selectTool(ct.tools.length - 1);
  validateTools();
  update();
  const n = $('#ct-name');
  if (n) n.focus();
}

function renderCustom() {
  const body = $('#ct-body');
  body.textContent = '';
  ctEls = {};
  renderCustomSummary();

  if (!ct.tools.length) {
    body.append(h('div', { class: 'ct-empty' },
      h('p', {}, 'No custom tools yet. A custom tool gives the model a named, parameterised Cypher statement, so it never writes the Cypher itself.'),
      h('button', { type: 'button', class: 'btn primary', onclick: () => addTool() }, 'Create a custom tool')));
    ctEls = {};
    return;
  }
  if (ct.sel < 0 || ct.sel >= ct.tools.length) ct.sel = 0;
  const t = ct.tools[ct.sel];

  const sel = h('select', { id: 'ct-select', 'aria-label': 'Custom tool', onchange: (e) => {
    if (e.target.value === 'new') addTool(); else selectTool(Number(e.target.value));
  } }, ct.tools.map((x, i) => h('option', { value: String(i) }, toolLabel(x, i))), h('option', { value: 'new' }, '＋ New tool…'));
  sel.value = String(ct.sel);
  body.append(h('div', { class: 'ct-bar' }, h('label', { for: 'ct-select' }, 'Tool'), sel,
    h('button', { type: 'button', class: 'btn', onclick: () => addTool() }, 'New'),
    h('button', { type: 'button', class: 'btn', onclick: () => {
      const copy = JSON.parse(JSON.stringify(t)); copy.name = t.name ? t.name + '-copy' : ''; copy.loaded = false; copy.touched = true; addTool(copy);
    } }, 'Duplicate'),
    h('button', { type: 'button', class: 'btn danger', onclick: () => {
      if (t.loaded && !confirm('Remove ' + (t.name || 'this tool') + ' from the configuration you are building?')) return;
      ct.tools.splice(ct.sel, 1); ct.problems.tools.splice(ct.sel, 1); ct.sel = Math.min(ct.sel, ct.tools.length - 1);
      renderCustom(); validateTools(); update();
    } }, 'Delete')));
  ctEls.sel = sel;
  ctEls.problems = h('div', { role: 'status' });
  body.append(ctEls.problems);

  const text = (label, key, opts = {}) => {
    const el = opts.area ? h('textarea', { id: opts.id, rows: opts.rows || 3, spellcheck: 'false', placeholder: opts.ph || '' })
      : h('input', { type: 'text', id: opts.id, placeholder: opts.ph || '', autocomplete: 'off', spellcheck: 'false' });
    el.value = t[key];
    el.addEventListener('input', () => { t[key] = el.value; customChanged(); });
    return h('div', { class: 'field' }, h('div', {}, h('div', { class: 'lbl' }, h('label', { for: el.id }, label)), h('p', { class: 'desc' }, opts.hint || '')), h('div', { class: 'ctl' }, el));
  };
  const f = h('div', {});
  f.append(
    text('Name', 'name', { id: 'ct-name', ph: 'find-customer', hint: 'Lower-case kebab-case. Must not match a built-in tool.' }),
    text('Category', 'category', { id: 'ct-cat', ph: 'crm', hint: 'Your own label, usable in the tool-category setting. Not a built-in category.' }),
    h('div', { class: 'field' }, h('div', {}, h('div', { class: 'lbl' }, h('span', { class: 'name', id: 'ct-acc-l' }, 'Access')),
      h('p', { class: 'desc' }, 'readwrite tools are removed by read-only mode.')),
      h('div', { class: 'ctl' }, h('div', { class: 'seg', role: 'radiogroup', 'aria-labelledby': 'ct-acc-l' },
        ['read', 'readwrite'].map((a) => h('label', {}, h('input', { type: 'radio', name: 'ct-acc', value: a, checked: t.access === a,
          onchange: () => { t.access = a; customChanged(); } }), a))))),
    text('Description', 'description', { id: 'ct-desc', area: true, rows: 3, hint: 'Shown to the model. Say what it does, when to use it, and what it returns.' }),
    text('Statement', 'statement', { id: 'ct-stmt', area: true, rows: 7, ph: 'MATCH (c:Customer {email: $email})\nRETURN c.name AS name', hint: 'Cypher. Write $name for each parameter.' }));

  const plist = h('div', { class: 'ct-params' });
  const renderParams = () => {
    plist.textContent = '';
    t.params.forEach((p, i) => plist.append(paramCard(t, p, i, renderParams)));
    if (!t.params.length) plist.append(h('p', { class: 'hint' }, 'No parameters. Add one for each $name in the statement.'));
  };
  renderParams();
  f.append(h('div', { class: 'field' }, h('div', {}, h('div', { class: 'lbl' }, h('span', { class: 'name' }, 'Parameters')),
    h('p', { class: 'desc' }, 'Values the model supplies, bound to the $name of the same name.')),
    h('div', { class: 'ctl' }, plist, h('div', { class: 'row' },
      h('button', { type: 'button', class: 'btn', onclick: () => { t.params.push(blankParam()); renderParams(); customChanged(); } }, 'Add parameter'),
      h('button', { type: 'button', class: 'btn', title: 'Declare every $name in the statement that has no parameter yet', onclick: () => {
        const have = new Set(t.params.map((p) => p.name));
        const code = t.statement.replace(/'(?:[^'\\]|\\.)*'|"(?:[^"\\]|\\.)*"|`[^`]*`|\/\/[^\n]*|\/\*[\s\S]*?\*\//g, ' ');
        for (const m of code.matchAll(/\$([A-Za-z_][A-Za-z0-9_]*)/g)) {
          if (!have.has(m[1])) { have.add(m[1]); t.params.push({ ...blankParam(), name: m[1] }); }
        }
        renderParams(); customChanged();
      } }, 'Add from statement')))));
  body.append(f);
  renderCustomProblems();
}

function paramCard(t, p, i, rerender) {
  const input = (key, ph, extra = {}) => {
    const el = h('input', { type: 'text', placeholder: ph, autocomplete: 'off', spellcheck: 'false', 'aria-label': 'Parameter ' + (i + 1) + ' ' + (extra.label || key).toLowerCase().replace(/^parameter /, '') });
    el.value = p[key];
    el.addEventListener('input', () => { p[key] = el.value; customChanged(); });
    return el;
  };
  const type = h('select', { 'aria-label': 'Parameter ' + (i + 1) + ' type', onchange: (e) => { p.type = e.target.value; customChanged(); } },
    PARAM_TYPES.map((x) => h('option', { value: x }, x)));
  type.value = p.type;
  const req = h('input', { type: 'checkbox', onchange: (e) => { p.required = e.target.checked; customChanged(); } });
  req.checked = p.required;
  return h('div', { class: 'param' },
    h('div', { class: 'top' }, h('strong', {}, 'Parameter ' + (i + 1)),
      h('button', { type: 'button', class: 'btn sm danger', 'aria-label': 'Remove parameter ' + (i + 1), onclick: () => { t.params.splice(i, 1); rerender(); customChanged(); } }, 'Remove')),
    h('div', { class: 'grid2' }, h('div', {}, h('small', {}, 'Name'), input('name', 'email', { label: 'Parameter name' })), h('div', {}, h('small', {}, 'Type'), type)),
    h('div', {}, h('small', {}, 'Description (required)'), input('description', 'The customer’s email address', { label: 'Parameter description' })),
    h('div', { class: 'grid3' },
      h('div', {}, h('small', {}, 'Allowed values (comma separated, optional)'), input('enumText', 'bronze, silver, gold', { label: 'Allowed values' })),
      h('div', {}, h('small', {}, 'Default (optional)'), input('defaultText', '', { label: 'Default value' }))),
    h('label', { class: 'check' }, req, 'Required (the model must supply it unless a default is set)'));
}


/* ---------- running server's settings ---------- */

let loadedShown = false;
let loadedCount = 0;

// Values equal to a default are left unset, as for any other input. A port
// equal to the one the TLS setting implies is the server's own default, not
// something its operator chose.
function applyCurrent() {
  loadedCount = 0;
  const cur = schema.current;
  if (!cur || !prefs.preload) return;
  const tls = cur.values.HTTPTLSEnabled === 'true';
  for (const [name, val] of Object.entries(cur.values)) {
    if (!byName[name] || val === '' || val === def(byName[name])) continue;
    if (name === 'HTTPPort' && val === (tls ? '443' : '80')) continue;
    values[name] = val;
    loadedCount++;
  }
}

function startFromServer() {
  for (const k of Object.keys(values)) delete values[k];
  applyCurrent();
  loadedShown = !!(schema.current && prefs.preload);
}

function renderLoaded() {
  const el = $('#loaded');
  const cur = schema.current;
  el.textContent = '';
  el.hidden = !(cur && loadedShown);
  if (el.hidden) return;
  const label = (n) => byName[n] ? byName[n].label : n;
  const notes = [];
  if (cur.secretsSet && cur.secretsSet.length) notes.push('Secrets are never loaded. Set on the server, so enter again if needed: ' + cur.secretsSet.map(label).join(', ') + '.');
  if (cur.withheld && cur.withheld.length) notes.push(cur.withheld.map(label).join(', ') + ' was not loaded because it contains credentials.');
  if (cur.instanceCount) notes.push('This server has ' + cur.instanceCount + ' server' + (cur.instanceCount === 1 ? '' : 's') + ' in multi-server mode. They hold secrets, so use Import file to edit them.');
  el.append(h('div', { class: 'grow' },
    h('strong', {}, loadedCount ? 'Started from the running server: ' + loadedCount + ' setting' + (loadedCount === 1 ? '' : 's') + ' differ from the defaults.' : 'Started from the running server: every setting is at its default.'),
    notes.map((n) => h('p', {}, n))),
  h('button', { type: 'button', class: 'btn', onclick: () => {
    for (const k of Object.keys(values)) delete values[k];
    touched.clear();
    loadedShown = false;
    update();
    toast('Starting from the defaults');
  } }, 'Start from defaults'));
}

/* ---------- instances (multi-instance mode) ---------- */

const AUTH_TYPES = [
  ['basic_passthrough', 'Client’s own Neo4j login (basic_passthrough)', 'Each client sends its own Neo4j username and password as HTTP Basic Auth, and the server forwards them. Nothing is stored here.'],
  ['basic', 'Shared service account (basic)', 'The server connects with one stored account. Clients must present an API key, so keep the key list short and rotate it.'],
  ['bearer', 'Bearer token from your identity provider (bearer)', 'The server verifies the client’s token (issuer, audience, signature, expiry) and forwards it to Neo4j.'],
];
const EMB_PROVIDERS = ['openai', 'azure-openai', 'vertexai', 'bedrock-titan'];
const EMB_OPTIONAL = { openai: ['baseUrl'], vertexai: ['apiKey', 'token'] };
const EMB_SECRET = new Set(['token', 'apiKey', 'secretAccessKey']);
const hasRef = (v) => /\$\{[A-Za-z_][A-Za-z0-9_]*\}/.test(v);

function blankInstance() {
  return { name: '', uri: '', database: '', authType: 'basic_passthrough', username: '', password: '', apiKeysText: '', issuer: '', jwksUri: '', audience: '',
    embOn: false, embProvider: 'openai', emb: {}, touched: false, loaded: false };
}

function fromServerInstance(i) {
  const a = i.auth || {};
  const e = i.embedding;
  return { name: i.name || '', uri: i.uri || '', database: i.database && i.database !== 'neo4j' ? i.database : '', authType: a.type || 'basic_passthrough',
    username: a.username || '', password: a.password || '', apiKeysText: (a.api_keys || []).join('\n'), issuer: a.issuer || '', jwksUri: a.jwks_uri || '', audience: a.audience || '',
    embOn: !!e, embProvider: e ? e.provider : 'openai', emb: e ? { ...(e.configuration || {}) } : {}, touched: true, loaded: true };
}

// mode: 'real' keeps values, 'mask' hides literal secrets (${VAR} references stay visible),
// 'redact' replaces every secret, for validation requests, so no secret is sent.
function toServerInstance(i, mode) {
  const sec = (v) => (!v ? v : mode === 'redact' ? 'redacted' : mode === 'mask' && !hasRef(v) ? MASK : v);
  const o = { name: i.name, uri: i.uri };
  if (i.database) o.database = i.database;
  const auth = { type: i.authType };
  if (i.authType === 'basic') {
    if (i.username) auth.username = i.username;
    if (i.password) auth.password = sec(i.password);
    const keys = i.apiKeysText.split('\n').map((k) => k.trim()).filter(Boolean);
    if (keys.length) auth.api_keys = keys.map(sec);
  } else if (i.authType === 'bearer') {
    if (i.issuer) auth.issuer = i.issuer;
    if (i.jwksUri) auth.jwks_uri = i.jwksUri;
    if (i.audience) auth.audience = i.audience;
  }
  o.auth = auth;
  if (i.embOn) {
    const conf = {};
    for (const [k, v] of Object.entries(i.emb)) if (v !== '') conf[k] = EMB_SECRET.has(k) ? sec(v) : v;
    o.embedding = { provider: i.embProvider, configuration: conf };
  }
  return o;
}

function instanceHasLiteralSecret(i) {
  const o = toServerInstance(i, 'real');
  const vals = [o.auth.password, ...(o.auth.api_keys || []), ...Object.entries((o.embedding || {}).configuration || {}).filter(([k]) => EMB_SECRET.has(k)).map(([, v]) => v)];
  return vals.some((v) => v && !hasRef(v));
}

function instanceYaml(i, mask) {
  const o = toServerInstance(i, mask ? 'mask' : 'real');
  const q = JSON.stringify;
  const lines = ['  - name: ' + q(o.name), '    uri: ' + q(o.uri)];
  if (o.database) lines.push('    database: ' + q(o.database));
  lines.push('    auth:');
  for (const [k, v] of Object.entries(o.auth)) {
    if (Array.isArray(v)) lines.push('      ' + k + ':', ...v.map((x) => '        - ' + q(x)));
    else lines.push('      ' + k + ': ' + (k === 'type' ? v : q(v)));
  }
  if (o.embedding) {
    lines.push('    embedding:', '      provider: ' + o.embedding.provider, '      configuration:');
    for (const [k, v] of Object.entries(o.embedding.configuration)) lines.push('        ' + k + ': ' + q(v));
  }
  return lines;
}

function instProblemCount() { return ins.problems.instances.reduce((n, p) => n + (p ? p.length : 0), 0); }
function instProblemList() {
  return ins.problems.instances.flatMap((ps, index) => (ps || []).map((msg) => ({ index, name: (ins.items[index] || {}).name, msg })));
}

function validateInstances() {
  clearTimeout(ins.timer);
  const seq = ++ins.seq;
  ins.pending = true;
  ins.timer = setTimeout(async () => {
    if (!ins.items.length) { ins.pending = false; ins.problems = { instances: [], general: [] }; update(); renderInstProblems(); return; }
    try {
      const res = await fetch('instances/validate', { method: 'POST', headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(ins.items.map((i) => toServerInstance(i, 'redact'))) });
      if (!res.ok || seq !== ins.seq) return;
      ins.problems = await res.json();
      ins.ready = true;
      ins.pending = false;
    } catch { return; }
    refreshInstSelect();
    renderInstProblems();
    update();
  }, 250);
}

function instChanged() {
  ins.items[ins.sel].touched = true;
  refreshInstSelect();
  updateInstUrl();
  validateInstances();
  update();
}

let insEls = {};

function instLabel(i, idx) {
  const bad = (ins.problems.instances[idx] || []).length ? '  ⚠' : '';
  return (i.name || '(unnamed)') + ' — ' + i.authType + bad;
}

function refreshInstSelect() {
  if (!insEls.sel) return;
  [...insEls.sel.options].forEach((o, i) => { if (ins.items[i]) o.textContent = instLabel(ins.items[i], i); });
}

function updateInstUrl() {
  if (!insEls.url) return;
  const i = ins.items[ins.sel];
  insEls.url.textContent = baseUrl() + '/' + (i.name || '<name>') + '/mcp';
}

function renderInstSummary() {
  const tag = $('#in-tag');
  tag.hidden = !ins.items.length;
  tag.textContent = ins.items.length + (ins.items.length === 1 ? ' server' : ' servers');
}

function renderInstProblems() {
  if (!insEls.problems) return;
  const i = ins.items[ins.sel];
  const ps = i ? (ins.problems.instances[ins.sel] || []) : [];
  insEls.problems.textContent = '';
  insEls.problems.className = '';
  if (!i || !(i.touched || i.loaded)) return;
  if (ps.length) {
    insEls.problems.className = 'ct-problems';
    insEls.problems.append(ps.length === 1 ? '1 problem' : ps.length + ' problems', h('ul', {}, ps.map((m) => h('li', {}, m))));
  } else if (ins.ready && !ins.pending) {
    insEls.problems.className = 'ct-ok';
    insEls.problems.textContent = 'This server is valid.';
  }
}

function selectInstance(i) { ins.sel = i; renderInstances(); }
function jumpInstance(i) { selectInstance(i); sections.instances.root.scrollIntoView(); }

function addInstance(base) {
  ins.items.push(base || blankInstance());
  if (ins.items.length === 1 && eff('TransportMode') !== 'http') values.TransportMode = 'http';
  selectInstance(ins.items.length - 1);
  validateInstances();
  update();
  const n = $('#in-name');
  if (n) n.focus();
}

function renderInstances() {
  const body = $('#in-body');
  body.textContent = '';
  insEls = {};
  renderInstSummary();

  if (!ins.items.length) {
    body.append(h('div', { class: 'ct-empty' },
      h('p', {}, 'One MCP server, several Neo4j databases. Each server you add gets its own URL (/<name>/mcp) and its own login method, and replaces the single connection settings.'),
      h('p', { class: 'hint' }, 'To edit servers you already have, use Import file. The multi-server definitions of the running server are not loaded here because they hold resolved secrets.'),
      h('button', { type: 'button', class: 'btn primary', onclick: () => addInstance() }, 'Add a server')));
    return;
  }
  if (ins.sel < 0 || ins.sel >= ins.items.length) ins.sel = 0;
  const t = ins.items[ins.sel];

  const sel = h('select', { id: 'in-select', 'aria-label': 'Server', onchange: (e) => {
    if (e.target.value === 'new') addInstance(); else selectInstance(Number(e.target.value));
  } }, ins.items.map((x, i) => h('option', { value: String(i) }, instLabel(x, i))), h('option', { value: 'new' }, '＋ New server…'));
  sel.value = String(ins.sel);
  body.append(h('div', { class: 'ct-bar' }, h('label', { for: 'in-select' }, 'Server'), sel,
    h('button', { type: 'button', class: 'btn', onclick: () => addInstance() }, 'New'),
    h('button', { type: 'button', class: 'btn', onclick: () => {
      const copy = JSON.parse(JSON.stringify(t)); copy.name = t.name ? t.name + '-copy' : ''; copy.loaded = false; copy.touched = true; addInstance(copy);
    } }, 'Duplicate'),
    h('button', { type: 'button', class: 'btn danger', onclick: () => {
      if (t.loaded && !confirm('Remove ' + (t.name || 'this server') + ' from the configuration you are building?')) return;
      ins.items.splice(ins.sel, 1); ins.problems.instances.splice(ins.sel, 1); ins.sel = Math.min(ins.sel, ins.items.length - 1);
      renderInstances(); validateInstances(); update();
    } }, 'Delete')));
  insEls.sel = sel;
  insEls.problems = h('div', { role: 'status' });
  body.append(insEls.problems);

  const row = (label, hint, control, id) => h('div', { class: 'field' },
    h('div', {}, h('div', { class: 'lbl' }, h('label', { for: id }, label)), h('p', { class: 'desc' }, hint || '')), h('div', { class: 'ctl' }, control));
  const input = (id, get, set, ph, secret) => {
    const el = h('input', { type: secret ? 'password' : 'text', id, placeholder: ph || '', autocomplete: 'off', spellcheck: 'false' });
    el.value = get();
    el.addEventListener('input', () => { set(el.value); instChanged(); });
    if (!secret) return el;
    const btn = h('button', { type: 'button', class: 'btn', onclick: () => { el.type = el.type === 'password' ? 'text' : 'password'; btn.textContent = el.type === 'password' ? 'Show' : 'Hide'; } }, 'Show');
    return h('div', { class: 'row' }, el, btn);
  };
  const prop = (key) => [() => t[key], (v) => { t[key] = v; }];
  const refTip = 'Tip: write ${VAR} to read the value from an environment variable instead of storing the secret in the file. The server will not start if that variable is unset.';

  const f = h('div', {});
  insEls.url = h('code', {});
  f.append(
    row('Name', 'Becomes the URL path clients connect to. Letters, digits, - and _.', h('div', {}, input('in-name', ...prop('name'), 'prod'), h('p', { class: 'hint' }, 'Clients connect at ', insEls.url)), 'in-name'),
    row('URI', 'Bolt or neo4j URI of this database.', input('in-uri', ...prop('uri'), 'neo4j+s://prod.databases.neo4j.io'), 'in-uri'),
    row('Database', 'Leave empty for neo4j.', input('in-db', ...prop('database'), 'neo4j'), 'in-db'));

  const authDesc = h('p', { class: 'hint' }, AUTH_TYPES.find((a) => a[0] === t.authType)[2]);
  const authSel = h('select', { id: 'in-auth', onchange: (e) => { t.authType = e.target.value; instChanged(); renderInstances(); } },
    AUTH_TYPES.map(([v, label]) => h('option', { value: v }, label)));
  authSel.value = t.authType;
  f.append(row('Authentication', 'How clients prove who they are.', h('div', {}, authSel, authDesc), 'in-auth'));

  if (t.authType === 'basic') {
    f.append(
      row('Username', 'The shared service account.', input('in-user', ...prop('username'), 'mcp_service'), 'in-user'),
      row('Password', refTip, input('in-pass', ...prop('password'), '${NEO4J_PROD_PASSWORD}', true), 'in-pass'));
    const keys = h('textarea', { id: 'in-keys', rows: 3, spellcheck: 'false', placeholder: '${MCP_PROD_API_KEY}' });
    keys.value = t.apiKeysText;
    keys.addEventListener('input', () => { t.apiKeysText = keys.value; instChanged(); });
    f.append(row('API keys', 'One per line. A client sends one of them in the ' + (eff('HTTPAPIKeyHeaderName') || 'X-Neo4j-MCP-Api-Key') + ' header. ' + refTip, keys, 'in-keys'));
  } else if (t.authType === 'bearer') {
    f.append(
      row('Issuer', 'The identity provider that signs the tokens.', input('in-iss', ...prop('issuer'), 'https://login.microsoftonline.com/xxxx/v2.0'), 'in-iss'),
      row('JWKS URI', 'Where the provider publishes its signing keys.', input('in-jwks', ...prop('jwksUri'), 'https://login.microsoftonline.com/xxxx/discovery/v2.0/keys'), 'in-jwks'),
      row('Audience', 'The audience claim the token must carry.', input('in-aud', ...prop('audience'), 'api://neo4j-mcp'), 'in-aud'));
  }

  const embCb = h('input', { type: 'checkbox', id: 'in-emb', role: 'switch', checked: t.embOn, onchange: (e) => { t.embOn = e.target.checked; instChanged(); renderInstances(); } });
  f.append(row('Embeddings', 'Let set-vector-property turn text into a vector for this server.',
    h('label', { class: 'switch' }, embCb, h('span', { class: 'track' }), h('span', {}, t.embOn ? 'On' : 'Off')), 'in-emb'));
  if (t.embOn) {
    const prov = h('select', { id: 'in-prov', onchange: (e) => { t.embProvider = e.target.value; instChanged(); renderInstances(); } }, EMB_PROVIDERS.map((p) => h('option', { value: p }, p)));
    prov.value = t.embProvider;
    f.append(row('Provider', t.embProvider === 'openai' ? 'Called directly by this server; baseUrl can point at a local OpenAI-compatible server.' : 'Generated by Neo4j’s own GenAI plugin.', prov, 'in-prov'));
    const required = schema.embeddingProviders[t.embProvider] || [];
    const optional = EMB_OPTIONAL[t.embProvider] || [];
    const known = new Set([...required, ...optional]);
    for (const k of [...required, ...optional]) {
      const need = t.embProvider === 'vertexai' && (k === 'apiKey' || k === 'token') ? 'One of apiKey or token is required.' : required.includes(k) ? 'Required.' : 'Optional.';
      f.append(row(k, need + (EMB_SECRET.has(k) ? ' ' + refTip : ''),
        input('in-e-' + k, () => t.emb[k] || '', (v) => { t.emb[k] = v; }, '', EMB_SECRET.has(k)), 'in-e-' + k));
    }
    const extra = Object.keys(t.emb).filter((k) => !known.has(k) && t.emb[k] !== '');
    if (extra.length) f.append(h('p', { class: 'hint' }, 'Also kept from the imported file: ' + extra.join(', ') + '.'));
  }
  body.append(f);
  updateInstUrl();
  renderInstProblems();
}

/* ---------- boot ---------- */

async function boot() {
  applyTheme();
  tab = prefs.defaultTab;
  $('#mask').checked = prefs.mask;
  $('#defaults').checked = prefs.includeDefaults;

  try {
    schema = await (await fetch('schema.json')).json();
  } catch {
    $('#form').append(h('p', { class: 'empty' }, 'Could not load the settings schema.'));
    return;
  }
  fields = schema.fields;
  fields.forEach((f) => { byName[f.name] = f; });

  renderForm();
  startFromServer();
  if (prefs.expandAdvanced) for (const g of schema.groups) if (g.advanced) toggle(g.id, true);
  sections.instances = { root: $('#sec-instances') };
  sections.custom = { root: $('#sec-custom') };
  sections.review = { root: $('#sec-review') };
  ct.tools = schema.customTools.map(fromServerTool);
  ct.loaded = ct.tools.length;
  ct.sel = ct.tools.length ? 0 : -1;
  renderCustom();
  validateTools();
  renderInstances();
  const note = h('p', { class: 'hint', id: 'multi-note', hidden: true }, 'Fixed to http while servers are defined in Multi-server: they are served over HTTP only.');
  ui.TransportMode.root.querySelector('.ctl').append(note);
  $('#tabs').append(...TABS.map((t) => h('button', { type: 'button', role: 'tab', 'data-id': t.id, onclick: () => { tab = t.id; update(); } }, t.label)));
  $('#search').addEventListener('input', (e) => { query = e.target.value.trim().toLowerCase(); update(); });
  $('#mask').addEventListener('change', update);
  $('#defaults').addEventListener('change', update);
  $('#copy').addEventListener('click', copy);
  $('#download').addEventListener('click', download);
  $('#reset-all').addEventListener('click', () => {
    touched.clear(); showAllErrors = false;
    startFromServer();
    ct.tools = schema.customTools.map(fromServerTool); ct.sel = ct.tools.length ? 0 : -1;
    ins.items = []; ins.sel = -1; ins.problems = { instances: [], general: [] };
    renderInstances(); renderCustom(); validateTools();
    update();
    toast(schema.current && prefs.preload ? 'Reset to the running server’s settings' : 'Reset to defaults');
  });
  $('#import-btn').addEventListener('click', () => { $('#import-msg').textContent = ''; $('#import-dlg').showModal(); });
  $('#import-cancel').addEventListener('click', () => $('#import-dlg').close());
  $('#settings-done').addEventListener('click', () => $('#settings-dlg').close());
  $('#import-go').addEventListener('click', () => doImport());
  $('#import-file').addEventListener('change', async (e) => {
    const file = e.target.files[0];
    if (file) $('#import-text').value = await file.text();
  });
  document.addEventListener('keydown', (e) => {
    if (e.key === 'Escape') {
      document.querySelectorAll('.help.open').forEach((x) => x.classList.remove('open'));
      document.body.classList.add('no-tips');
    }
    if (e.key === '/' && !/INPUT|TEXTAREA|SELECT/.test(document.activeElement.tagName)) { e.preventDefault(); $('#search').focus(); }
  });
  document.addEventListener('mouseover', (e) => { if (e.target.closest('.help')) document.body.classList.remove('no-tips'); });
  document.addEventListener('focusin', (e) => { if (e.target.closest('.help')) document.body.classList.remove('no-tips'); });
  document.addEventListener('click', (e) => { if (!e.target.closest('.help')) document.querySelectorAll('.help.open').forEach((x) => x.classList.remove('open')); });
  $('#settings-dlg').addEventListener('close', () => $('.nav-settings')?.focus());
  trackNav();
  update();
}

boot();
})();
