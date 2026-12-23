# Mercadona Online Shop: Unofficial API Specification

Reverse-engineered from `https://tienda.mercadona.es` (web build `v10417`) on 2026-12-20.
Sources: headless-Chrome traffic captures, direct `curl` probes, and the minified bundle
`https://tienda.mercadona.es/v10417/index-C9VkJJRy.js`.

Each endpoint is tagged with how sure we are about it:

| Tag | Meaning |
|---|---|
| **[VERIFIED]** | Called live, and the request/response was observed |
| **[BUNDLE]** | Read from the web app's JS (exact path, method and body builder), but not called live because it needs a logged-in account |

Real response samples are in [`samples/`](samples/).

---

## Authenticated verification on 2026-12-23

These observations take precedence over the original bundle notes below.
A human signed in using the isolated Chrome profile. Direct API calls worked
after the browser closed. A locally simulated 401 triggered a real token
refresh and both tokens rotated. A new process could read the account.

- Cart GET and PUT worked with a versioned cart. Adding a product and
  removing it restored the original cart contents.
- Shopping list IDs are strings. The collection uses `shopping_lists`.
  Detail returns product objects directly under `products`. POST to the
  products collection with `{"merca_code":"4241"}`, then PUT the quantity
  separately. Creation, detail, item removal and list deletion worked.
  PUT to the list itself returned 405. Renaming is unsupported.
- Regular purchases are an array of objects containing `product`.
  The test only read regular purchases.
- Order status can be numeric. Order detail and a PDF receipt worked.
  Repeat returns `results`. A product may appear multiple times, and its
  ID can contain a decimal point. No repeat-order cart update was sent.
- Saved address, slots and masked saved card reads worked. Checkout creation,
  delivery selection, saved payment selection and final review worked.
  The delivery fee was `summary.slot`. The cart was restored. The selected
  slot remained available. Hold expiry and draft deletion are unknown.
  Neither confirmation nor payment authentication was attempted.

## 1. General conventions

### 1.1 Hosts

| Purpose | Base URL |
|---|---|
| Shop REST API | `https://tienda.mercadona.es/api` |
| Product search (what the web uses today) | `https://7uzjkl1dj0-dsn.algolia.net/1/indexes/{index}/query` |
| Alternative search ("mo-search") | `https://tornillos.mercadona.es/search` (returned **403** to us, see §4.3) |
| Images | `https://prod-mercadona.imgix.net/images/...` |

Hosts you can ignore: `featureflags.mercadona.es` (Unleash), `cdn.growthbook.io`,
`api.amplitude.com`, `*.ingest.de.sentry.io`, `insights.algolia.io` (click/conversion analytics),
and the Akamai sensor path `/epVvW/NKo6/...`.

### 1.2 Query parameters added to every REST call

The web client appends these to **every** `/api` request:

| Param | Example | Notes |
|---|---|---|
| `lang` | `es` | One of `es`, `vai` (Valencian), `ca`, `en`, `eu`. Controls the language of names. |
| `wh` | `vlc1` | Warehouse code. **Prices and product availability depend on it.** See §2. |

They aren't strictly needed (`/api/categories/` works without them), but always send them so
the catalogue matches the user's warehouse.

### 1.3 Headers

The minimum that worked from `curl` for public endpoints:

```
User-Agent: <a normal desktop browser UA>
Content-Type: application/json            (for bodies)
```

Headers the web app sends (optional; send them to look like the real client):

```
x-version: v10417                    # web build; changes with deployments
x-customer-device-id: <random id>    # Amplitude device id
x-customer-tab-id: <uuid>
x-customer-page-load-id: <uuid>
x-experiment-variants: ""            # "k=v;k=v"
authorization: Bearer <access_token> # only when logged in
```

Response headers worth reading:

| Header | Meaning |
|---|---|
| `x-customer-wh` | The warehouse the server resolved for this request/session |
| `x-customer-pc` | The postal code the server resolved |

### 1.4 Errors

The backend is Django REST Framework. Errors look like this:

