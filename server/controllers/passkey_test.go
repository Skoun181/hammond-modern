package controllers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/go-webauthn/webauthn/webauthn"
)

func TestPasskeyOriginAndChallenge(t *testing.T) {
	t.Setenv("HAMMOND_PASSKEY_ORIGIN", "https://hammond.home.lab")
	r := gin.New()
	RegisterPasskeyAnonController(r.Group("/api"))
	request := func(origin string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "https://hammond.home.lab/api/auth/passkey/login/begin", nil)
		req.Header.Set("Origin", origin)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w
	}
	if w := request("https://evil.example"); w.Code != 403 {
		t.Fatalf("cross origin: %d", w.Code)
	}
	w := request("https://hammond.home.lab")
	if w.Code != 200 {
		t.Fatalf("begin: %d %s", w.Code, w.Body.String())
	}
	var response struct {
		Transaction string `json:"transaction"`
		Options     struct {
			PublicKey struct {
				Challenge    string `json:"challenge"`
				Verification string `json:"userVerification"`
			} `json:"publicKey"`
		} `json:"options"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if response.Transaction == "" || response.Options.PublicKey.Challenge == "" || response.Options.PublicKey.Verification != "required" {
		t.Fatalf("missing secure challenge: %s", w.Body.String())
	}
	if _, ok := takePasskeyTransaction(response.Transaction, "register", "", "hammond.home.lab"); ok {
		t.Fatal("wrong mode accepted")
	}
	if _, ok := takePasskeyTransaction(response.Transaction, "login", "", "hammond.home.lab"); !ok {
		t.Fatal("valid challenge rejected")
	}
	if _, ok := takePasskeyTransaction(response.Transaction, "login", "", "hammond.home.lab"); ok {
		t.Fatal("challenge reused")
	}
}

func TestPasskeyConfigurationAndScope(t *testing.T) {
	for _, origin := range []string{"", "http://hammond.home.lab", "https://192.168.0.64", "https://hammond.home.lab/path"} {
		t.Setenv("HAMMOND_PASSKEY_ORIGIN", origin)
		if _, ok := loadPasskeyConfig(); ok {
			t.Fatalf("accepted %q", origin)
		}
	}
	if passkeyKey("one.example", []byte("id")) == passkeyKey("two.example", []byte("id")) {
		t.Fatal("RP scope collision")
	}
	token, ok := putPasskeyTransaction(&webauthn.SessionData{}, "register", "user-a", "one.example")
	if !ok {
		t.Fatal("cannot create transaction")
	}
	if _, ok := takePasskeyTransaction(token, "register", "user-b", "one.example"); ok {
		t.Fatal("wrong user accepted")
	}
	if _, ok := takePasskeyTransaction(token, "register", "user-a", "two.example"); ok {
		t.Fatal("wrong RP accepted")
	}
	if _, ok := takePasskeyTransaction(token, "register", "user-a", "one.example"); !ok {
		t.Fatal("valid transaction rejected")
	}
}
