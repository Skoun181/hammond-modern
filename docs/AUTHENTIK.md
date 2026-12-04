# Hammond Modern – authentik-SSO einrichten

Die Anmeldung über OpenID Connect (OIDC) ist optional. Der lokale Login bleibt verfügbar.
Hammond ordnet jedem zugelassenen authentik-Konto ein ausdrücklich ausgewähltes bestehendes
Hammond-Konto zu. Fahrzeugfreigaben und lokale Rollen bleiben erhalten. Es gibt keine
automatische Kontoerstellung oder Übernahme von Adminrechten.

Unter **Settings → SSO / authentik → ?** findest du die Anleitung auch direkt in Hammond.

## 1. HTTPS und DNS vorbereiten

- DNS-Namen für Hammond erstellen und HTTPS-Reverse-Proxy mit gültigem Zertifikat einrichten.
- Externen Host-Header erhalten und an den tatsächlich veröffentlichten Hammond-Port weiterleiten.
- Lokalen Login über HTTPS testen; der Container muss auch authentik per vertrauenswürdigem HTTPS erreichen.
- Bestehendes Datenvolume sichern.

## 2. Gruppe und Anwendung erstellen

In authentik unter Directory → Groups eine Gruppe erstellen, z. B. `hammond-users`.
Gewünschte Benutzer hinzufügen, keine Superuser-Rechte vergeben.

Unter Applications → Applications → Create with provider eine Anwendung und einen OAuth2/OpenID Provider erstellen:

| Einstellung | Wert (Beispiel) |
| --- | --- |
| Application Name | Hammond Modern |
| Slug | hammond-develop |
| Client Type | Confidential |
| Client ID | hammond-develop |
| Client Secret | Generierten Wert sicher aufbewahren |
| Authorization Flow | Implicit consent oder gewünschter Consent-Flow |
| Signing Key | RSA-Zertifikat (RS256) |
| Encryption Key | Leer |
| Redirect URI (Strict) | https://HAMMOND-DOMAIN/api/auth/oidc/callback |
| Scope Mappings | openid, profile |
| Include claims in ID token | Aktiviert |
| Issuer mode | Eigener Issuer pro Provider |
| Subject mode | Based on user UUID (empfohlen für neue Einrichtungen) |

Die Anwendung unter Policy / Group / User Bindings an dieselbe Gruppe binden.

## 3. Konten zuordnen

1. Lokal mit dem gewünschten Hammond-Konto anmelden. Der Loginname ist die E-Mail-Adresse, z. B. `admin@example.org`, nicht der Anzeigename.
2. Unter Settings → SSO werden die lokale Login-E-Mail und die tatsächliche Benutzer-ID angezeigt. Die ID ist kopierbar, aber nicht editierbar.
3. In authentik unter Directory → Users den richtigen Benutzer auswählen. Bei UUID Subject mode die Benutzer-UUID übernehmen (ggf. über die Admin-API `/api/v3/core/users/`, Feld `uuid`). Links muss der exakte OIDC-Claim `sub` stehen. Bei einer bestehenden Konfiguration mit **Based on the User's Email** ist links die authentik-E-Mail gemeint, nicht der Anzeigename. E-Mail-Subjects erfordern eindeutige, administrativ kontrollierte und nicht eigenmächtig änderbare Adressen. Für neue Einrichtungen UUID bevorzugen. Bei funktionierender Konfiguration Subject mode und Mapping nicht ändern.
4. Rechts im JSON-Mapping die tatsächliche Hammond-Benutzer-ID eintragen. Wenn sie der E-Mail-Adresse entspricht, ist diese E-Mail richtig. Beispiel:

```yaml
HAMMOND_OIDC_SUBJECT_MAP: '{"AUTHENTIK-USER-UUID":"admin@example.org"}'
```

Jede lokale ID darf nur einmal zugeordnet werden. Die integrierte Hilfe zeigt ein Beispiel mit der eigenen aktuellen ID.

## 4. Docker konfigurieren

Im bestehenden Service unter environment ergänzen (vorhandene Volumes und Ports beibehalten):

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

Issuer exakt aus dem Discovery-Dokument übernehmen. Den Secret in Stack-Variablen hinterlegen,
nicht committen. Stack neu deployen. Bei Secure Cookie muss auch der lokale Login über HTTPS erfolgen.

## 5. Testen

Im privaten Browserfenster lokal anmelden, abmelden und authentik testen. Dieselben Daten und Rechte
müssen sichtbar sein. Nicht zugeordnete oder deaktivierte Konten dürfen nicht zugreifen.

SSO-Sitzungen enden spätestens nach acht Stunden auch bei Refresh. Lokale Sitzungsdauer bleibt unverändert.
Gruppen und Zuordnungen werden beim neuen SSO-Login geprüft. Für sofortigen Entzug das lokale Konto
deaktivieren bzw. seine Sitzungen widerrufen. Der Logout beendet nur die Hammond-Sitzung.

## 6. Fehlerbehebung

| Meldung | Prüfen |
| --- | --- |
| SSO-Button fehlt | HTTPS, Secure Cookie, Client-Daten, JSON-Mapping |
| Token konnte nicht verifiziert werden | RSA Signing Key, kein Encryption Key, JWKS, Issuer, Client ID, Uhrzeit |
| Konto nicht freigegeben | Gruppe, profile-Mapping, Include claims in ID token, exaktes Subject und lokale ID |
| Token-Austausch fehlgeschlagen | Secret, Client ID, Redirect URI, DNS/TLS |
| authentik nicht erreichbar | Lokalen Login nutzen |

Keine TLS- oder Signaturprüfung abschalten. Logs ohne Tokens oder Zugangsdaten teilen.
Home Assistant bleibt separat per persönlichem read-only API-Schlüssel erreichbar.
Die SSO-Zuordnung liegt in der Container-Konfiguration, nicht im Backup.
Nach Restore oder Umzug lokale IDs und Zuordnungen überprüfen, bevor SSO wieder aktiviert wird.
