package controllers

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/akhilrex/hammond/db"
	"github.com/akhilrex/hammond/service"
	"github.com/gin-gonic/gin"
	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
)

type passkeyUser struct {
	user        db.User
	credentials []webauthn.Credential
}

func (u passkeyUser) WebAuthnID() []byte   { return []byte(u.user.ID) }
func (u passkeyUser) WebAuthnName() string { return u.user.Email }
func (u passkeyUser) WebAuthnDisplayName() string {
	if u.user.Name != "" {
		return u.user.Name
	}
	return u.user.Email
}
func (u passkeyUser) WebAuthnCredentials() []webauthn.Credential { return u.credentials }

type passkeyConfig struct {
	origin, rp string
	web        *webauthn.WebAuthn
}

func loadPasskeyConfig() (passkeyConfig, bool) {
	origin := strings.TrimSpace(os.Getenv("HAMMOND_PASSKEY_ORIGIN"))
	u, err := url.Parse(origin)
	if err != nil || u == nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil ||
		u.Path != "" || u.RawQuery != "" || u.Fragment != "" || u.ForceQuery || net.ParseIP(u.Hostname()) != nil {
		return passkeyConfig{}, false
	}
	rp := strings.ToLower(u.Hostname())
	web, err := webauthn.New(&webauthn.Config{
		RPID: rp, RPDisplayName: "Hammond", RPOrigins: []string{origin},
		AuthenticatorSelection: protocol.AuthenticatorSelection{
			ResidentKey:        protocol.ResidentKeyRequirementRequired,
			RequireResidentKey: protocol.ResidentKeyRequired(),
			UserVerification:   protocol.VerificationRequired,
		},
	})
	return passkeyConfig{origin: origin, rp: rp, web: web}, err == nil
}
func passkeyRequest(c *gin.Context) (passkeyConfig, bool) {
	cfg, ok := loadPasskeyConfig()
	if !ok {
		c.JSON(503, gin.H{"error": "Passkeys sind nicht konfiguriert"})
		return cfg, false
	}
	u, _ := url.Parse(cfg.origin)
	if c.GetHeader("Origin") != cfg.origin || !strings.EqualFold(c.Request.Host, u.Host) {
		c.AbortWithStatus(403)
		return cfg, false
	}
	c.Header("Cache-Control", "no-store")
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 128<<10)
	return cfg, true
}
func passkeyKey(rp string, id []byte) string {
	sum := sha256.Sum256(append(append([]byte(rp), 0), id...))
	return hex.EncodeToString(sum[:])
}
func loadPasskeyUser(id, rp string) (passkeyUser, error) {
	var u passkeyUser
	if err := db.DB.Where("id = ? AND is_disabled = ? AND deleted_at IS NULL", id, false).First(&u.user).Error; err != nil {
		return u, err
	}
	var rows []db.Passkey
	if err := db.DB.Where("user_id = ? AND rp_id = ?", id, rp).Find(&rows).Error; err != nil {
		return u, err
	}
	for _, row := range rows {
		var cred webauthn.Credential
		if err := json.Unmarshal(row.Credential, &cred); err != nil {
			return u, err
		}
		u.credentials = append(u.credentials, cred)
	}
	return u, nil
}

type passkeyTransaction struct {
	session        webauthn.SessionData
	mode, user, rp string
	expires        time.Time
}

var passkeyTransactions = struct {
	sync.Mutex
	values map[string]passkeyTransaction
	starts map[string]passkeyRate
}{values: map[string]passkeyTransaction{}, starts: map[string]passkeyRate{}}

type passkeyRate struct {
	count int
	until time.Time
}

