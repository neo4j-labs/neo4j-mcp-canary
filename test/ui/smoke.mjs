// Browser smoke test for the configuration web UI (internal/configui).
//
// Builds the server, starts it in HTTP mode with the UI enabled and a config
// file that contains custom tools, then drives the page in headless Chrome.
// Needs a Chrome/Chromium/Edge/Brave binary: set CHROME_PATH or let it look in
// the usual places. With no browser it skips (exit 0) unless REQUIRE_BROWSER=1.

import assert from 'node:assert/strict';
import { execFileSync, spawn } from 'node:child_process';
import fs from 'node:fs';
import net from 'node:net';
import os from 'node:os';
import path from 'node:path';
import { createRequire } from 'node:module';
import { fileURLToPath } from 'node:url';
import puppeteer from 'puppeteer-core';

const axeSource = fs.readFileSync(createRequire(import.meta.url).resolve('axe-core/axe.min.js'), 'utf8');
const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '../..');

function findChrome() {
  const candidates = [
    process.env.CHROME_PATH,
    '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome',
    '/Applications/Brave Browser.app/Contents/MacOS/Brave Browser',
    '/Applications/Microsoft Edge.app/Contents/MacOS/Microsoft Edge',
    '/usr/bin/google-chrome', '/usr/bin/google-chrome-stable', '/usr/bin/chromium', '/usr/bin/chromium-browser',
  ].filter(Boolean);
  return candidates.find((p) => fs.existsSync(p));
}

const freePort = () => new Promise((resolve, reject) => {
  const srv = net.createServer();
  srv.listen(0, '127.0.0.1', () => { const { port } = srv.address(); srv.close(() => resolve(port)); });
  srv.on('error', reject);
});
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));

const chrome = findChrome();
if (!chrome) {
  console.log('SKIP: no Chrome/Chromium found (set CHROME_PATH)');
  process.exit(process.env.REQUIRE_BROWSER === '1' ? 1 : 0);
}

const tmp = fs.mkdtempSync(path.join(os.tmpdir(), 'mcp-ui-smoke-'));
const bin = path.join(tmp, 'neo4j-mcp');
execFileSync('go', ['build', '-o', bin, './cmd/neo4j-mcp'], { cwd: root, stdio: 'inherit' });

const port = await freePort();
const cfg = path.join(tmp, 'config.yaml');
fs.writeFileSync(cfg, `neo4j_uri: bolt://localhost:7687
neo4j_transport_mode: http
neo4j_mcp_http_port: ${port}
neo4j_mcp_http_config_ui: true
neo4j_read_only: true
neo4j_cypher_max_rows: 500
neo4j_mcp_embedding_provider: openai
neo4j_mcp_embedding_configuration: "token=sk-smoke-secret,model=text-embedding-3-small"
custom_tools:
  - name: find-customer
    category: crm
    access: read
    description: Find a customer by email.
    statement: |
      MATCH (c:Customer {email: $email}) RETURN c.name AS name
    parameters:
      - name: email
        type: string
        description: The email address
        required: true
`);

const server = spawn(bin, ['--config-file', cfg], { stdio: ['ignore', 'pipe', 'pipe'] });
let serverLog = '';
server.stdout.on('data', (d) => { serverLog += d; });
server.stderr.on('data', (d) => { serverLog += d; });

