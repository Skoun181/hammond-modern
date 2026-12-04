package controllers

import (
	"testing"
	"time"
	"net/http/httptest"
	"strings"

	"github.com/akhilrex/hammond/db"
	"github.com/gin-gonic/gin"
)

func TestOIDCMappingAndConfiguration(t *testing.T) {
	t.Setenv("SESSION_COOKIE_SECURE", "1")
	t.Setenv("HAMMOND_OIDC_ISSUER", "https://auth.example.test/application/o/hammond/")
	t.Setenv("HAMMOND_OIDC_CLIENT_ID", "hammond")
	t.Setenv("HAMMOND_OIDC_CLIENT_SECRET", "test-secret")
	t.Setenv("HAMMOND_OIDC_REDIRECT_URI", "https://hammond.example.test/api/auth/oidc/callback")
	t.Setenv("HAMMOND_OIDC_GROUP", "allowed")
	t.Setenv("HAMMOND_OIDC_SUBJECT_MAP", `{"subject-1":"local-user-1","subject-2":"local-user-2"}`)
	s := loadOIDCSettings()
	if !s.Enabled { t.Fatal("complete configuration disabled") }
	if got := oidcMappedID(s, "subject-2", []string{"allowed"}); got != "local-user-2" {
		t.Fatal("incorrect local account mapping")
	}
	for _, entry := range []struct{ subject string; groups []string }{
		{"subject-1", []string{"other"}}, {"unmapped", []string{"allowed"}}, {"", []string{"allowed"}}, {"subject-1", nil},
	} {
		if oidcMappedID(s, entry.subject, entry.groups) != "" { t.Fatal("unauthorized mapping") }
	}
	t.Setenv("HAMMOND_OIDC_SUBJECT_MAP", `{"a":"same","b":"same"}`)
	if loadOIDCSettings().Enabled { t.Fatal("duplicate account mapping accepted") }
	t.Setenv("HAMMOND_OIDC_SUBJECT_MAP", `{"subject-1":"local-user-1"}`)
	t.Setenv("SESSION_COOKIE_SECURE", "0")
	if loadOIDCSettings().Enabled { t.Fatal("insecure cookie configuration accepted") }
}

func TestOIDCStateOneTimeAndBrowserBound(t *testing.T) {
	flows := oidcTransactions{pending: map[string]oidcTransaction{}}
	state, expected, err := flows.create()
	if err != nil { t.Fatal(err) }
	if _, ok := flows.take(state, "wrong"); ok { t.Fatal("unbound state accepted") }
	actual, ok := flows.take(state, state)
	if !ok || actual.Nonce != expected.Nonce || actual.Verifier != expected.Verifier { t.Fatal("valid state rejected") }
	if _, ok := flows.take(state, state); ok { t.Fatal("state replay accepted") }
	expired, entry, err := flows.create()
	if err != nil { t.Fatal(err) }
	entry.Expires = time.Now().Add(-time.Second)
	flows.pending[expired] = entry
	if _, ok := flows.take(expired, expired); ok { t.Fatal("expired state accepted") }
}

func TestOIDCSettingsNeverExposeSecretsOrOtherMappings(t *testing.T) {
	t.Setenv("SESSION_COOKIE_SECURE", "1")
	t.Setenv("HAMMOND_OIDC_ISSUER", "https://auth.example.test/application/o/hammond/")
	t.Setenv("HAMMOND_OIDC_CLIENT_ID", "hammond")
	t.Setenv("HAMMOND_OIDC_CLIENT_SECRET", "secret-must-not-leak")
	t.Setenv("HAMMOND_OIDC_REDIRECT_URI", "https://hammond.example.test/api/auth/oidc/callback")
	t.Setenv("HAMMOND_OIDC_GROUP", "allowed")
	t.Setenv("HAMMOND_OIDC_SUBJECT_MAP", `{"subject-1":"local-user-1","private-other-subject":"other-private-user"}`)
	r := gin.New()
	api := r.Group("/api")
	RegisterOIDCAnonController(api)
	api.Use(func(c *gin.Context) {
		var user db.User
		user.ID, user.Email = "local-user-1", "admin@example.org"
		c.Set("userId", user.ID)
		c.Set("userModel", user)
		c.Next()
	})
	RegisterOIDCSettingsController(api)
	for _, path := range []string{"/api/auth/oidc/status", "/api/integrations/oidc/settings"} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != 200 { t.Fatalf("unexpected status: %d", w.Code) }
		body := w.Body.String()
		if strings.Contains(body, "secret-must-not-leak") || strings.Contains(body, "private-other-subject") ||
			strings.Contains(body, "other-private-user") || strings.Contains(body, "subject-1") {
			t.Fatal("sensitive settings exposed")
		}
		if w.Header().Get("Cache-Control") != "no-store" { t.Fatal("missing cache control") }
		if path == "/api/integrations/oidc/settings" &&
			(!strings.Contains(body, `"localUserId":"local-user-1"`) || !strings.Contains(body, `"localEmail":"admin@example.org"`)) {
			t.Fatal("current account information missing")
		}
		if path == "/api/auth/oidc/status" && strings.Contains(body, "admin@example.org") {
			t.Fatal("account information exposed by public status")
		}
	}
}

func TestOIDCSettingsRequiresCurrentUserModel(t *testing.T) {
	r := gin.New()
	api := r.Group("/api")
	RegisterOIDCSettingsController(api)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest("GET", "/api/integrations/oidc/settings", nil))
	if w.Code != 401 { t.Fatalf("expected 401, got %d", w.Code) }
}
