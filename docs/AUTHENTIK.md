# Hammond Modern – optionales authentik-SSO (Develop)

Die lokale Anmeldung bleibt verfügbar. In Settings → SSO / authentik sind
Konfigurationsstatus, eigene lokale Benutzer-ID und eine integrierte Anleitung
über ? sichtbar. Keine Secrets werden angezeigt. Hammond hat eigene Benutzer
und Fahrzeugfreigaben: jedes OIDC-Subject wird explizit einem bereits vorhandenen
lokalen Konto zugeordnet, ohne JIT-Kontoerstellung, E-Mail-Matching oder
Rollenübernahme. Gruppenmitgliedschaft allein reicht nicht.

1. Vertrauenswürdige HTTPS-Adresse und Reverse Proxy (externen Host-Header erhalten) einrichten.
2. In authentik Gruppe (z. B. hammond-users) anlegen, Benutzer hinzufügen.
3. Application / OAuth2 Provider erstellen, confidential, Client-ID/Secret,
   RSA Signing Key (RS256), kein Encryption Key, eigener Issuer, Subject mode
   Based on user UUID. Scope Mappings openid und profile, Include claims in ID token.
4. Strict Redirect URI: https://HAMMOND-DOMAIN/api/auth/oidc/callback.
   Application an die Gruppe binden.
5. Lokal in Hammond anmelden, unter Settings → SSO die lokale User-ID kopieren.
   Aus authentik Directory → Users bzw. der administrativen core/users-API
   die jeweilige User-UUID übernehmen. Diese UUID ist bei dem gewählten Subject
   mode der sub. Das JSON-Objekt ordnet UUIDs den lokalen IDs zu (1:1).

```yaml
environment:
  SESSION_COOKIE_SECURE: "1"
  HAMMOND_OIDC_ISSUER: "https://AUTHENTIK-DOMAIN/application/o/hammond-develop/"
  HAMMOND_OIDC_CLIENT_ID: "hammond-develop"
  HAMMOND_OIDC_CLIENT_SECRET: "${HAMMOND_OIDC_CLIENT_SECRET}"
  HAMMOND_OIDC_REDIRECT_URI: "https://HAMMOND-DOMAIN/api/auth/oidc/callback"
  HAMMOND_OIDC_GROUP: "hammond-users"
  HAMMOND_OIDC_SUBJECT_MAP: '{"AUTHENTIK-USER-UUID":"HAMMOND-USER-ID"}'
```

Issuer exakt aus Discovery übernehmen. Secret in Stack-Variablen hinterlegen,
nicht committen. Bestehende Volumes beibehalten, vorher Backup. Nach Redeploy
lokale Anmeldung über HTTPS und SSO testen, nicht zugeordnete/deaktivierte Konten
müssen abgewiesen werden. SSO-Anmeldung endet spätestens nach acht Stunden
auch bei Refresh; bestehende lokale Session-Laufzeiten bleiben unverändert.
Gruppen und Zuordnungen werden beim neuen SSO-Login geprüft, nicht kontinuierlich.
Bei Entzug eines Zugangs das zugeordnete lokale Konto deaktivieren bzw. seine
Sitzungen widerrufen, wenn ein sofortiger Entzug nötig ist. Logout beendet nur
die Hammond-Sitzung. Bei einem Ausfall des IdP lokal anmelden; unvollständige
SSO-Konfiguration deaktiviert den SSO-Button. Container-Logs zeigen feste
Fehlerkategorien ohne Codes oder Secrets.

Home Assistant bleibt separat per persönlichem read-only API-Schlüssel erreichbar.
Die neue SSO-Zuordnung liegt in der Container-Konfiguration, nicht im Backup.
Nach einem Restore oder Umzug lokale Benutzer-IDs und Zuordnungen überprüfen,
bevor SSO wieder aktiviert wird.