```json
{"errors":[{"detail":"Las credenciales de autenticación no se proveyeron.","code":"not_authenticated"}]}
{"errors":[{"detail":"Este campo no puede ser nulo.","code":"null","field":"id"}]}
```

An unknown route returns an HTML 404 page (not JSON). `401` means the token is missing or expired.

Business error codes found in the bundle:

| Code | When |
|---|---|
| `min_purchase_amount_in_cart_not_reached_error` | Cart under the minimum order (constant `MIN_PURCHASE = 50` €) |
| `max_water_liters_in_cart_error` | More than `MAX_WATER_LITERS = 100` L of water |
| `max_size_area_exceeded` | Order too bulky |
| `slot_taken`, `slot_not_booked` | Delivery slot no longer available |
| `checkout_already_confirmed` | Checkout was already turned into an order |

### 1.5 Bot protection

- **Akamai Bot Manager** (`_abck`, `bm_sz` cookies; sensor POSTs to `/epVvW/NKo6/...`). In our
  probes **public GET endpoints, `PUT change-pc` and `POST /api/carts/` all worked from plain
  `curl` without these cookies.** We could not test logged-in endpoints.
- **reCAPTCHA Enterprise** (site key `6LcLQX0eAAAAACbnQXPhimRXMtjIfiJ7YJLbVo4j`) is needed for
  **login** (`action: "login"`) and **sign-up** (`action: "signup"`). See §5.1.

---

## 2. Location: postal code → warehouse

Everything in the catalogue (prices, availability, the search index) is per **warehouse**.
Warehouses observed:

| Postal code | Warehouse |
|---|---|
| 46001 (Valencia) | `vlc1` |
| 08001 (Barcelona) | `bcn1` |
| 28001 (Madrid) | `mad3` |
| 07800 (Ibiza) | `4253` |

### 2.1 `PUT /api/postal-codes/actions/change-pc/` [VERIFIED]

Sets the session's postal code and returns the warehouse in a response header. No login needed.
**This is the way to turn a postal code into a `wh` code.**

Request:
```http
PUT /api/postal-codes/actions/change-pc/?lang=es&wh=vlc1
Content-Type: application/json

{"new_postal_code":"28001"}
```
Response `200`:
```
x-customer-wh: mad3
x-customer-pc: 28001
```
```json
{"warehouse_changed": false}
```
(`warehouse_changed` compares against the cookie session, so for a stateless client it is
meaningless. Read the header.)

The browser also stores this in the cookie `__mo_da={"warehouse":"mad3","postalCode":"28001"}`.

### 2.2 Related

- `GET /api/postal-codes/actions/retrieve-pc/{postal_code}/` [BUNDLE, auth]: checks that a postal code has service.
- `GET /api/postal-codes/{postal_code}/next-available-delivery-day/` [BUNDLE]: returned 404 for us while logged out.
- `POST /api/newsletters/` `{"email","mailing_list":"new_postal_code","params":{"postal_code"}}`: asks to be notified when a postal code gets service (not needed).

---

## 3. Catalogue

### 3.1 `GET /api/categories/` [VERIFIED]

The category tree, two levels deep (26 top-level categories). Sample: [`samples/categories.json`](samples/categories.json).

```jsonc
{
  "count": 26, "next": null, "previous": null,
  "results": [
    {
      "id": 12, "name": "Aceite, especias y salsas", "order": 7, "is_extended": false,
      "categories": [            // level-1 categories: these are the ones you can open
        {"id": 112, "name": "Aceite, vinagre y sal", "order": 7, "layout": 1,
         "published": true, "is_extended": false}
      ]
    }
  ]
}
```

### 3.2 `GET /api/categories/{id}/` [VERIFIED]

Pass a **level-1** id (for example `112`). The response holds its level-2 subcategories **with every
product inline** (no paging). Sample: [`samples/category-detail.json`](samples/category-detail.json).

