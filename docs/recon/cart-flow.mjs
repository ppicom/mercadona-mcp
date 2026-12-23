import puppeteer from 'puppeteer-core'; import fs from 'fs';
const log=[]; const sleep=ms=>new Promise(r=>setTimeout(r,ms));
const b=await puppeteer.launch({executablePath:'/Applications/Google Chrome.app/Contents/MacOS/Google Chrome',headless:'new'});
const p=await b.newPage(); await p.setViewport({width:1400,height:1000});
p.on('request',r=>{if(['xhr','fetch'].includes(r.resourceType())&&/mercadona\.es\/api|algolia|tornillos/.test(r.url()))log.push({m:r.method(),u:r.url(),body:r.postData()||null})});
p.on('response',async res=>{const r=res.request(); if(['xhr','fetch'].includes(r.resourceType())&&/mercadona\.es\/api|tornillos/.test(r.url())){let t='';try{t=await res.text()}catch{} log.push({res:res.status(),u:res.url(),body:t.slice(0,3000)})}});
await p.goto('https://tienda.mercadona.es/',{waitUntil:'networkidle2'});
await p.evaluate(()=>{[...document.querySelectorAll('button')].find(b=>/rechazar/i.test(b.innerText))?.click()}); await sleep(1000);
const inp=await p.waitForSelector('input[name="postalCode"]'); await inp.type('46001'); await p.keyboard.press('Enter'); await sleep(3000);
await p.goto('https://tienda.mercadona.es/categories/112',{waitUntil:'networkidle2'}); await sleep(2000);
const labels=await p.evaluate(()=>[...document.querySelectorAll('button[aria-label]')].map(b=>b.getAttribute('aria-label')).slice(0,40)); console.log(labels);
for(let i=0;i<3;i++){ await p.evaluate(()=>{const bs=[...document.querySelectorAll('button')].filter(b=>/añadir al carro/i.test((b.getAttribute('aria-label')||'')+b.innerText)); bs[0]?.click()}); await sleep(1500);}
await p.evaluate(()=>{const bs=[...document.querySelectorAll('button')].filter(b=>/añadir al carro/i.test((b.getAttribute('aria-label')||'')+b.innerText)); bs[1]?.click()}); await sleep(2000);
const st=await p.evaluate(()=>Object.fromEntries(Object.keys(localStorage).filter(k=>!/unleash|amplitude|gbF/.test(k)).map(k=>[k,localStorage.getItem(k)])));
console.log(JSON.stringify(st).slice(0,3000));
// go to checkout with anon cart
await p.evaluate(()=>{[...document.querySelectorAll('button')].find(b=>/ver carro|carro/i.test(b.getAttribute('aria-label')||''))?.click()}); await sleep(2000);
await p.screenshot({path:'cart.png'});
await p.evaluate(()=>{[...document.querySelectorAll('button')].find(b=>/tramitar/i.test(b.innerText))?.click()}); await sleep(3000);
await p.screenshot({path:'checkout.png'}); console.log('URL',p.url());
fs.writeFileSync('cap2.json',JSON.stringify(log,null,1)); await b.close();
