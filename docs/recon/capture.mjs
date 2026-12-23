import puppeteer from 'puppeteer-core';
import fs from 'fs';

const OUT = process.argv[2] || 'capture.json';
const log = [];
const browser = await puppeteer.launch({
  executablePath: '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome',
  headless: 'new',
  args: ['--window-size=1400,1000', '--lang=es-ES'],
});
const page = await browser.newPage();
await page.setViewport({ width: 1400, height: 1000 });
await page.setExtraHTTPHeaders({ 'Accept-Language': 'es-ES,es;q=0.9' });

page.on('request', (r) => {
  const t = r.resourceType();
  if (['xhr', 'fetch', 'document'].includes(t)) {
    log.push({ phase: 'req', method: r.method(), url: r.url(), headers: r.headers(), body: r.postData() || null, type: t });
  }
});
page.on('response', async (res) => {
  const r = res.request();
  if (!['xhr', 'fetch'].includes(r.resourceType())) return;
  let body = null;
  try { body = await res.text(); } catch {}
  log.push({ phase: 'res', method: r.method(), url: res.url(), status: res.status(), headers: res.headers(), body: body && body.slice(0, 20000) });
});

const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
const step = async (name, fn) => {
  log.push({ phase: 'step', name });
  console.log('STEP', name);
  try { await fn(); } catch (e) { console.log('  ERR', e.message); log.push({ phase: 'err', name, msg: e.message }); }
  await sleep(2500);
  await page.screenshot({ path: `shot-${name}.png` });
};

await step('home', async () => { await page.goto('https://tienda.mercadona.es/', { waitUntil: 'networkidle2' }); });

await step('cookies', async () => {
  // prefer rejecting non-essential cookies
  const btns = await page.$$('button');
  for (const b of btns) {
    const t = (await page.evaluate((e) => e.innerText, b)).trim().toLowerCase();
    if (t.includes('rechazar')) { await b.click(); return; }
  }
});

await step('postalcode', async () => {
  const inp = await page.waitForSelector('input[name="postalCode"], input[type="text"]', { timeout: 10000 });
  await inp.type('46001', { delay: 50 });
  await page.keyboard.press('Enter');
});

await step('categories', async () => { await page.goto('https://tienda.mercadona.es/categories', { waitUntil: 'networkidle2' }); });

await step('category-112', async () => { await page.goto('https://tienda.mercadona.es/categories/112', { waitUntil: 'networkidle2' }); });

await step('product-click', async () => {
  const a = await page.$('[data-testid="product-cell"] button, .product-cell button');
  if (a) await a.click();
});

await step('add-to-cart', async () => {
  await page.keyboard.press('Escape');
  await sleep(1000);
  const btns = await page.$$('button');
  for (const b of btns) {
    const t = (await page.evaluate((e) => e.innerText + ' ' + (e.getAttribute('aria-label') || ''), b)).toLowerCase();
    if (t.includes('añadir')) { await b.click(); await sleep(1500); break; }
  }
});

await step('search', async () => {
  await page.goto('https://tienda.mercadona.es/search-results?query=leche', { waitUntil: 'networkidle2' });
});

await step('search-typed', async () => {
  const s = await page.$('input#search, input[type="search"], input[aria-label*="Buscar"]');
  if (s) { await s.click({ clickCount: 3 }); await s.type('pechuga de pollo', { delay: 60 }); }
  await sleep(3000);
});

await step('cart-page', async () => { await page.goto('https://tienda.mercadona.es/', { waitUntil: 'networkidle2' }); });

const storage = await page.evaluate(() => {
  const o = { local: {}, session: {} };
  for (let i = 0; i < localStorage.length; i++) { const k = localStorage.key(i); o.local[k] = localStorage.getItem(k); }
  for (let i = 0; i < sessionStorage.length; i++) { const k = sessionStorage.key(i); o.session[k] = sessionStorage.getItem(k); }
  o.cookies = document.cookie;
  return o;
});
const scripts = await page.evaluate(() => [...document.scripts].map((s) => s.src).filter(Boolean));
fs.writeFileSync(OUT, JSON.stringify({ log, storage, scripts }, null, 2));
await browser.close();
console.log('done', log.length);