```jsonc
{
  "id": 112, "name": "Aceite, vinagre y sal", "order": 7, "layout": 1,
  "published": true, "is_extended": false,
  "categories": [                       // level 2
    {
      "id": 420, "name": "Aceite de oliva", "order": 7, "layout": 2,
      "published": true, "is_extended": false, "image": null, "subtitle": null,
      "products": [ ProductSummary, ... ]
    }
  ],
  "next_category": {"id": 115, "name": "Especias"}   // handy for walking the whole catalogue
}
```

Passing a top-level id still answers. `1000904` was requested by the web app (a seasonal or extended category).

- `GET /api/categories/{id}/chips/{chip_id}/` [BUNDLE]: filter chips inside a category.

### 3.3 `ProductSummary` (used in categories, search, cart lines and recommendations)

```jsonc
{
  "id": "4241",                    // STRING. Use it as product_id in the cart.
  "slug": "aceite-oliva-04o-hacendado-garrafa",
  "display_name": "Aceite de oliva 0,4º Hacendado",
  "packaging": "Garrafa",          // may be null
  "thumbnail": "https://prod-mercadona.imgix.net/images/...jpg?fit=crop&h=300&w=300",
  "share_url": "https://tienda.mercadona.es/product/4241/aceite-oliva-04o-hacendado-garrafa",
  "published": true,               // false → cannot be bought
  "status": null,
  "limit": 999,                    // max quantity per order
  "badges": {"is_water": false, "requires_age_check": false},
  "categories": [{"id": 12, "name": "Aceite, especias y salsas", "level": 0, "order": 7}],
  "unavailable_from": null,
  "unavailable_weekdays": [],      // e.g. bread not delivered some days
  "availability_restrictions": null,
  "is_new_arrival": false,
  "price_instructions": PriceInstructions
}
```

### 3.4 `PriceInstructions` (all money is a **decimal string** in €)

```jsonc
{
  "unit_price": "16.25",            // price of ONE unit of sale (what the cart charges per quantity 1)
  "bulk_price": "3.25",             // price per reference unit (€/L, €/kg)
  "reference_price": "3.250",
  "reference_format": "L",          // "L", "kg", "ud", ...
  "previous_unit_price": "       16.75",   // has leading spaces! trim. null when there is no offer
  "price_decreased": false,
  "unit_size": 5.0, "size_format": "l",
  "is_pack": false, "pack_size": null, "unit_name": null, "total_units": null,
  "approx_size": false, "drained_weight": null,
  "selling_method": 0,              // 0 = sold by units, 1 = by weight/bunch ("bulk")
  "unit_selector": true, "bunch_selector": false,
  "min_bunch_amount": 1.0,          // smallest allowed quantity
  "increment_bunch_amount": 1.0,    // quantity step (e.g. 0.25 kg for loose fruit)
  "tax_percentage": "4.000", "iva": null, "is_new": false
}
```

How the client computes a line total (function `EV` in the bundle):

```
if selling_method is bulk:  total = round(bulk_price * quantity, 2)
else:                       total = round(unit_price * quantity, 2)
```

Quantity rules: quantity ≥ `min_bunch_amount`, it moves in steps of `increment_bunch_amount`,
and it can't go over `limit`. For loose (bulk) products the quantity is in kg, e.g. `0.5`.

### 3.5 `GET /api/products/{id}/` [VERIFIED]

Full product detail: `ProductSummary` plus the fields below. Sample: [`samples/product.json`](samples/product.json).

```jsonc
{
  "ean": "8402001027482",
  "brand": "Hacendado",
  "origin": "España",
  "is_bulk": false,
  "is_variable_weight": false,
  "photos": [{"zoom": "...", "regular": "...", "thumbnail": "...", "perspective": 2}],
  "details": {
    "brand", "origin", "legal_name", "description", "suppliers": [{"name"}],
    "usage_instructions", "storage_instructions", "mandatory_mentions",
    "danger_mentions", "alcohol_by_volume", "production_variant",
    "counter_info", "is_prepared_by_mercadona"
  },
  "nutrition_information": {"allergens": "<html>", "ingredients": "<html>"},
  "extra_info": [...],
  "color_variants": null,
  "categories": [ { level 0, "categories": [ { level 1, "categories": [ level 2 ] } ] } ]
}
```

