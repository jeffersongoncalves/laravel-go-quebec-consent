package quebecconsent_test

import (
	"encoding/json"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"github.com/jeffersongoncalves/laravel-go-privacy"
	"github.com/jeffersongoncalves/laravel-go-quebec"
	"github.com/jeffersongoncalves/laravel-go-quebec-consent"
)

func TestVisitorGrantsRevokesAndIsClaimed(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{
		Drivers: []db.Driver{sqlite.Driver},
		Packages: []laravel.Package{
			quebec.New(func(cfg *privacy.Config) {
				cfg.Purposes = map[string]privacy.Purpose{"marketing": quebecconsent.Marketing()}
			}),
			quebecconsent.New(),
		},
		Routes: laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Post("/claim", func(r *web.Request) *web.Response {
				records, err := quebecconsent.ClaimVisitor(r, privacy.NewSubject("User", 7))
				if err != nil {
					return web.Fail(err)
				}
				return web.JSON(len(records))
			})
		}},
	}, laraveltest.Env(map[string]string{
		"APP_KEY":         "base64:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=",
		"QUEBEC_HASH_KEY": "quebec-secret",
		"DATABASE_URL":    "sqlite::memory:",
	}), laraveltest.RefreshDatabase)

	granted := client.PostJSON("/quebec/consent", map[string]any{"purpose": "marketing", "granted": true}).AssertOK()
	var body map[string]any
	if err := json.Unmarshal([]byte(granted.Body), &body); err != nil {
		t.Fatal(err)
	}
	if body["action"] != "granted" || body["version"] != "2026-11" || body["expires_at"] == nil {
		t.Errorf("body = %v: marketing grants last a year", body)
	}
	if granted.Header.Get("Set-Cookie") == "" {
		t.Error("a new visitor gets an anonymous id")
	}

	client.PostJSON("/quebec/consent", map[string]any{"purpose": "marketing", "granted": false}).AssertOK()
	client.PostJSON("/quebec/consent", map[string]any{"purpose": "newsletter", "granted": true}).AssertStatus(422)
	client.PostJSON("/quebec/consent", map[string]any{"purpose": "marketing"}).AssertStatus(422)

	records, err := model.Query[privacy.ConsentRecord]().OrderBy("id").Get(client.Context())
	if err != nil || len(records) != 2 {
		t.Fatal(records, err)
	}
	if records[0].AnonymousID == nil || *records[0].AnonymousID != *records[1].AnonymousID {
		t.Error("same visitor")
	}
	if records[1].Action != "revoked" || records[1].Source == nil || *records[1].Source != "banner" {
		t.Errorf("revoke = %+v", records[1])
	}

	client.Post("/claim", nil).AssertOK().AssertSee("1")
	has, err := privacy.From(client.Context()).Has(client.Context(), privacy.ForUser(privacy.NewSubject("User", 7)), "marketing", "")
	if err != nil || has {
		t.Errorf("claimed the revoke: has = %v, %v", has, err)
	}
}
