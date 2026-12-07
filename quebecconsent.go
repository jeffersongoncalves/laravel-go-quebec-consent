// Package quebecconsent is Quebec Law 25 consent (s. 14: manifest, free, enlightened, for
// specific purposes) for Laravel for Go. The append-only ledger is the privacy engine's
// (privacy.From(ctx).Grant/Revoke/Has/History); this package adds the default marketing purpose,
// a POST quebec/consent endpoint for cookie banners that records a user's or a visitor's choice,
// and claiming a visitor's choices when they log in.
package quebecconsent

import (
	"crypto/rand"
	"errors"
	"net/http"
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"github.com/jeffersongoncalves/laravel-go-privacy"
)

// Cookie holds a visitor's anonymous id.
const Cookie = "quebec_consent_id"

// Marketing is the marketing purpose of the PHP package's config: terms version 2026-11, grants
// last a year. Declare it in privacy.Config.Purposes["marketing"].
func Marketing() privacy.Purpose {
	return privacy.Purpose{Version: "2026-11", ExpiresAfter: privacy.Years(1)}
}

// Choice is what the banner posts.
type Choice struct {
	Purpose string `json:"purpose"`
	Granted *bool  `json:"granted"`
	// Source defaults to banner.
	Source string `json:"source"`
}

// Config is the endpoint's path and the subject kind of logged-in users.
type Config struct {
	// Route defaults to quebec/consent (QUEBEC_CONSENT_ROUTE).
	Route string
	// UserKind is the privacy.Subject kind of a logged-in user; defaults to User.
	UserKind string
}

// Package registers the endpoint in the web group.
type Package struct {
	configure []func(cfg *Config)
	config    Config
}

// New returns the package. configure runs after the env vars.
func New(configure ...func(cfg *Config)) *Package { return &Package{configure: configure} }

// Register reads QUEBEC_CONSENT_ROUTE and adds POST <route> (named quebec-consent.store).
func (p *Package) Register(app *laravel.Registrar) error {
	cfg := Config{Route: app.Env().String("QUEBEC_CONSENT_ROUTE", "quebec/consent"), UserKind: "User"}
	for _, c := range p.configure {
		c(&cfg)
	}
	p.config = cfg
	app.Web(func(route *routing.Router, _ *config.Config) {
		route.Post("/"+strings.Trim(cfg.Route, "/"), p.Record).Name("quebec-consent.store")
	})
	return nil
}

// Record handles POST quebec/consent with {"purpose": "marketing", "granted": true}: records the
// logged-in user's choice, or a visitor's under the anonymous id of the Cookie (set when
// missing). Answers {"purpose", "action", "version", "expires_at"}; 422 for a bad body or an
// undeclared purpose.
func (p *Package) Record(r *web.Request) *web.Response {
	choice, err := r.JSON[Choice]()
	if err != nil || choice.Purpose == "" || choice.Granted == nil {
		return unprocessable(`Send {"purpose": string, "granted": bool}.`)
	}
	var subject privacy.ConsentSubject
	var newID string
	switch {
	case auth.ID(r) != "":
		subject = privacy.ForUser(privacy.NewSubject(p.config.UserKind, auth.ID(r)))
	case r.CookieValue(Cookie) != "":
		subject = privacy.ForVisitor(r.CookieValue(Cookie))
	default:
		newID = rand.Text()
		subject = privacy.ForVisitor(newID)
	}
	details := privacy.DetailsFrom(r)
	details.Source = choice.Source
	if details.Source == "" {
		details.Source = "banner"
	}
	engine := privacy.From(r)
	record := engine.Revoke
	if *choice.Granted {
		record = engine.Grant
	}
	saved, err := record(r, subject, choice.Purpose, details)
	if errors.Is(err, privacy.ErrUnknownPurpose) {
		return unprocessable(err.Error())
	}
	if err != nil {
		return web.Fail(err)
	}
	res := web.JSON(map[string]any{"purpose": saved.Purpose, "action": saved.Action, "version": saved.Version, "expires_at": saved.ExpiresAt})
	if newID != "" {
		res = res.WithCookie(&http.Cookie{Name: Cookie, Value: newID, Path: "/", MaxAge: int((365 * 24 * time.Hour).Seconds())})
	}
	return res
}

func unprocessable(message string) *web.Response {
	return web.JSON(map[string]string{"message": message}).WithStatus(http.StatusUnprocessableEntity)
}

// ClaimVisitor carries the visitor's choices (from the Cookie) over to user after a login.
// Returns the records created; none without the cookie.
func ClaimVisitor(r *web.Request, user privacy.Subject) ([]privacy.ConsentRecord, error) {
	id := r.CookieValue(Cookie)
	if id == "" {
		return nil, nil
	}
	return privacy.From(r).Claim(r, id, user)
}