### 3.6 Related product endpoints

| Endpoint | Status | Returns |
|---|---|---|
| `GET /api/products/{id}/xselling/?exclude=` | [VERIFIED] | `{"next_page":null,"results":[ProductSummary]}`: "goes well with" |
| `GET /api/products/{id}/similars/` | [VERIFIED] | Same shape: **alternatives**. Useful for substitutions when something is out of stock. |
| `GET /api/products/{id}/preview/` | [BUNDLE] | Lighter preview |

### 3.7 Home and recommendations

- `GET /api/home/` [VERIFIED]: home page sections (`layout`: `notification`, `banner`, `carousel`…) with products inline.
- `GET /api/home/{source}/{id}/` [BUNDLE]: a single section.
- `GET /api/customers/{uuid}/home/` [BUNDLE, auth]: personalised home page.
- `GET /api/customers/{uuid}/recommendations/myregulars/` [BUNDLE, auth]: **"Mis habituales"**, the products the user usually buys. Very useful for matching a diet list to products.
- `DELETE /api/customers/{uuid}/recommendations/myregulars/products/{product_id}/` [BUNDLE, auth]

---

## 4. Search

The web app runs search through `kd.search()`. When the feature flag
`web_search_algolia_killswitch` is on (it was in our sessions) it goes **straight to Algolia**.
Otherwise it tries `tornillos` first and falls back to Algolia.

### 4.1 Algolia [VERIFIED]: what to use

Public search-only credentials, hard-coded in the bundle:

| | |
|---|---|
| Application ID | `7UZJKL1DJ0` |
| API key (search-only) | `9d8f2e39e90df472b4f2e559a116fe17` |
| Index | `products_prod_{warehouse}_{lang}`, e.g. `products_prod_vlc1_es` |

`lang` is one of `es`, `en`, `ca`. Any other value falls back to `es`.

```http
POST https://7uzjkl1dj0-dsn.algolia.net/1/indexes/products_prod_vlc1_es/query
X-Algolia-Application-Id: 7UZJKL1DJ0
X-Algolia-API-Key: 9d8f2e39e90df472b4f2e559a116fe17
Content-Type: application/json

{
  "query": "leche semidesnatada",
  "hitsPerPage": 20,            // optional (default 20)
  "page": 0,                    // optional
  "clickAnalytics": true,
  "analyticsTags": ["web"],
  "getRankingInfo": true,
  "analytics": true,
  "facetFilters": ["categories.categories.id:72"],   // optional, see below
  "filters": "brand: \"Hacendado\" OR brand: \"Pascual\"",  // optional
  "userToken": "<customer uuid>"                     // optional
}
```

(The keys can also go in the query string as `x-algolia-api-key` / `x-algolia-application-id`,
which is how the browser does it.)

**Category filter**: the attribute path repeats `categories.` once per level, plus one:
- level 0 (e.g. `6`, "Huevos, leche y mantequilla") → `categories.id:6`
- level 1 (e.g. `72`) → `categories.categories.id:72`
- level 2 (e.g. `343`) → `categories.categories.categories.id:343`

**Brand filter**: `filters: 'brand: "A" OR brand: "B"'`.

Response (sample: [`samples/algolia-search.json`](samples/algolia-search.json)):

```jsonc
{
  "hits": [
    {
      // same fields as ProductSummary, plus:
      "objectID": "10381", "id": "10381",
      "brand": "Hacendado",
      "categories": [ nested tree level0 → level1 → level2 ],
      "_highlightResult": {...}, "_rankingInfo": {...}
    }
  ],
  "nbHits": 4, "page": 0, "nbPages": 1, "hitsPerPage": 20,
  "query": "...", "queryID": "...", "params": "..."
}
```

Each hit already carries `price_instructions`, `published` and `limit`, so you rarely need to fetch the product detail.

### 4.2 Algolia insights (optional)

`POST https://insights.algolia.io/1/events` with the same headers:
```json
{"events":[{"eventName":"conversion_without_search","eventType":"conversion","index":"products_prod_vlc1_es","userToken":"anonymous","objectIDs":["4241"]}]}
```
Analytics only. **Don't send it from the MCP.**

