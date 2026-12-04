package service

import (
	"database/sql"
	"path/filepath"
	"testing"
	"time"

	"github.com/akhilrex/hammond/db"
)

func TestFederatedSessionDeadlineAndLocalMigration(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret-at-least-thirty-two-bytes")
	dir := t.TempDir()
	old, err := sql.Open("sqlite3", filepath.Join(dir, "hammond-sessions.db"))
	if err != nil { t.Fatal(err) }
	_, err = old.Exec(`CREATE TABLE sessions (access TEXT PRIMARY KEY, refresh TEXT NOT NULL UNIQUE,
		user_id TEXT NOT NULL, password_binding TEXT NOT NULL, access_until INTEGER NOT NULL,
		refresh_until INTEGER NOT NULL)`)
	if err != nil { old.Close(); t.Fatal(err) }
	_, err = old.Exec("INSERT INTO sessions VALUES ('old-access','old-refresh','old-user','old-binding',?,?)",
		time.Now().Add(time.Hour).Unix(), time.Now().Add(time.Hour).Unix())
	old.Close()
	if err != nil { t.Fatal(err) }

	previous := sessionDB
	if err := OpenSessions(dir); err != nil { t.Fatal(err) }
	t.Cleanup(func() { sessionDB.Close(); sessionDB = previous })
	var oldDeadline int64
	if err := sessionDB.QueryRow("SELECT federated_until FROM sessions WHERE access='old-access'").Scan(&oldDeadline); err != nil || oldDeadline != 0 {
		t.Fatalf("local session migration failed: %v", err)
	}

	var user db.User
	user.ID, user.Password = "test-user", "test-password-hash"
	deadline := time.Now().Add(2 * time.Minute).Unix()
	tokens, err := newSessionUntil(&user, deadline)
	if err != nil { t.Fatal(err) }
	var accessUntil, refreshUntil, federatedUntil int64
	if err := sessionDB.QueryRow("SELECT access_until,refresh_until,federated_until FROM sessions WHERE access=?",
		sessionDigest(tokens.Access)).Scan(&accessUntil, &refreshUntil, &federatedUntil); err != nil { t.Fatal(err) }
	if accessUntil != deadline || refreshUntil != deadline || federatedUntil != deadline {
		t.Fatal("federated session outlives deadline")
	}
	if _, err := newSessionUntil(&user, time.Now().Add(-time.Minute).Unix()); err == nil {
		t.Fatal("expired deadline accepted")
	}
	local, err := NewSession(&user)
	if err != nil { t.Fatal(err) }
	if err := sessionDB.QueryRow("SELECT refresh_until,federated_until FROM sessions WHERE access=?",sessionDigest(local.Access)).
		Scan(&refreshUntil,&federatedUntil); err != nil { t.Fatal(err) }
	if federatedUntil != 0 || refreshUntil < time.Now().Add(19*24*time.Hour).Unix() {
		t.Fatal("local session behavior changed")
	}
}
