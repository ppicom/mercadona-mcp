> Historical design notes. See [the README](../README.md) for current tools and safeguards. Never share session data or use manual session import.

# Mercadona for an LLM: reverse-engineering report

**Goal:** an MCP server that lets an LLM turn the shopping list from the dietitian app (the
`dietopro` MCP) into a filled Mercadona cart, and possibly a placed order.

**Date:** 2026-12-20 · **Target:** `https://tienda.mercadona.es`, web build `v10417`.
**Companion spec:** [`API_SPEC.md`](API_SPEC.md) · **Real responses:** [`samples/`](samples/) ·
**Capture scripts:** [`recon/`](recon/)

---

## 1. Summary

| Capability | How | Login? | Confidence |
|---|---|---|---|
| Postal code → warehouse | `PUT /api/postal-codes/actions/change-pc/`, read the `x-customer-wh` header | No | Verified |
| Browse categories | `GET /api/categories/`, `GET /api/categories/{id}/` (products inline) | No | Verified |
| Product detail / alternatives | `GET /api/products/{id}/`, `/similars/`, `/xselling/` | No | Verified |
| **Search** | **Algolia** index `products_prod_{wh}_{lang}`, public search key | No | Verified |
| Price a basket (dry run) | `POST /api/carts/` with a client-generated UUID | No | Verified |
| **Read/write the real cart** | `GET`/`PUT /api/customers/{uuid}/cart/` (the PUT replaces the whole cart) | **Yes** | From JS bundle |
| Checkout → order | `POST …/checkouts/` → delivery-info → payment-method → `confirm/` | **Yes** | From JS bundle |
| Login | `POST /api/auth/tokens/` — **needs a reCAPTCHA Enterprise token** | – | From JS bundle |
| Token refresh | `POST /api/auth/tokens/ {"refresh_token"}` — no reCAPTCHA in the client code | – | From JS bundle |

The catalogue and search are open and easy to use. The hard part is **authentication**: login
is protected by reCAPTCHA. The MCP therefore opens a **visible debug Chrome window**, the user logs
in there, and the MCP captures the tokens from the `/api/auth/tokens/` response. It then keeps the
session alive with the refresh token.

---

## 2. Method

1. **Headless Chrome** (`puppeteer-core` driving the installed Google Chrome, `headless: "new"`).
   The script opened the home page, rejected non-essential cookies, entered postal code `46001`,
   browsed `/categories` and `/categories/112`, opened a product, added products to the cart,
   searched by URL (`/search-results?query=leche`) and by typing, and opened the cart and checkout.
   Every XHR/fetch request and response was recorded (headers and bodies), plus `localStorage`
   and cookies. Scripts: [`recon/capture.mjs`](recon/capture.mjs), [`recon/cart-flow.mjs`](recon/cart-flow.mjs).
2. **Direct probes with `curl`**, to see which endpoints work without the browser, its cookies
   or Akamai tokens.
3. **Static analysis of the 5 MB bundle** (`index-C9VkJJRy.js`). All API path strings were
   extracted, then the service modules were read: auth (`li`), cart (`A2`), checkout (`ra`),
   slots (`Gf`), addresses (`hi`), cards (`zc`), search (`kd`/`q9t`/Algolia), and the HTTP client
   (`dt`/`Xt` with the `eTe` Bearer middleware and the `Jze` `lang`/`wh` query middleware).

We did **not** log in, so nothing behind authentication was called live. Those parts of the spec
come from the client code: exact paths, methods and body builders, but response fields inferred
from the deserializers.

---

## 3. Authentication strategy (the crux)

`POST /api/auth/tokens/` needs `{"username","password","recaptcha_token"}`, where the token comes
from `grecaptcha.enterprise.execute(siteKey, {action: "login"})`. A headless MCP can't produce a
valid token without solving or bypassing the CAPTCHA, which we should not do. Options:

### Option A (recommended): debug-browser login, then refresh

