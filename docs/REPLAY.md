# HTTP replay

Run `go test ./...` with no recording flags or live environment settings.
Offline tests use in-memory sessions and a mock credential store. The client
replays ordered HTTP exchanges from [testdata](../internal/mercadona/testdata).
A missing, extra or mismatched request fails the test without network fallback.
The stdio account test reuses recorded reads in the order requested by the MCP
client. It never uses the native credential store.

## Account recordings

| File | Recorded interactions |
| --- | --- |
| reads.json | Token renewal, address, warehouse, masked card, delivery slots, regular purchases, order list, detail, repeat lines and receipt request |
| lists.json | Temporary list creation, product addition, quantity changes, removal, reads and deletion |
| checkout.json | Cart reads and writes, product checks, checkout creation, delivery and payment selection, final review, cart restoration and slot availability |
| receipt.pdf | Blank single-page PDF rebuilt from the observed PDF version. All original objects, text, images and metadata are discarded. |

The recorder keeps the request method, normalized URL and body, response status,
warehouse header when present and selected JSON fields. It replaces tokens,
customer and resource IDs, warehouse, postal code, card digits, slot dates and
list names. It reduces purchase history to a small sample with substitute
product IDs and quantities. Prices for the fixed test product and quoted
delivery fee remain visible. Neither cookies nor authorization headers enter
the files. Only sanitized data reaches disk during recording.

The tests still simulate faults, concurrent changes and pagination. Some tests
change a recorded response in memory to check how the client handles those
conditions. No test records or simulates a successful order confirmation.

## Refresh one scenario

Sign in with `mercadona-mcp login`. Run one command at a time. Each command
needs a working session and one saved address. Read and checkout captures
also expect one valid default card and an available slot.

- `make record-account-reads` rotates the saved session and reads the first
  listed order. It needs a downloadable receipt and repeatable products.
- `make record-account-lists` creates and deletes a list named
  `MCP replay test`. It refuses to reuse an existing list with that name.
- `make record-account-checkout` requires an empty versioned cart. It adds
  four units of product 4241, selects the last available delivery slot and
  prepares checkout with the saved card. It then removes the test item and
  checks the cart and slot. This can leave a draft or temporary hold.
  Mercadona exposes no known operation to release it explicitly.
  The recorder blocks both confirmation routes.

Avoid editing the account while recording. If interrupted or a concurrent
change prevents cleanup, check the test list or cart in Mercadona. Review
`git diff -- internal/mercadona/testdata` for unexpected fields, identifiers
and private data before committing. Then run `make check` offline.

The separate `make record` command only refreshes the public product fixture.
