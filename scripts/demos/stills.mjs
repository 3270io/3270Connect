/* The console screenshots in docs/assets/dashboard.
 *
 * Like console-tour, nothing is staged: a real sample host, a real console and
 * a real load run started from the browser, so the numbers are that run's.
 *
 *   scripts/demos/prepare.sh && cd scripts/demos && node stills.mjs
 *
 * Set CHROMIUM_PATH to use a Chromium already on the machine, as record.mjs does.
 * Needs ports 3270 (the sample host load-test.json names) and 8146 free.
 */
import { spawn, execFileSync } from 'node:child_process';
import fs from 'node:fs/promises';
import os from 'node:os';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { chromium } from 'playwright';

const HERE = path.dirname(fileURLToPath(import.meta.url));
const BUILD = path.join(HERE, 'build');
const OUT = path.resolve(HERE, '../../docs/assets/dashboard');
const PORT = 8146;
const URL = `http://127.0.0.1:${PORT}/dashboard`;
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));

const state = await fs.mkdtemp(path.join(os.tmpdir(), '3270connect-stills-'));
const children = [];
function start(args) {
  const child = spawn('./3270Connect', args, {
    cwd: BUILD, detached: true, stdio: 'ignore',
    env: { ...process.env, XDG_CONFIG_HOME: state, DASHBOARD_BIND: '127.0.0.1' },
  });
  children.push(child);
}
const stopAll = () => children.forEach((c) => { try { process.kill(-c.pid, 'SIGTERM'); } catch { /* gone */ } });
process.on('exit', stopAll);

/** PNG from Playwright, written as the .webp the docs reference. */
const W = 1440; // 1200 x 1.2
async function save(name, buffer) {
  const png = path.join(state, `${name}.png`);
  await fs.writeFile(png, buffer);
  // Captured at 1.2x and scaled to the 1200px the docs lay out: at a 1200px
  // viewport the KPI tiles wrap onto a second row.
  execFileSync('ffmpeg', ['-loglevel', 'error', '-y', '-i', png,
    '-vf', "scale='min(1200,iw)':-1", '-quality', '90', path.join(OUT, `${name}.webp`)]);
  console.log('  wrote', `${name}.webp`);
}

// The console logs every process it has seen to build/logs; an earlier run's
// would show up in the console-logs shot.
await fs.rm(path.join(BUILD, 'logs'), { recursive: true, force: true });
start(['-runApp', '1', '-runApp-port', '3270']);
start(['-dashboard', '-dashboardPort', String(PORT)]);
await sleep(3000);

const browser = await chromium.launch({ executablePath: process.env.CHROMIUM_PATH || undefined });
const page = await browser.newPage({ viewport: { width: W, height: 864 } });
await page.goto(URL);
await page.waitForSelector('#openStartProcess');
// Toasts ("Compact layout enabled" and the like) would land in later shots,
// and a dialog's focused first button would wear its tooltip.
await page.addStyleTag({ content: '#toastStack, .tip { display: none !important; }' });

const shotPage = async (name) => save(name, await page.screenshot());
const shotEl = async (name, selector) => {
  const el = page.locator(selector).first();
  await el.scrollIntoViewIfNeeded();
  await sleep(400);
  await save(name, await el.screenshot());
};
const closeModal = async () => { await page.keyboard.press('Escape'); await sleep(500); };
const scrollTop = () => page.evaluate(() => window.scrollTo(0, 0));

/* The run every other shot reads from. The start dialog is a shot of its own,
 * taken once the file has been parsed and the load profile filled in. */
await page.click('#openStartProcess');
await page.setInputFiles('#configFile', path.join(BUILD, 'load-test.json'));
await page.selectOption('#runMode', 'load');
await page.fill('#concurrent', '8');
await page.fill('#runtime', '120');
await sleep(1200);
await page.setViewportSize({ width: W, height: 900 });
await shotPage('start-process');
await page.click('#startProcessSubmit');

console.log('waiting for the run to produce numbers…');
await sleep(50000);

await page.setViewportSize({ width: W, height: 864 });
await scrollTop();
await sleep(600);
// The pinned command and status bars would sit on top of anything scrolled
// under them.
const unpin = await page.addStyleTag({ content: '.topbar, .statusbar { position: static !important; }' });
await shotEl('kpi-strip', '.kpi-strip');
await shotEl('process-table', '.panel:has(#procTable)');
await shotEl('screen-flow', '#flowPanel');
await shotEl('charts', '.chart-grid');
await unpin.evaluate((el) => el.remove());

await scrollTop();
for (const theme of ['amber', 'daylight', 'ice', 'phosphor']) {
  await page.click(`#themePicker button[data-theme="${theme}"]`);
  await sleep(900);
  await shotPage(`theme-${theme}`);
}

await page.click('#densityToggle');
await sleep(900);
await shotPage('density-compact');
await page.click('#densityToggle');

await page.setViewportSize({ width: W, height: 1462 });
await sleep(900);
await shotPage('console-overview');

await page.setViewportSize({ width: W, height: 684 });
await page.keyboard.press('Control+k');
await sleep(500);
await page.keyboard.type('st');
await sleep(500);
await shotPage('command-palette');
await closeModal();

await page.setViewportSize({ width: W, height: 738 });
await page.keyboard.press('?');
await sleep(700);
await shotPage('shortcuts');
await closeModal();

await page.setViewportSize({ width: W, height: 900 });
await page.click('#openConsole');
await sleep(1500);
await shotPage('console-logs');
await closeModal();

// The load run's row: the sample host's row offers the viewer too, with no file behind it.
await page.locator('#procBody tr:has-text("-config") [data-act="workflow"]').first().click();
await sleep(1200);
await shotPage('workflow-viewer');
await closeModal();

await page.setViewportSize({ width: 690, height: 1770 });
await sleep(900);
await page.evaluate(() => document.querySelector('.kpi-strip').scrollIntoView());
await sleep(500);
await shotPage('responsive-cards');
// Narrow, the table gives way to cards in the same panel.
await page.evaluate(() => document.querySelector('.panel:has(#procTable)').scrollIntoView());
await sleep(500);
await shotPage('responsive-processes');

await browser.close();
stopAll();
await fs.rm(state, { recursive: true, force: true });
console.log('done');