const base = `http://127.0.0.1:${port}/config-ui/`;
let browser;
let failed = false;
try {
  for (let i = 0; i < 50; i++) {
    try { if ((await fetch(base)).ok) break; } catch { /* not up yet */ }
    await sleep(100);
    assert.ok(i < 49, 'server did not start:\n' + serverLog);
  }

  browser = await puppeteer.launch({ executablePath: chrome, headless: true, args: ['--no-sandbox'] });
  const page = await browser.newPage();
  await page.setViewport({ width: 1440, height: 1000 });
  const problems = [];
  page.on('console', (m) => { if (['error', 'warning'].includes(m.type())) problems.push(m.text()); });
  page.on('pageerror', (e) => problems.push('pageerror: ' + e.message));
  page.on('dialog', (d) => d.accept());

  const text = (sel) => page.$eval(sel, (e) => e.textContent);
  const step = (name) => console.log('  ✓ ' + name);

  await page.goto(base, { waitUntil: 'networkidle0' });
  await page.waitForSelector('#nav a');

  const nav = await page.$$eval('#nav > *', (els) => els.map((e) => e.textContent));
  assert.ok(nav.some((t) => t.startsWith('Custom tools')), 'nav has Custom tools');
  assert.ok(nav.some((t) => t.startsWith('Review & export')), 'nav has Review & export');
  assert.ok(nav.at(-1).includes('Settings'), 'Settings is last in the nav');
  assert.equal(await page.$('#theme'), null, 'no theme button in the top bar');
  step('nav: groups, Custom tools, Review & export, Settings last');

  const schemaJson = await (await fetch(base + 'schema.json')).text();
  assert.ok(!schemaJson.includes('sk-smoke-secret'), 'schema.json never carries a secret');
  assert.ok(!(await page.content()).includes('sk-smoke-secret'), 'page never shows a secret');
  assert.match(await text('#loaded'), /Started from the running server/, 'preload banner shown');
  assert.match(await text('#loaded'), /Provider settings/, 'banner names the secret that was not loaded');
  assert.equal(await page.$eval('#f-URI', (e) => e.value), 'bolt://localhost:7687', 'URI preloaded');
  assert.equal(await page.$eval('#f-CypherMaxRows', (e) => e.value), '500', 'max rows preloaded');
  assert.ok(await page.$eval('#f-ReadOnly', (e) => e.checked), 'read-only preloaded');
  step('preload: non-secret settings loaded, secrets never sent');
  await page.click('#loaded button');
  assert.equal(await page.$eval('#loaded', (e) => e.hidden), true, 'banner hidden after Start from defaults');
  assert.equal(await page.$eval('#f-CypherMaxRows', (e) => e.value), '', 'defaults restored');
  step('start from defaults clears the preload');

  assert.match(await text('#status'), /3 items need attention/, 'required stdio fields flagged');
  await page.type('#f-URI', 'bolt://localhost:7687');
  await page.type('#f-Username', 'neo4j');
  await page.type('#f-Password', 'secret');
  await page.waitForFunction(() => /need attention|valid/.test(document.querySelector('#status').textContent));
  let preview = await text('#preview');
  assert.match(preview, /neo4j_uri: "bolt:\/\/localhost:7687"/);
  assert.match(preview, /neo4j_password: "\*{8}"/, 'secret masked on screen');
  assert.match(preview, /custom_tools:/, 'existing custom tool exported');
  step('settings produce YAML; secret masked; custom tools included');

  assert.ok(!(await page.$$eval('#nav a', (as) => as.map((e) => e.textContent))).some((t) => t.startsWith('Multi-server')), 'Multi-server hidden in stdio mode');
  assert.equal(await page.$eval('#sec-instances', (e) => e.hidden), true, 'Multi-server section hidden in stdio mode');
  await page.click('input[name=f-TransportMode][value=http]');
  assert.equal(await page.$eval('[data-name=Username]', (e) => e.hidden), true, 'username hidden in http mode');
  assert.equal(await page.$eval('#sec-http', (e) => e.hidden), false, 'HTTP group shown in http mode');
  assert.ok((await page.$$eval('#nav a', (as) => as.map((e) => e.textContent))).some((t) => t.startsWith('Multi-server')), 'Multi-server shown in http mode');
  step('transport switch hides stdio fields and shows HTTP groups');

  await page.click('#tabs [data-id=env]');
  assert.match(await text('#preview'), /export NEO4J_TRANSPORT_MODE=http/);
  await page.click('#tabs [data-id=json]');
  assert.deepEqual(Object.keys(JSON.parse(await text('#preview'))).includes('custom_tools'), true);
  step('env and JSON tabs');

  const options = await page.$$eval('#ct-select option', (o) => o.map((x) => x.textContent));
  assert.match(options[0], /^find-customer — crm, read/);
  assert.ok(options.at(-1).includes('New tool'));
  await page.waitForFunction(() => document.querySelector('#ct-body [role=status]')?.textContent.includes('valid'));
  step('existing custom tool loaded and valid');

  await page.select('#ct-select', 'new');
  await page.type('#ct-name', 'Bad Name');
  await page.type('#ct-stmt', 'RETURN $x');
  await page.waitForFunction(() => /problems?/.test(document.querySelector('#ct-body [role=status]')?.textContent || ''));
  const problemsText = await text('#ct-body [role=status]');
  assert.match(problemsText, /kebab-case/);
  assert.match(problemsText, /references \$x/);
  step('new custom tool is validated by the server');

  await page.evaluate(() => [...document.querySelectorAll('#ct-body button')].find((b) => b.textContent === 'Delete').click());
  await page.waitForFunction(() => document.querySelectorAll('#ct-select option').length === 2);
  step('invalid custom tool deleted');

  await page.evaluate(() => [...document.querySelectorAll('#in-body button')].find((b) => b.textContent === 'Add a server').click());
  assert.equal(await page.$eval('[data-name=URI]', (e) => e.hidden), true, 'single-instance URI hidden once an instance exists');
  assert.equal(await page.$eval('input[name=f-TransportMode][value=stdio]', (e) => e.disabled), true, 'transport locked to http');
  await page.type('#in-name', 'prod');
  await page.type('#in-uri', 'neo4j+s://prod.databases.neo4j.io');
  await page.select('#in-auth', 'basic');
  await page.type('#in-user', 'mcp_service');
  await page.type('#in-pass', 'literal-secret');
  await page.waitForFunction(() => /requires at least one auth.api_keys/.test(document.querySelector('#in-body [role=status]')?.textContent || ''));
  await page.type('#in-keys', '${MCP_PROD_API_KEY}');
  await page.waitForFunction(() => document.querySelector('#in-body [role=status]')?.textContent.includes('valid'));
  step('instance editor: server-side validation, then valid');

  await page.click('#import-btn');
  await page.$eval('#import-text', (e) => {
    e.value = 'neo4j_instances:\n  - name: imported\n    uri: neo4j://x:7687\n    auth:\n      type: basic_passthrough\n  - name: second\n    uri: neo4j://y:7687\n    auth:\n      type: bearer\n      issuer: https://idp/v2.0\n      jwks_uri: https://idp/keys\n      audience: api://x\n';
  });
  await page.click('#import-go');
  await page.waitForFunction(() => document.querySelectorAll('#in-select option').length === 3);
  assert.match((await page.$$eval('#in-select option', (o) => o.map((x) => x.textContent))).join('|'), /imported — basic_passthrough\|second — bearer/);
  step('import reads neo4j_instances from YAML');

  await page.type('#in-name', '-two');
  await page.click('#mask');
  await page.click('#tabs [data-id=yaml]');
  await page.waitForFunction(() => document.querySelector('#status').textContent.includes('valid'));
  const exported = path.join(tmp, 'exported.yaml');
  fs.writeFileSync(exported, await text('#preview'));
  const out = execFileSync(bin, ['--config-file', exported, '--validate-config'], { encoding: 'utf8', env: { ...process.env } });
  assert.match(out, /Configuration is valid/, 'server accepts the exported file');
  step('exported file passes the server\'s --validate-config');

  await page.click('.nav-settings');
  await page.waitForSelector('#settings-dlg[open]');
  await page.evaluate(() => document.querySelector('input[name=theme][value=dark]').click());
  assert.equal(await page.evaluate(() => document.documentElement.dataset.theme), 'dark');
  await page.evaluate(() => document.querySelector('input[name=theme][value=light]').click());
  assert.equal(await page.evaluate(() => document.documentElement.dataset.theme), 'light');
  await page.click('#settings-done');
  assert.equal(await page.evaluate(() => document.activeElement.className), 'nav-settings', 'focus returns to Settings when the dialog closes');
  step('settings dialog switches theme; focus returns on close');

  // Accessibility: expand everything, then run axe in both themes.
  await page.evaluate(() => document.querySelectorAll('.chev[aria-expanded=false]').forEach((c) => c.click()));
  await page.waitForFunction(() => !document.querySelector('#toast').classList.contains('show') && getComputedStyle(document.querySelector('#toast')).opacity === '0');
  await page.evaluate(axeSource); // CDP evaluate, so the page's strict CSP stays in force
  const axeViolations = () => page.evaluate(async () => (await axe.run(document, { runOnly: { type: 'tag', values: ['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa', 'wcag22aa', 'best-practice'] } }))
    .violations.map((v) => v.id + ' (' + v.nodes.length + '): ' + v.nodes.slice(0, 2).map((n) => n.target.join(' ')).join(', ')));
  for (const theme of ['light', 'dark']) {
    await page.evaluate((t) => { document.documentElement.dataset.theme = t; }, theme);
    assert.deepEqual(await axeViolations(), [], 'axe violations in ' + theme + ' theme');
  }
  await page.evaluate(() => { document.documentElement.dataset.theme = 'light'; });
  await page.click('#import-btn');
  assert.deepEqual(await axeViolations(), [], 'axe violations in the import dialog');
  await page.click('#import-cancel');
  step('axe: no violations in light, dark and the import dialog');

  const tip = '[data-name=CypherMaxRows] .tip';
  await page.hover('[data-name=CypherMaxRows] .help button');
  assert.equal(await page.$eval(tip, (e) => getComputedStyle(e).display), 'block', 'tooltip opens on hover');
  await page.keyboard.press('Escape');
  assert.equal(await page.$eval(tip, (e) => getComputedStyle(e).display), 'none', 'Esc dismisses a hovered tooltip');
  assert.equal(await page.$eval('[data-name=CypherMaxRows] .help button', (e) => { const r = e.getBoundingClientRect(); return Math.min(r.width, r.height) >= 24; }), true, 'help target is at least 24px');
  step('tooltips: hover, Esc dismiss, 24px target');

  await page.setViewport({ width: 320, height: 800 });
  assert.equal(await page.evaluate(() => document.documentElement.scrollWidth - innerWidth), 0, 'no horizontal scroll at 320px');
  await page.setViewport({ width: 1440, height: 1000 });
  step('reflow: no horizontal scroll at 320px');

  const body = await (await fetch(base + 'custom-tools/validate', { method: 'POST', body: '{' })).status;
  assert.equal(body, 400, 'malformed validate request rejected');
  assert.equal((await fetch(`http://127.0.0.1:${port}/mcp`, { method: 'POST' })).status, 401, 'MCP route unaffected');
  step('API edge cases; MCP route unaffected');

  assert.deepEqual(problems, [], 'no console errors or warnings');
  step('no console errors');
  console.log('PASS');
} catch (e) {
  failed = true;
  console.error('FAIL:', e.message);
} finally {
  await browser?.close();
  server.kill();
  fs.rmSync(tmp, { recursive: true, force: true });
}
process.exit(failed ? 1 : 0);
