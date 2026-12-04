package controllers

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/akhilrex/hammond/db"
	"github.com/akhilrex/hammond/service"
	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/gin-gonic/gin"
	"golang.org/x/oauth2"
)

const oidcCookie = "__Host-hammond_oidc"
const oidcCallbackPath = "/api/auth/oidc/callback"
const oidcTransactionTTL = 5 * time.Minute

type oidcSettings struct {
	Issuer, ClientID, Secret, RedirectURI, Group string
	Subjects map[string]string
	Configured, Enabled bool
}

func oidcHTTPS(value string) (*url.URL, bool) {
	u, err := url.Parse(value)
	return u, err == nil && u != nil && u.Scheme == "https" && u.Hostname() != "" &&
		u.User == nil && u.RawQuery == "" && u.Fragment == "" && !u.ForceQuery
}

func loadOIDCSettings() oidcSettings {
	get := func(key string) string { return strings.TrimSpace(os.Getenv(key)) }
	s := oidcSettings{
		Issuer: get("HAMMOND_OIDC_ISSUER"), ClientID: get("HAMMOND_OIDC_CLIENT_ID"),
		Secret: get("HAMMOND_OIDC_CLIENT_SECRET"), RedirectURI: get("HAMMOND_OIDC_REDIRECT_URI"),
		Group: get("HAMMOND_OIDC_GROUP"),
	}
	mapping := get("HAMMOND_OIDC_SUBJECT_MAP")
	if s.Group == "" { s.Group = "hammond-users" }
	s.Configured = s.Issuer != "" || s.ClientID != "" || s.Secret != "" || s.RedirectURI != "" || mapping != ""
	i, issuerOK := oidcHTTPS(s.Issuer)
	r, redirectOK := oidcHTTPS(s.RedirectURI)
	if !issuerOK || !redirectOK || i == nil || r == nil || r.EscapedPath() != oidcCallbackPath ||
		s.ClientID == "" || s.Secret == "" || os.Getenv("SESSION_COOKIE_SECURE") != "1" ||
		json.Unmarshal([]byte(mapping), &s.Subjects) != nil || len(s.Subjects) == 0 || len(s.Subjects) > 1024 {
		return s
	}
	// Explicit subject -> existing immutable Hammond user ID. Never link by email or role claims.
	seen := map[string]bool{}
	for subject, id := range s.Subjects {
		if subject == "" || id == "" || strings.TrimSpace(subject) != subject ||
			strings.TrimSpace(id) != id || len(subject) > 255 || len(id) > 255 || seen[id] {
			return s
		}
		seen[id] = true
	}
	s.Enabled = true
	return s
}

type oidcTransaction struct {
	Nonce, Verifier string
	Expires time.Time
}
type oidcTransactions struct {
	mu sync.Mutex
	pending map[string]oidcTransaction
}

var oidcFlows = oidcTransactions{pending: map[string]oidcTransaction{}}

func oidcRandom() (string, error) {
	var b [32]byte
	if _, err := rand.Read(b[:]); err != nil { return "", err }
	return base64.RawURLEncoding.EncodeToString(b[:]), nil
}

func (t *oidcTransactions) create() (string, oidcTransaction, error) {
	state, err := oidcRandom()
	if err != nil { return "", oidcTransaction{}, err }
	nonce, err := oidcRandom()
	if err != nil { return "", oidcTransaction{}, err }
	verifier, err := oidcRandom()
	if err != nil { return "", oidcTransaction{}, err }
	now := time.Now()
	entry := oidcTransaction{Nonce: nonce, Verifier: verifier, Expires: now.Add(oidcTransactionTTL)}
	t.mu.Lock()
	defer t.mu.Unlock()
	for k, v := range t.pending {
		if !v.Expires.After(now) { delete(t.pending, k) }
	}
	if len(t.pending) >= 1024 { return "", oidcTransaction{}, errors.New("too many pending logins") }
	t.pending[state] = entry
	return state, entry, nil
}