The MCP opens a **visible** Chrome window controlled over the DevTools protocol. The user logs in
there, and the MCP picks up the tokens. The user types their own password and passes reCAPTCHA in
a real browser. The MCP never sees the password, only the tokens that come back.

**Flow (an MCP tool `login`):**

1. **Launch a separate, persistent Chrome profile with debugging on.** With `puppeteer-core`:
   ```js
   const browser = await puppeteer.launch({
     executablePath: '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome',
     headless: false,
     userDataDir: '~/.config/mercadona-mcp/chrome-profile',  // dedicated, NOT the user's normal profile
     defaultViewport: null,
   });
   const page = await browser.newPage();
   await page.goto('https://tienda.mercadona.es/authenticate-user');
   ```
   Puppeteer connects through a pipe or a localhost-only port. If you launch Chrome yourself with
   `--remote-debugging-port`, also pass `--remote-debugging-address=127.0.0.1`. Recent Chrome
   versions refuse remote debugging on the default profile, so a dedicated `user-data-dir` is
   required anyway. It also keeps the MCP away from the user's personal browsing data.
2. **Tell the user** (in the tool's progress or result): "Log in to Mercadona in the window that
   just opened."
3. **Detect a successful login.** There are two ways; use the first, with the second as a backup:
   - **Network capture (preferred):** listen for the response to `POST /api/auth/tokens/` and read
     `{customer_id, access_token, refresh_token}` from its body. You get the tokens the moment they
     are issued.
     ```js
     const res = await page.waitForResponse(
       r => r.url().includes('/api/auth/tokens/') && r.request().method() === 'POST' && r.ok(),
       { timeout: 5 * 60_000 });
     const { customer_id, access_token, refresh_token } = await res.json();
     ```
   - **localStorage check (backup):** every ~1 s, evaluate `localStorage.getItem('MO-user')` in the
     page until it is set (`{uuid, token, refreshToken}`). This also covers Google/Apple social
     login, which uses other endpoints (`/api/auth/social/*`).
4. **Save the session** `{uuid, token, refreshToken}` to the macOS keychain or a `0600` file. Then
   disconnect, and close the window, or keep it open if you need Option B below.
5. **Use it.** Send `authorization: Bearer <token>`. On a `401`, call
   `POST /api/auth/tokens/ {"refresh_token": …}` and save the new pair, because the refresh token
   is probably rotated. If refresh fails, return "session expired, call `login`" so the LLM asks
   the user to log in again.

**Safety:**
- While the debugging connection is open, any local process could control that browser. Keep it
  bound to localhost and open only for the login, then disconnect.
- Never type credentials from the MCP and never try to get past the CAPTCHA. The human does the login.
- Store only the tokens, never the password.
- Give the window a timeout (e.g. 5 min) and close it on failure.

**Unverified risk:** how long the refresh token lives, and whether refresh is challenged by
Akamai or reCAPTCHA. **The first thing to test when building the MCP** is whether refresh and
`GET /customers/{uuid}/cart/` work from Node `fetch` with only the Bearer token. If not, use Option B.

### Option B (fallback): send API calls through the same browser

If authenticated calls turn out to require Akamai cookies (`_abck`, `bm_sz`) or the browser
fingerprint, reuse the **same persistent profile** from Option A. Keep a browser running (it can
be headless after the first login, as long as the profile is the same), and send the API calls
from the page with `page.evaluate(() => fetch('/api/…', {headers: {authorization: …}}))`, so they
carry the browser's cookies. This is heavier, but it needs no change to the login flow. Option A
already leaves the profile in the right state.

### Option C (last resort): manual session import

If launching a browser isn't possible (e.g. the MCP runs on a remote host), the user logs in in
their own browser, copies `localStorage["MO-user"]` from DevTools → Application → Local Storage,
and gives it to a `set_session` tool. Token handling after that is the same as Option A.

> The MCP should never store the password or try to get past the CAPTCHA.

---

## 4. Observations that matter for the MCP

1. **Everything depends on the warehouse.** Prices, availability and the search index
   (`products_prod_vlc1_es`) are per warehouse. Resolve it once from the user's postal code with
   `change-pc` and send it as `wh` on every call. A logged-in user's warehouse also follows their
   delivery address, so the response header `x-customer-wh` is the source of truth.
2. **Search goes to Algolia, not Mercadona.** In our sessions the web app called Algolia directly
   (the `web_search_algolia_killswitch` flag was on). Mercadona's own `tornillos.mercadona.es/search`
   gave `403` to every non-browser request we sent. Algolia hits already include `price_instructions`,
   `published` and `limit`, so one search call is enough to choose a product. Use `hitsPerPage`
   and `facetFilters` to narrow the results.
3. **The cart is replaced in full.** There is no "add 1 item" endpoint. To change the logged-in
   cart, `GET` it, change the lines, and `PUT` the whole thing back with `id` and `version`. Keep
   `id`/`version` on lines that already exist, and leave a line out to delete it. The MCP should
   handle a version conflict: re-GET and re-apply its change.
4. **Quantities are typed.** Respect `min_bunch_amount`, `increment_bunch_amount` and `limit`.
   Loose products (`selling_method` bulk, e.g. fruit by kg) take decimal quantities and are priced
   with `bulk_price`. Packaged products are priced with `unit_price`. This matters when turning a
   diet list in grams ("600 g de pechuga de pollo") into quantities.
5. **`sources` field.** It's attribution: one `"+SA"` (from search) per unit added. Send
   `["+SA"] * ceil(qty / increment_bunch_amount)`.
6. **Products you can't buy.** `published: false`, `unavailable_from`, `unavailable_weekdays` and
   `availability_restrictions`. Before checkout the server can make you remove "blinking" lines
   (`remove-lines`). Use `/products/{id}/similars/` to suggest a substitute.
7. **Business rules.** Minimum order 50 €, at most 100 L of water, a bulk/size limit, and
   delivery slots that can be taken (`slot_taken`).
8. **Payment.** It uses cards saved in the account (`payment_method: {"id": cardId}`). Adding a
   card happens in the payment provider's iframe. Confirming may answer **202 → 3-D Secure (SCA)**,
   which the user has to finish themselves. Completely unattended ordering is therefore not always
   possible.
9. **Public endpoints work without browser fingerprinting.** Plain `curl` with a normal
   User-Agent worked for categories, products, `change-pc` and `POST /api/carts/`. Be polite:
   cache the category tree, keep the request rate low, and don't fake `x-version` unless needed.

---

## 5. Proposed MCP design

### 5.1 Configuration

```
MERCADONA_POSTAL_CODE=46001
MERCADONA_LANG=es
MERCADONA_SESSION_FILE=~/.config/mercadona-mcp/session.json   # {uuid, token, refreshToken}
MERCADONA_CHROME_PROFILE=~/.config/mercadona-mcp/chrome-profile   # dedicated profile for the login window
MERCADONA_CHROME_PATH=/Applications/Google Chrome.app/Contents/MacOS/Google Chrome
```

### 5.2 Client layers

```
MercadonaClient
 ├─ http(method, path, {params, body, auth})   adds ?lang&wh, UA, Bearer; retries once on 401 after refresh
 ├─ resolveWarehouse(postalCode)               PUT change-pc → x-customer-wh (cached)
 ├─ catalog: categories(), category(id), product(id), similars(id)
 ├─ search(query, {categoryId, level, brands, hitsPerPage, page})   Algolia
 ├─ cart: get(), replace(lines), validateAnon(lines)
 ├─ checkout: create(cart), addresses(), slots(addressId), setDelivery(), cards(), setPayment(), confirm(), status()
 └─ orders: list(), get(id), preparedLines(id), repeat(id)
```

### 5.3 Tools for the LLM

| Tool | Input | Output | Notes |
|---|---|---|---|
| `login` | – | `{logged_in, customer_uuid}` | Opens the debug Chrome window, waits up to 5 min for the user to log in, captures and saves the tokens (§3, Option A). Call it again when refresh fails. |
| `logout` | – | | Deletes saved tokens and, optionally, the profile |
| `search_products` | `query`, optional `category_id`, `brand`, `limit` | `[{id, name, brand, packaging, unit_price, reference_price, reference_format, min/step, limit, available}]` | Algolia. Keep the output compact. |
| `get_product` | `product_id` | detail incl. ingredients/allergens | |
| `list_categories` / `get_category` | – / `id` | tree / products | Mostly for browsing |
| `find_alternatives` | `product_id` | similars | For substitutions |
| `get_my_regulars` | – | products the user usually buys | Good for matching diet items to the user's real brands |
| `get_cart` | – | lines and total | |
| `add_to_cart` | `[{product_id, quantity}]` | new cart | Read-modify-write. Adds to existing quantity. Applies min/step/limit. |
| `set_cart_quantity` | `product_id`, `quantity` (0 = remove) | new cart | |
| `clear_cart` | – | | **Ask for confirmation** |
| `price_basket` | `[{product_id, quantity}]` | priced lines and total | `POST /api/carts/`, no login. Dry run. |
| `get_delivery_slots` | optional `address_id` | slots grouped by day | Creates or reuses a checkout |
| `prepare_checkout` | `slot_id`, optional `address_id`, `card_id` | summary (total, fee, slot, address, card ending) | Stops **before** confirm |
| `confirm_order` | `checkout_id`, `confirmation_token` | order id, or "3DS required" | **Human in the loop.** See 5.4 |
| `list_orders` / `get_order` | | | Check status, repeat orders |

### 5.4 Safety rails (strongly recommended)

- **Two-step ordering.** `prepare_checkout` returns a summary and a one-time `confirmation_token`.
  `confirm_order` requires that token, and the MCP host (Claude Code, Claude Desktop) should be
  set to **ask the user before allowing `confirm_order`**. Placing an order spends real money, so
  the user should see the total, slot and card before it happens.
- Spending cap (`MAX_ORDER_EUR`) and a per-line quantity sanity cap.
- Never handle card numbers or passwords. Cards come from the account by id only.
- Log every cart replace (before → after) so mistakes can be undone.

### 5.5 Matching a diet list to products (LLM workflow)

1. `dietopro.get_shopping_list` → items like "Pechuga de pollo, 600 g".
2. For each item: `get_my_regulars` first (preferred brands), then `search_products(name)`,
   possibly filtered by category.
3. Choose a product, then work out the quantity from `unit_size`/`size_format` (or `bulk_price`
   for loose products): `qty = ceil(needed / unit_size)`, snapped to `increment_bunch_amount`.
4. Call `add_to_cart` with everything in one batch (one PUT).
5. `get_cart` → show the basket and total → `get_delivery_slots` → `prepare_checkout` → the user
   confirms → `confirm_order`.

---

## 6. Open questions to check with a real account

1. Do `GET`/`PUT /api/customers/{uuid}/cart/` and token refresh work from Node `fetch` without
   Akamai cookies? (This decides between plain `fetch` (Option A) and calls sent through the browser (Option B).)
2. How long do the access and refresh tokens live? Is the refresh token rotated?
3. The exact `version`-conflict status and body on `PUT cart` (409 or 400?).
4. The exact fields of `checkout.summary` and the `status/` polling states.
5. The body for `PUT …/checkouts/{id}/phone-number/` (probably `{"phone_country_code","phone_national_number"}`; not confirmed).
6. Whether `slots?size=` matters, and what values the web app passes.

Suggested first spike: write the session-import + refresh code, then `GET cart`, then `PUT cart`
with one line, then check in the browser that the line appears.

---

## 7. Legal and operational notes

This is an undocumented, private API. It can change with any web deployment (watch the
`x-version` / build number) and may be against Mercadona's terms of use. Use it only for your own
account, at human-like request rates. Cache the category tree and search results, and don't scrape
the whole catalogue in bulk.
