![Laravel Go Quebec Consent](banners/laravel-go-quebec-consent.png)

# Laravel Go Quebec Consent

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-quebec-consent?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-quebec-consent/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-quebec-consent/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-quebec-consent/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-quebec-consent?style=flat-square)](LICENSE.md)

Quebec Law 25 consent (s. 14: manifest, free, enlightened, for specific purposes) for [Laravel for Go](https://go.laravel.com): a `POST quebec/consent` endpoint for cookie banners that records a user's or a visitor's choice in the append-only ledger of [laravel-go-privacy](https://github.com/jeffersongoncalves/laravel-go-privacy), the `marketing` purpose, and claiming a visitor's choices when they log in. Purposes are declared on [laravel-go-quebec](https://github.com/jeffersongoncalves/laravel-go-quebec).

Go port of [jeffersongoncalves/laravel-quebec-consent](https://github.com/jeffersongoncalves/laravel-quebec-consent).

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-quebec-consent
```

```go
import (
	"github.com/jeffersongoncalves/laravel-go-privacy"
	"github.com/jeffersongoncalves/laravel-go-quebec"
	"github.com/jeffersongoncalves/laravel-go-quebec-consent"
)

laravel.Options{
	Packages: []laravel.Package{
		quebec.New(func(cfg *privacy.Config) {
			cfg.Purposes = map[string]privacy.Purpose{"marketing": quebecconsent.Marketing()} // 2026-11, 1 year
		}),
		quebecconsent.New(),
	},
}
```

| Env | Default | |
|---|---|---|
| `QUEBEC_CONSENT_ROUTE` | `quebec/consent` | Path of the endpoint (web group, named `quebec-consent.store`) |

`quebecconsent.New(func(cfg *quebecconsent.Config){ cfg.UserKind = "Customer" })` sets the subject kind recorded for logged-in users (default `User`; the id is `auth.ID`).

## Usage

The banner posts JSON:

```js
fetch('/quebec/consent', {method: 'POST', headers: {'Content-Type': 'application/json'},
  body: JSON.stringify({purpose: 'marketing', granted: true})})
// {"purpose": "marketing", "action": "granted", "version": "2026-11", "expires_at": "..."}
```

A visitor gets an anonymous id in the `quebec_consent_id` cookie. After a login, carry their choices over:

```go
quebecconsent.ClaimVisitor(r, privacy.NewSubject("User", user.ID))

privacy.From(r).Has(r, privacy.ForUser(subject), "marketing", "") // current terms, unexpired
```

A bad body or an undeclared purpose answers `422`; other errors come back as `error`. Differences from the PHP package: no login event listener (call `ClaimVisitor`), and the ledger is the engine's `privacy_consent_records`.

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
