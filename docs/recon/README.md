# Recon scripts

Headless-Chrome capture scripts used to produce the report. They use `puppeteer-core` with the
locally installed Google Chrome.

```bash
npm i puppeteer-core
node capture.mjs out.json     # home → postal code → categories → product → search; logs all XHR
node cart-flow.mjs            # adds products to the logged-out cart, dumps localStorage + /api/carts/ traffic
```

Use only a fresh signed-out profile. Keep raw captures private. They can contain cookies, tokens and local storage. Never commit them.
