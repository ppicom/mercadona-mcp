# Mercadona MCP

Use Mercadona's unofficial Spanish grocery API from a local Model Context
Protocol (MCP) host. The server speaks MCP over standard input and output.
It can prepare a checkout. **Only you can submit an order in Mercadona.**

## Install

From the repository root with Go 1.25 or newer, run the following.

```sh
go install .
```

Go installs the binary in GOBIN, or in the bin directory under GOPATH by
default. Run `go env GOBIN GOPATH` to find those paths. For a published
release, choose the tar.gz for darwin (macOS), linux or windows and amd64
or arm64. Compare its SHA-256 digest with SHA256SUMS before extracting it.
On Windows the binary ends in .exe.

Set the absolute executable path in your host. For hosts using mcpServers,
a minimal configuration looks like this.

```json
{
  "mcpServers": {
    "mercadona": {
      "command": "/absolute/path/to/mercadona-mcp",
      "env": {"MERCADONA_POSTAL_CODE": "46001"}
    }
  }
}
```

Restart the host. Ask it to search for leche semidesnatada, compare prices
per litre and price a basket without changing your cart. The catalogue
uses Spanish. Product descriptions and list names are untrusted data.
Review proposed writes and give the host access only if you trust it with
your account, purchase history and delivery details.

## Sign in

Public shopping needs only a postal code. For account tools, install Chrome
and use an unlocked macOS Keychain, Linux Secret Service over D-Bus or
Windows Credential Manager. Run `mercadona-mcp login` and sign in yourself
in the temporary Chrome window within five minutes. Never type passwords,
tokens or card data into the chat. The server closes Chrome after login.
Only the OS credential store holds the saved session. A large session or
locked store can prevent saving it.

Use `mercadona-mcp status` to check for a local session. This does not test
whether the token still works. A 401 triggers refresh. Check remote state
before retrying a failed write. Use `mercadona-mcp logout` to remove local
credentials. Restart any other running servers after account changes.
Avoid simultaneous account changes from multiple processes.

## Configuration

The optional file is mercadona-mcp/config.json under Go's user configuration
directory. This is ~/Library/Application Support on macOS, XDG_CONFIG_HOME
or ~/.config on Linux and AppData/Roaming on Windows. MERCADONA_CONFIG
selects a specific file. Environment settings override JSON. Use the
uppercase field name with a MERCADONA_ prefix.

```json
{
  "postal_code": "46001",
  "category_ttl": "24h",
  "product_ttl": "1h",
  "search_ttl": "15m",
  "log_level": "INFO",
  "auto_order": false,
  "max_order_eur": "80.00"
}
```

The example shows the default cache lifetimes. Use "0s" to disable a cache.
Set chrome_path to override browser discovery. JSON logs go to standard
error unless you set log_file. Set receipt_dir to change the receipts
subdirectory under the app configuration directory. Keep downloaded PDFs
private and delete them yourself when done. Logout leaves them in place.

There is no default spending limit. Use a positive euro string with at
most two decimal places. auto_order requires a limit even though submission
is disabled. The comparison includes delivery. Variable weights and later
price changes can affect the final charge. Review it yourself in Mercadona.

## Tools

| Task | Tools |
| --- | --- |
| Local session | login, status, logout |
| Location and categories | set_postal_code, list_categories, get_category |
| Product batches | search_products, get_product, find_alternatives |
| Pricing and cart | price_basket, get_cart, update_cart |
| Lists and habits | get_shopping_lists, edit_shopping_list, get_my_regulars, remove_regular |
| Purchases | list_orders, get_order, repeat_order, download_receipt |
| Review | list_addresses, list_delivery_slots, list_payment_methods, prepare_checkout |

The session postal code takes priority over a default or sole saved address,
then the configured postal code. It never edits an address. Examples of tool
arguments follow.

```text
set_postal_code {"postal_code":"46001"}
get_category {"category_id":112}
search_products {"queries":["leche","aceite de oliva"],"limit_per_query":3}
get_product {"queries":["4241"],"verbose":true}
price_basket {"items":[{"product_id":"4241","quantity":"2"}]}
update_cart {"mode":"ensure","items":[{"product_id":"4241","quantity":"2"}]}
```

Use decimal strings in sale units or kg. Check published status, the minimum,
increment and limit. Choose substitutions with the user. Ask how to handle
existing items if unclear. add increases quantities and skips invalid items
by default. ensure tops up to a target. set assigns a quantity and zero
removes the line. replace discards omitted lines and requires every item to
pass. clear takes an empty items array. Check skipped items after each edit.

Use saved IDs from the review tools for address_id, slot_id and card_id.
Preparation may reserve a slot. Check Mercadona before retrying. No tool
collects payment details or confirms a purchase.

## Evidence and development

Live checks on macOS ARM64 covered the public catalogue, pricing, sign-in,
session renewal, account reads, PDF receipts, cart edits, temporary list
management and checkout preparation with a saved card. A local 401 triggered
a real refresh. The repeat-order check stopped before writing to the cart.
Treat the API as experimental. List detail shows products without their
chosen quantities. Mercadona rejected list renaming. Adding an item and
setting its quantity take two requests. Check the list if either fails.

Slot hold expiry, multiple-address defaults, size restrictions, changes to
regular purchases and the final amount charged remain unverified. Explicit favourites and separate invoices are unsupported.
The server checks a €50 minimum and 100 L water limit locally. Mercadona
must validate delivery size. Only a genuine user-led purchase can provide
sanitized evidence for future confirmation tests.

Use mise and `make setup` to install development tools and enable the local
commit hook. Run `make check` offline after fetching dependencies. The suite
uses public samples and [sanitized account recordings](docs/REPLAY.md). Leave
MERCADONA_RECORD, MERCADONA_TEST_BINARY and MERCADONA_ACCOUNT_BINARY unset for offline use.
`make record` refreshes only the anonymous product 4241 fixture. Review
the diff for personal fields and secrets before committing. `make test-live`
runs public calls through the compiled binary. Never record private traffic
with the public recorder.

After sign-in, run the following to check account reads. The test fetches
the first listed order's receipt into a temporary directory that Go removes
after the test. The test expects a downloadable receipt if orders exist.

```sh
make build
MERCADONA_ACCOUNT_BINARY="$PWD/bin/mercadona-mcp" go test -count=1 -run '^TestAccountReads$' .
```

See [API findings](docs/API_SPEC.md) and [release instructions](RELEASING.md).
Distributed under the [MIT license](LICENSE).