### 4.3 `POST https://tornillos.mercadona.es/search` ("mo-search") [BUNDLE; returned 403]

```json
{"query":"leche","wh":"vlc1","lang":"es","variant":"canary","facets":{"brand":["Hacendado"],"categories.categories.id":72}}
```
Response: `{hits, queryID, categories, facets}`. Every attempt from `curl` was blocked by a WAF
page (`403`). Don't depend on it.

---

## 5. Authentication

### 5.1 Login: `POST /api/auth/tokens/` [BUNDLE]

```json
{
  "username": "user@example.com",
  "password": "********",
  "recaptcha_token": "<grecaptcha.enterprise.execute(siteKey, {action:'login'})>"
}
```
If the Enterprise token is rejected, the web app retries with a reCAPTCHA v2 checkbox token in
`recaptcha_token_fallback`.

Response:
```json
{"customer_id": "<uuid>", "access_token": "<jwt-ish>", "refresh_token": "<token>"}
```

> ⚠️ **An MCP can't do this headlessly**, because a real reCAPTCHA token is required. See the
> report, §3 (Authentication strategy).

### 5.2 Refresh: `POST /api/auth/tokens/` [BUNDLE]

```json
{"refresh_token": "<refresh_token>"}
```
Same response shape as login. **The web client sends no reCAPTCHA token here**, so a
long-running MCP can keep its session alive by refreshing. The client refreshes when a call
returns `401`.

### 5.3 Where the browser keeps tokens

`localStorage["MO-user"]`:
```json
{"uuid":"<customer uuid>","token":"<access_token>","refreshToken":"<refresh_token>","userUuid":"<customer uuid>"}
```
An authenticated call is any `/api` call with `authorization: Bearer <token>`.

### 5.4 Customer

| Method | Path | Body / notes |
|---|---|---|
| GET | `/api/customers/{uuid}/` | Profile (name, email, phone, …). [VERIFIED 401 without a token] |
| PUT | `/api/customers/{uuid}/` | snake_case profile |
| POST | `/api/customers/actions/check-email/` | `{"email"}` |
| POST | `/api/customers/actions/recover-password/` | `{"email","flow"}` |
| POST | `/api/customers/actions/create_and_authenticate/` | sign-up (needs reCAPTCHA) |
| POST | `/api/auth/social/google/`, `/api/auth/social/apple/` | social login |

---

## 6. Cart

There are **two cart models**:

### 6.1 Logged-out cart: client-side, validated by the server

The logged-out cart lives **only in the browser**, in `localStorage["MO-cart"]`:

```json
{"id":"00000000-0000-4000-8000-000000000001",
 "lines":[{"quantity":1,"product_id":"4240","sources":["+CT"]},
          {"quantity":3,"product_id":"4241","sources":["+CT","+CT","+CT"]}]}
```

#### `POST /api/carts/` [VERIFIED]: validate and price a cart (no login)

Request (`id` must be a non-null UUID that the client generates):
```json
{"id":"00000000-0000-4000-8000-000000000001",
 "lines":[{"quantity":2,"product_id":"4241","sources":["+SA","+SA"]}]}
```
Response `200`: the same cart with full product objects (sample: [`samples/carts-validate-response.json`](samples/carts-validate-response.json)):
```jsonc
{"id":"4e63c2c4-…",
 "lines":[{"quantity":2.0,"sources":["+SA","+SA"],"version":null,
           "product": ProductSummary }]}
```
The MCP can use this as a **dry run**: price a basket and spot unpublished products, without an account.

### 6.2 Logged-in cart: stored on the server

#### `GET /api/customers/{uuid}/cart/` [BUNDLE, auth]

```jsonc
{
  "id": "<cart uuid>",
  "version": 17,                   // optimistic-concurrency counter, echo it back in PUT
  "open_order_id": null,           // set when the cart is editing an existing order
  "origin": "...",
  "lines": [
    {
      "id": 123456,                // order-line id (may be absent for new lines)
      "quantity": 2.0,
      "version": 3,
      "sources": ["+SA","+SA"],
      "product": ProductSummary,
      "original_price_instructions": PriceInstructions   // price when it was added
    }
  ]
}
```