func (t *oidcTransactions) take(state, cookie string) (oidcTransaction, bool) {
	if len(state) != 43 || len(cookie) != 43 || subtle.ConstantTimeCompare([]byte(state), []byte(cookie)) != 1 {
		return oidcTransaction{}, false
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	entry, ok := t.pending[state]
	delete(t.pending, state)
	return entry, ok && entry.Expires.After(time.Now())
}

func oidcNoCache(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	c.Header("Referrer-Policy", "no-referrer")
}

func oidcStateCookie(c *gin.Context, value string, age int) {
	http.SetCookie(c.Writer, &http.Cookie{Name: oidcCookie, Value: value, Path: "/", MaxAge: age,
		Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode})
}

func oidcFail(c *gin.Context, reason string) {
	// Fixed diagnostic labels only. No raw error, callback query, token, or credentials.
	log.Printf("OIDC login rejected: %s", reason)
	oidcStateCookie(c, "", -1)
	c.Redirect(http.StatusSeeOther, "/login?sso="+reason)
}

func oidcProvider(ctx context.Context, s oidcSettings) (context.Context, *oidc.Provider, *oauth2.Config, error) {
	client := &http.Client{Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	ctx = oidc.ClientContext(ctx, client)
	p, err := oidc.NewProvider(ctx, s.Issuer)
	if err != nil { return ctx, nil, nil, err }
	var metadata struct { JWKS string `json:"jwks_uri"` }
	if err := p.Claims(&metadata); err != nil { return ctx, nil, nil, err }
	issuer, _ := oidcHTTPS(s.Issuer)
	endpoint := p.Endpoint()
	for _, raw := range []string{endpoint.AuthURL, endpoint.TokenURL, metadata.JWKS} {
		u, ok := oidcHTTPS(raw)
		if !ok || !strings.EqualFold(u.Host, issuer.Host) {
			return ctx, nil, nil, errors.New("invalid provider endpoint")
		}
	}
	endpoint.AuthStyle = oauth2.AuthStyleInHeader
	config := &oauth2.Config{ClientID: s.ClientID, ClientSecret: s.Secret, RedirectURL: s.RedirectURI,
		Endpoint: endpoint, Scopes: []string{oidc.ScopeOpenID, "profile"}}
	return ctx, p, config, nil
}

func oidcMappedID(s oidcSettings, subject string, groups []string) string {
	id := s.Subjects[subject]
	if !s.Enabled || subject == "" || id == "" { return "" }
	for _, group := range groups {
		if group == s.Group { return id }
	}
	return ""
}

func RegisterOIDCAnonController(router *gin.RouterGroup) {
	router.GET("/auth/oidc/status", func(c *gin.Context) {
		oidcNoCache(c)
		c.JSON(http.StatusOK, gin.H{"enabled": loadOIDCSettings().Enabled})
	})
	router.POST("/auth/oidc/start", func(c *gin.Context) {
		oidcNoCache(c)
		s := loadOIDCSettings()
		if !s.Enabled { oidcFail(c, "disabled"); return }
		redirect, _ := oidcHTTPS(s.RedirectURI)
		if !sessionOrigin(c) || !strings.EqualFold(c.Request.Host, redirect.Host) {
			c.Status(http.StatusForbidden)
			return
		}
		ctx, cancel := context.WithTimeout(c.Request.Context(), 15*time.Second)
		defer cancel()
		_, _, config, err := oidcProvider(ctx, s)
		if err != nil { oidcFail(c, "provider"); return }
		state, entry, err := oidcFlows.create()
		if err != nil { oidcFail(c, "provider"); return }
		oidcStateCookie(c, state, int(oidcTransactionTTL.Seconds()))
		c.Redirect(http.StatusSeeOther, config.AuthCodeURL(state, oidc.Nonce(entry.Nonce), oauth2.S256ChallengeOption(entry.Verifier)))
	})
	router.GET("/auth/oidc/callback", func(c *gin.Context) {
		oidcNoCache(c)
		s := loadOIDCSettings()
		if !s.Enabled { oidcFail(c, "disabled"); return }
		redirect, _ := oidcHTTPS(s.RedirectURI)
		if !strings.EqualFold(c.Request.Host, redirect.Host) { oidcFail(c, "state"); return }
		cookie, _ := c.Cookie(oidcCookie)
		entry, ok := oidcFlows.take(c.Query("state"), cookie)
		oidcStateCookie(c, "", -1)
		if !ok || c.Query("error") != "" || c.Query("code") == "" { oidcFail(c, "state"); return }
		ctx, cancel := context.WithTimeout(c.Request.Context(), 20*time.Second)
		defer cancel()
		ctx, provider, config, err := oidcProvider(ctx, s)
		if err != nil { oidcFail(c, "provider"); return }
		token, err := config.Exchange(ctx, c.Query("code"), oauth2.VerifierOption(entry.Verifier))
		if err != nil { oidcFail(c, "exchange"); return }
		raw, ok := token.Extra("id_token").(string)
		if !ok || raw == "" { oidcFail(c, "token"); return }
		verified, err := provider.Verifier(&oidc.Config{ClientID: s.ClientID, SupportedSigningAlgs: []string{"RS256"}}).Verify(ctx, raw)
		if err != nil || verified == nil || subtle.ConstantTimeCompare([]byte(verified.Nonce), []byte(entry.Nonce)) != 1 {
			oidcFail(c, "token"); return
		}
		var claims struct {
			Groups []string `json:"groups"`
			AuthorizedParty string `json:"azp"`
		}
		if err := verified.Claims(&claims); err != nil ||
			(claims.AuthorizedParty != "" && claims.AuthorizedParty != s.ClientID) ||
			(len(verified.Audience) > 1 && claims.AuthorizedParty != s.ClientID) {
			oidcFail(c, "token"); return
		}
		id := oidcMappedID(s, verified.Subject, claims.Groups)
		if id == "" { oidcFail(c, "denied"); return }
		var user db.User
		if err := db.DB.Where("id = ? AND deleted_at IS NULL", id).First(&user).Error; err != nil || user.ID == "" || user.IsDisabled {
			oidcFail(c, "denied"); return
		}
		tokens, err := service.NewFederatedSession(&user)
		if err != nil { oidcFail(c, "session"); return }
		sessionCookies(c, tokens, true)
		c.Redirect(http.StatusSeeOther, "/login?sso=success")
	})
}

func RegisterOIDCSettingsController(router *gin.RouterGroup) {
	router.GET("/integrations/oidc/settings", func(c *gin.Context) {
		oidcNoCache(c)
		s := loadOIDCSettings()
		safeURL := func(value string) string {
			if _, ok := oidcHTTPS(value); !ok { return "" }
			return value
		}
		userID := c.GetString("userId")
		model, _ := c.Get("userModel")
		user, ok := model.(db.User)
		if !ok || userID == "" || user.ID != userID || user.IsDisabled {
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}
		mapped := false
		for _, id := range s.Subjects { if id == userID { mapped = true } }
		// Never return the secret or other users' subject mappings.
		c.JSON(http.StatusOK, gin.H{"enabled": s.Enabled, "configured": s.Configured,
			"issuer": safeURL(s.Issuer), "clientId": s.ClientID, "redirectUri": safeURL(s.RedirectURI),
			"group": s.Group, "secretSet": s.Secret != "", "secureCookie": os.Getenv("SESSION_COOKIE_SECURE") == "1",
			"localUserId": userID, "localEmail": user.Email, "mapped": mapped && s.Enabled, "ssoMaxMinutes": int(service.FederatedLifetime.Minutes())})
	})
}