func allowPasskeyStart(remote string, now time.Time) bool {
	host, _, err := net.SplitHostPort(remote)
	if err != nil {
		host = remote
	}
	passkeyTransactions.Lock()
	defer passkeyTransactions.Unlock()
	for key, rate := range passkeyTransactions.starts {
		if !now.Before(rate.until) {
			delete(passkeyTransactions.starts, key)
		}
	}
	rate, found := passkeyTransactions.starts[host]
	if !found {
		if len(passkeyTransactions.starts) >= 1024 {
			return false
		}
		rate.until = now.Add(time.Minute)
	}
	if rate.count >= 60 {
		return false
	}
	rate.count++
	passkeyTransactions.starts[host] = rate
	return true
}
func putPasskeyTransaction(session *webauthn.SessionData, mode, user, rp string) (string, bool) {
	var random [32]byte
	if _, err := rand.Read(random[:]); err != nil {
		return "", false
	}
	token := base64.RawURLEncoding.EncodeToString(random[:])
	now := time.Now()
	passkeyTransactions.Lock()
	defer passkeyTransactions.Unlock()
	for key, value := range passkeyTransactions.values {
		if !now.Before(value.expires) {
			delete(passkeyTransactions.values, key)
		}
	}
	if len(passkeyTransactions.values) >= 1024 {
		return "", false
	}
	passkeyTransactions.values[token] = passkeyTransaction{*session, mode, user, rp, now.Add(5 * time.Minute)}
	return token, true
}
func takePasskeyTransaction(token, mode, user, rp string) (webauthn.SessionData, bool) {
	passkeyTransactions.Lock()
	defer passkeyTransactions.Unlock()
	value, ok := passkeyTransactions.values[token]
	if !ok || value.mode != mode || value.user != user || value.rp != rp {
		return webauthn.SessionData{}, false
	}
	delete(passkeyTransactions.values, token)
	return value.session, time.Now().Before(value.expires)
}
func passkeyStartAllowed(c *gin.Context) bool {
	if !allowPasskeyStart(c.Request.RemoteAddr, time.Now()) {
		c.JSON(429, gin.H{"error": "Zu viele Passkey-Anfragen. Bitte später erneut versuchen."})
		return false
	}
	return true
}
func passkeyOptions(c *gin.Context, options any, session *webauthn.SessionData, mode, user, rp string) {
	token, ok := putPasskeyTransaction(session, mode, user, rp)
	if !ok {
		c.Status(503)
		return
	}
	c.JSON(200, gin.H{"options": options, "transaction": token})
}
func RegisterPasskeyAnonController(r *gin.RouterGroup) {
	r.GET("/auth/passkey/status", func(c *gin.Context) {
		_, ok := loadPasskeyConfig()
		c.Header("Cache-Control", "no-store")
		c.JSON(200, gin.H{"enabled": ok})
	})
	r.POST("/auth/passkey/login/begin", func(c *gin.Context) {
		cfg, ok := passkeyRequest(c)
		if !ok || !passkeyStartAllowed(c) {
			return
		}
		options, session, err := cfg.web.BeginDiscoverableLogin(webauthn.WithUserVerification(protocol.VerificationRequired))
		if err != nil {
			c.Status(503)
			return
		}
		passkeyOptions(c, options, session, "login", "", cfg.rp)
	})
	r.POST("/auth/passkey/login/finish", func(c *gin.Context) {
		cfg, ok := passkeyRequest(c)
		if !ok || !passkeyStartAllowed(c) {
			return
		}
		session, ok := takePasskeyTransaction(c.GetHeader("X-Passkey-Transaction"), "login", "", cfg.rp)
		if !ok {
			c.Status(403)
			return
		}
		var owner passkeyUser
		var row db.Passkey
		handler := func(rawID, handle []byte) (webauthn.User, error) {
			if len(handle) == 0 {
				return nil, errors.New("missing user handle")
			}
			if err := db.DB.Where("key = ? AND rp_id = ?", passkeyKey(cfg.rp, rawID), cfg.rp).First(&row).Error; err != nil {
				return nil, err
			}
			if !bytes.Equal(handle, []byte(row.UserID)) {
				return nil, errors.New("user mismatch")
			}
			var err error
			owner, err = loadPasskeyUser(row.UserID, cfg.rp)
			return owner, err
		}
		cred, err := cfg.web.FinishDiscoverableLogin(handler, session, c.Request)
		if err != nil || cred == nil || cred.Authenticator.CloneWarning {
			c.Status(403)
			return
		}
		updated, err := json.Marshal(cred)
		if err != nil {
			c.Status(503)
			return
		}
		result := db.DB.Model(&db.Passkey{}).Where("key = ? AND user_id = ? AND credential = ?", row.Key, owner.user.ID, row.Credential).
			Update("credential", updated)
		if result.Error != nil || result.RowsAffected != 1 {
			c.Status(403)
			return
		}
		tokens, err := service.NewSession(&owner.user)
		if err != nil {
			c.Status(503)
			return
		}
		sendLogin(c, &owner.user, tokens)
	})
}
func RegisterPasskeyAuthController(r *gin.RouterGroup) {
	r.GET("/passkeys", func(c *gin.Context) {
		cfg, ok := loadPasskeyConfig()
		if !ok {
			c.Status(503)
			return
		}
		var rows []db.Passkey
		if err := db.DB.Where("user_id = ? AND rp_id = ?", c.GetString("userId"), cfg.rp).Find(&rows).Error; err != nil {
			c.Status(503)
			return
		}
		type item struct {
			ID        string    `json:"id"`
			Name      string    `json:"name"`
			CreatedAt time.Time `json:"createdAt"`
		}
		out := make([]item, 0, len(rows))
		for _, row := range rows {
			out = append(out, item{row.Key, row.Name, row.CreatedAt})
		}
		c.Header("Cache-Control", "no-store")
		c.JSON(200, out)
	})
	r.POST("/passkeys/begin", func(c *gin.Context) {
		cfg, ok := passkeyRequest(c)
		if !ok || !passkeyStartAllowed(c) {
			return
		}
		id := c.GetString("userId")
		user, err := loadPasskeyUser(id, cfg.rp)
		if err != nil || len(user.credentials) >= 20 {
			c.Status(403)
			return
		}
		excluded := make([]protocol.CredentialDescriptor, 0, len(user.credentials))
		for _, cred := range user.credentials {
			excluded = append(excluded, cred.Descriptor())
		}
		options, session, err := cfg.web.BeginRegistration(user, webauthn.WithExclusions(excluded))
		if err != nil {
			c.Status(503)
			return
		}
		passkeyOptions(c, options, session, "register", id, cfg.rp)
	})
	r.POST("/passkeys/finish", func(c *gin.Context) {
		cfg, ok := passkeyRequest(c)
		if !ok || !passkeyStartAllowed(c) {
			return
		}
		id := c.GetString("userId")
		session, ok := takePasskeyTransaction(c.GetHeader("X-Passkey-Transaction"), "register", id, cfg.rp)
		if !ok {
			c.Status(403)
			return
		}
		user, err := loadPasskeyUser(id, cfg.rp)
		if err != nil || len(user.credentials) >= 20 {
			c.Status(403)
			return
		}
		cred, err := cfg.web.FinishRegistration(user, session, c.Request)
		if err != nil || cred == nil {
			c.Status(403)
			return
		}
		data, err := json.Marshal(cred)
		if err != nil {
			c.Status(503)
			return
		}
		row := db.Passkey{Key: passkeyKey(cfg.rp, cred.ID), RPID: cfg.rp, UserID: id, Credential: data, Name: "Passkey"}
		if err = db.DB.Create(&row).Error; err != nil {
			c.Status(409)
			return
		}
		c.Status(201)
	})
	r.DELETE("/passkeys/:id", func(c *gin.Context) {
		cfg, ok := passkeyRequest(c)
		if !ok {
			return
		}
		result := db.DB.Where("key = ? AND user_id = ? AND rp_id = ?", c.Param("id"), c.GetString("userId"), cfg.rp).Delete(&db.Passkey{})
		if result.Error != nil {
			c.Status(503)
			return
		}
		if result.RowsAffected != 1 {
			c.Status(404)
			return
		}
		c.Status(204)
	})
}