#### `PUT /api/customers/{uuid}/cart/` [BUNDLE, auth]: replace the whole cart

The cart is **replaced in full** (no per-line add/remove endpoint). Built by functions `D2`/`YSe`:

```jsonc
{
  "id": "<cart uuid from GET>",
  "version": 17,                   // only if the cart has one
  "lines": [
    {"id": 123456, "version": 3, "quantity": 3, "product_id": "4241", "sources": ["+SA","+SA","+SA"]},
    {"quantity": 1, "product_id": "10381", "sources": ["+SA"]}     // new line: no id/version
  ]
}
```
- To **remove** a product, leave its line out.
- Line order: the client sorts by its local `order` field, newest first. Order is cosmetic.
- The response is the new cart (same shape as GET). Expect a version conflict if another device changed the cart in between. Re-GET, merge, and retry.

#### `sources`: attribution codes

There is one entry per user click: `"+<code>"` for each increment, `"-<code>"` for each decrement.
For quantity `n` added in one go, send `n / increment_bunch_amount` copies of `"+SA"`.

| Code | Origin |
|---|---|
| `SA` | Search |
| `CT` | Category browsing |
| `CA` | Cart |
| `MR` | My regulars |
| `SR` | Similar to my regulars |
| `SC` | Similar (cart) |
| `XS` | Cross-selling |
| `PL` | Product link |
| `SL` | Shopping list |

The field looks like analytics only, but always send a consistent value (e.g. `"+SA"` repeated `ceil(quantity / increment_bunch_amount)` times).

#### Other cart endpoints

| Method | Path | Notes |
|---|---|---|
| POST | `/api/customers/{uuid}/shopping-lists/create-with-products/` | `{"name","products":[...]}` → `{id}` |
| POST | `/api/customers/{uuid}/tooltips/cart-to-list/` | UI only |

---

## 7. Checkout and orders (all [BUNDLE], auth)

### 7.1 Flow used by the web app

```
1. POST /customers/{uuid}/checkouts/                  {"cart": <PUT-cart body>}  → Checkout
2. GET  /customers/{uuid}/addresses/                  → pick the address id
3. GET  /customers/{uuid}/addresses/{addr}/slots/?size=<n>   → pick an available slot
4. PUT  /customers/{uuid}/checkouts/{co}/delivery-info/  {"address":{"id":A},"slot":{"id":S}}
5. PUT  /customers/{uuid}/checkouts/{co}/phone-number/   <contact info>  (only if missing)
6. GET  /customers/{uuid}/payment-cards/              → pick the card (default_card=true)
7. PUT  /customers/{uuid}/checkouts/{co}/payment-method/ {"payment_method":{"id":<card id>}}
8. POST /customers/{uuid}/checkouts/{co}/confirm/     (optional header x-browser-info)
      201 → {"order_id": ...}                        done
      202 → {...}  SCA / 3-D Secure needed → poll GET .../status/?supports_new_polling_states=true
                   and/or GET .../authentication-detail/  (the user must finish 3DS)
```

Legacy confirm: `POST /customers/{uuid}/checkouts/{co}/orders/` (no body).

### 7.2 `Checkout` object

```jsonc
{
  "id": 987654,
  "address": Address | null,
  "slot": Slot | null,
  "cart": Cart,                     // same as §6.2
  "summary": {...},                 // totals: products, delivery fee, total
  "payment_method": {...} | null,
  "customer_phone": "...",
  "order_id": null                  // set once confirmed
}
```

Other checkout endpoints:

| Method | Path | Body |
|---|---|---|
| GET | `/customers/{uuid}/checkouts/{co}/` | |
| POST | `/customers/{uuid}/checkouts/address/validate/` | `{"address_id","checkout_id"}` |
| POST | `/customers/{uuid}/checkouts/{co}/remove-lines/` | `{"product_ids":[...]}`: removes products that became unavailable |
| POST | `/customers/{uuid}/checkouts/{co}/payment-methods/bizum/` | `{phone...}` |
| PUT | `/customers/{uuid}/checkouts/{co}/authentication/cancel/` | |

### 7.3 `Slot`

`GET /customers/{uuid}/addresses/{address_id}/slots/?size={n}` → `{"results":[Slot]}`
```jsonc
{"id": "…", "start": "2026-12-22T09:00:00Z", "end": "2026-12-22T10:00:00Z",
 "available": true, "open": true, "price": "7.21",
 "cutoff_time": "2026-12-21T…", "timezone": "Europe/Madrid"}
```
The web app groups slots by day (`start`).

### 7.4 `Address`

`GET /customers/{uuid}/addresses/` → `{"results":[Address]}`
```jsonc
{"id": 1, "address": "Calle …", "address_detail": "3ºB", "comments": "",
 "postal_code": "46001", "town": "Valencia", "latitude": 39.4, "longitude": -0.37,
 "permanent_address": true, "entered_manually": false, "category": "...", "ui_content": {...}}
```
Others: `POST /customers/{uuid}/address/` (create), `PATCH /addresses/{id}/make_default/`,
`DELETE /addresses/{id}/`, `GET /addresses/autocomplete|forward|reverse|suggestion|accuracy/`.

### 7.5 Payment cards

`GET /customers/{uuid}/payment-cards/` → `{"results":[...]}`
```jsonc
{"id": 42, "credit_card_number": "************1234", "credit_card_type": 1,
 "default_card": true, "expiration_status": "valid", "expires_month": "08", "expires_year": "2028"}
```
New cards are added through an iframe from the payment provider:
`POST /customers/{uuid}/payment-cards/new/` `{"ok_url","ko_url"}` → `{params,...}`. **Out of
scope for an MCP**: the user adds cards in the web or app.

### 7.6 Orders

| Method | Path | Notes |
|---|---|---|
| GET | `/customers/{uuid}/orders/?page=1[&status=…]` | `{"results":[Order],"next_page":…}` |
| GET | `/customers/{uuid}/orders/{id}/` | `Order` with `status_ui`, `address`, `slot`, `payment_method`, `warehouse_code` |
| GET | `/customers/{uuid}/orders/{id}/lines/prepared/` | `ordered_quantity`, `prepared_quantity`, `preparation_result`, `total_prepared_price` |
| GET | `/customers/{uuid}/orders/{id}/repeat/` | Lines to re-add an old order to the cart |
| GET | `/customers/{uuid}/orders/{id}/receipt/` | `Accept: application/pdf` |
| DELETE | `/customers/{uuid}/orders/{id}/` | Cancel order |
| PUT/DELETE | `/customers/{uuid}/orders/{id}/cart/draft/` | Edit a placed order (before cutoff) |
| POST | `/customers/{uuid}/orders/{id}/cart/validate-merge/` | `{"cart": …}` |
| POST | `/customers/{uuid}/orders/{id}/remove-lines/` | `{"product_ids":[…]}` |

### 7.7 Shopping lists (auth)

`GET/POST /customers/{uuid}/shopping-lists/`, `GET/DELETE …/{list}/`,
`POST …/{list}/products/`, `PUT …/{list}/products/{pid}/quantity/`,
`POST …/create-with-product(s)/`, `GET …/{list}/suggested-products/`,
`GET …/{list}/search/product-suggestions/`. A possible alternative to writing straight to the cart.

---

## 8. Constants

| Name | Value |
|---|---|
| Minimum order | 50 € (`MIN_PURCHASE`) |
| Max water per order | 100 L |
| Languages | `es`, `vai`, `ca`, `en`, `eu` (Algolia index: `es`/`en`/`ca` only) |
| Web build | `v10417` (sent as `x-version`) |
| localStorage keys | `MO-user` (tokens), `MO-cart` (logged-out cart) |
| Cookies | `__mo_da` (`warehouse`, `postalCode`), `__mo_ui` (`language`), `__mo_ca` (consent) |
