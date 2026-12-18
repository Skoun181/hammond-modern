# Hammond Modern 🚗

**Self-Hosted-Fahrzeugverwaltung mit modernisierter Oberfläche, Wartungsplanung und einfacher Datenübernahme aus dem ursprünglichen Hammond.**

Hammond Modern ist ein unabhängiger Community-Fork von [akhilrex/hammond](https://github.com/akhilrex/hammond). Das Projekt ist **nicht offiziell mit dem Originalautor verbunden**.

**Stable-Stand: v1.3.5** · Weiterentwicklung im Develop-Branch · [Releases](https://github.com/Skoun181/hammond-modern/releases) · [Änderungsverlauf](CHANGELOG-MODERN.md)

[Installation mit Docker](#installation) · [HTTPS](#https-und-reverse-proxy) · [authentik](#authentik) · [Passkeys](#passkeys) · [Updates](#updates) · [Fehlerdiagnose](#fehlerdiagnose) · [Funktionen](#was-kann-hammond-modern) · [Backup und Umzug](#backup-wiederherstellung-und-serverumzug)

**Neu in v1.3.5** sind die Projekt- und Feedbacklinks sowie das responsive Layout der Einstellungen. [Alle Release Notes](https://github.com/Skoun181/hammond-modern/releases)

## Installation

Diese Anleitung verwendet das fertige Stable-Image für **Linux auf AMD64/x86-64**. Du brauchst Docker mit dem Compose-Plugin, Bash, OpenSSL und einen freien Port. [Docker Engine installieren](https://docs.docker.com/engine/install/) · [Compose installieren](https://docs.docker.com/compose/install/linux/)

| Dein Ziel | Schritte |
| --- | --- |
| Hammond ausprobieren | Lokal starten und das erste Konto anlegen |
| Zugriff vom iPhone oder über eine Domain | Zusätzlich HTTPS einrichten |
| Anmeldung mit Face ID oder Sicherheitsschlüssel | HTTPS einrichten und einen Passkey registrieren |
| Anmeldung über authentik | HTTPS einrichten und das lokale Konto mit authentik verbinden |

Passkeys und authentik lassen sich unabhängig voneinander aktivieren. Wenn Hammond bereits läuft, behalte deine Ports, Datenpfade, deinen Compose-Projektnamen und das bestehende `JWT_SECRET`. Ergänze nur die benötigten Einstellungen. [Zum Update](#updates)

### 1. Verzeichnis und Schlüssel anlegen

Führe die Befehle auf dem Docker-Host aus. Verwende für die Neuinstallation ein **neues, leeres Verzeichnis**. Der Schlüssel muss mindestens 32 Zeichen haben. Der folgende Befehl erzeugt 64 zufällige Hex-Zeichen und schützt eine vorhandene `.env` vor dem Überschreiben.

```bash
docker compose version
mkdir hammond-modern && cd hammond-modern || exit 1
mkdir -p data/config data/assets
(umask 077; set -C; printf 'JWT_SECRET=%s\n' "$(openssl rand -hex 32)" > .env)
```

In `data/config` liegen die SQLite-Datenbanken, in `data/assets` die Anhänge und Rechnungen. Sichere beide Verzeichnisse und die `.env`. Halte die `.env` aus Git, Screenshots und Supportanfragen heraus.

### 2. Vollständige Compose-Datei

Speichere den folgenden Inhalt als `compose.yaml` neben der `.env`. Du kannst auch die [Compose-Vorlage](docs/installation/compose.yaml) herunterladen. Die [Vorlage für die Umgebungsvariablen](docs/installation/.env.example) zeigt alle Optionen. Übernimm daraus nur die benötigten Zeilen in deine bestehende `.env`.

```yaml
services:
  hammond-modern:
    image: skoun181/hammond-modern:1.3.5
    platform: linux/amd64
    restart: unless-stopped
    ports:
      - "${HAMMOND_BIND:-127.0.0.1}:${HAMMOND_PORT:-3006}:3000"
    environment:
      TZ: "${TZ:-Europe/Berlin}"
      JWT_SECRET: "${JWT_SECRET:?JWT_SECRET fehlt}"
      SESSION_COOKIE_SECURE: "${SESSION_COOKIE_SECURE:-0}"

      # Passkeys
      HAMMOND_PASSKEY_ORIGIN: "${HAMMOND_PASSKEY_ORIGIN:-}"

      # authentik / OpenID Connect
      HAMMOND_OIDC_ISSUER: "${HAMMOND_OIDC_ISSUER:-}"
      HAMMOND_OIDC_CLIENT_ID: "${HAMMOND_OIDC_CLIENT_ID:-}"
      HAMMOND_OIDC_CLIENT_SECRET: "${HAMMOND_OIDC_CLIENT_SECRET:-}"
      HAMMOND_OIDC_REDIRECT_URI: "${HAMMOND_OIDC_REDIRECT_URI:-}"
      HAMMOND_OIDC_GROUP: "${HAMMOND_OIDC_GROUP:-hammond-users}"
      HAMMOND_OIDC_SUBJECT_MAP: "${HAMMOND_OIDC_SUBJECT_MAP:-}"

      # Tankstellensuche und Wartungserinnerungen
      TANKERKOENIG_API_KEY: "${TANKERKOENIG_API_KEY:-}"
      HAMMOND_NTFY_URL: "${HAMMOND_NTFY_URL:-}"
      HAMMOND_NTFY_TOKEN: "${HAMMOND_NTFY_TOKEN:-}"
    volumes:
      - ./data/config:/config
      - ./data/assets:/assets
```

Die optionalen Werte bleiben beim ersten Start leer. Docker Compose liest die Variablen aus der [lokalen .env-Datei](https://docs.docker.com/compose/how-tos/environment-variables/variable-interpolation/). Ändere vorhandene Zeilen jeweils direkt, damit jede Variable nur einmal vorkommt.

### 3. Starten und erstes Konto anlegen

```bash
docker compose config --quiet
docker compose pull
docker compose up -d
docker compose ps
curl -fsS http://127.0.0.1:3006/api/system/status
```

Bei einer leeren Datenbank meldet Hammond `{"initialized":false}`. Öffne [Hammond lokal](http://127.0.0.1:3006), lege das erste Administratorkonto mit E-Mail-Adresse und Passwort an und melde dich erneut an. Danach muss der Status `{"initialized":true}` lauten.

**Bei einem entfernten Server** erreichst du die lokale Bindung über einen SSH-Tunnel. Starte ihn auf deinem PC und lasse das Terminal während der Einrichtung geöffnet.

```bash
ssh -N -L 3006:127.0.0.1:3006 benutzer@docker-host
```

Öffne anschließend auf dem PC dieselbe lokale Adresse. Schließe die Ersteinrichtung ab, bevor du Hammond für andere erreichbar machst.

<details>
<summary>Alternative für den lokalen Start mit docker run</summary>

Verwende das Verzeichnis und die frisch erzeugte Datei `.env` aus Schritt 1. Führe diesen Start anstelle von Compose aus. Für eine spätere Änderung der Variablen musst du den Container mit denselben Datenpfaden neu erstellen. Die folgenden Beispiele zur Variablenersetzung beziehen sich auf Compose. Bei `docker run --env-file` die äußeren einfachen Anführungszeichen um JSON und Secrets weglassen.

```bash
docker pull skoun181/hammond-modern:1.3.5
docker run -d \
  --name hammond-modern \
  --restart unless-stopped \
  --env-file .env \
  -p 127.0.0.1:3006:3000 \
  -v "$PWD/data/config:/config" \
  -v "$PWD/data/assets:/assets" \
  skoun181/hammond-modern:1.3.5
```

</details>

## HTTPS und Reverse Proxy

In den Beispielen heißt Hammond `hammond.example.org` und authentik `auth.example.org`. Ersetze beide Namen durch deine eigenen Domains.

1. Lege für Hammond einen DNS-Eintrag an, der auf den Reverse Proxy zeigt. Richte dort ein Zertifikat ein, dem alle verwendeten Geräte vertrauen.
2. Leite den gesamten Host einschließlich `/api/` an den HTTP-Port von Hammond weiter. Erhalte den ursprünglichen `Host` einschließlich eines eventuell abweichenden Ports. Verwende für die native OIDC-Anmeldung keinen zusätzlichen Anmeldezwang vor dem Callback.
3. Wähle das Ziel passend zum Standort des Proxys.

| Reverse Proxy | Ziel und erforderliche Einstellung |
| --- | --- |
| Direkt auf dem Docker-Host | `http://127.0.0.1:3006` mit der Standardbindung |
| Auf einem anderen Rechner | `HAMMOND_BIND` auf die LAN-IP des Docker-Hosts setzen, z. B. `192.0.2.10`. Ziel `http://192.0.2.10:3006`. Zugriff auf diesen Port auf den Proxy beschränken. |
| Im selben Docker-Netz | Beide Dienste mit demselben Netz verbinden. Ziel `http://hammond-modern:3000`. Die Portfreigabe kann nach der Einrichtung entfallen. |

Beispiel für Nginx innerhalb des HTTPS-Serverblocks eines direkt auf dem Host laufenden Proxys:

```nginx
location / {
    proxy_pass http://127.0.0.1:3006;
    proxy_set_header Host $http_host;
    proxy_set_header X-Forwarded-Proto $scheme;
    proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
}
```

Setze in der `.env` nun `SESSION_COOKIE_SECURE=1`. Übernimm **nach jeder Änderung** an `.env` oder `compose.yaml` die Konfiguration mit diesen Befehlen:

```bash
docker compose config --quiet
docker compose up -d
```

Melde dich anschließend über `https://hammond.example.org` mit dem lokalen Konto an. Bei aktivierten sicheren Cookies funktioniert die Anmeldung über den direkten HTTP-Port nicht mehr. Die Verbindung vom Proxy zum Hammond-Container bleibt in diesem Beispiel HTTP.

## authentik

### 1. authentik bereitstellen

Falls authentik bereits läuft, gehe direkt zur Anwendung. Für eine Neuinstallation verwende einen **separaten Stack** mit eigener `.env`. Die [offizielle Compose-Anleitung von authentik](https://docs.goauthentik.io/install-config/install/docker-compose/) beschreibt die Voraussetzungen und die aktuelle Compose-Datei. Führe diese Befehle in einem neuen Verzeichnis außerhalb des Hammond-Projekts aus.

```bash
(
set -eC
umask 077
curl -fsSLo compose.yml https://docs.goauthentik.io/compose.yml
printf 'PG_PASS=%s\n' "$(openssl rand -hex 36)" > .env
printf 'AUTHENTIK_SECRET_KEY=%s\n' "$(openssl rand -hex 60)" >> .env
docker compose pull
docker compose up -d
)
```

Beschränke den Zugriff während der Ersteinrichtung auf dein vertrauenswürdiges Netz. Öffne `http://SERVER-IP:9000` und richte das Konto `akadmin` ein. Stelle authentik danach unter `https://auth.example.org` bereit. Der Browser und der Hammond-Container müssen diesen Namen auflösen und dem Zertifikat vertrauen.

### 2. Gruppe und Anwendung erstellen

1. Lege in authentik unter **Directory → Groups** die Gruppe `hammond-users` an und füge die gewünschten Benutzer hinzu.
2. Öffne **Applications → Applications → Create with provider**. Wähle den [OAuth2/OpenID-Provider](https://docs.goauthentik.io/add-secure-apps/providers/oauth2/) und übernimm die folgenden Werte.
3. Binde die Anwendung unter **Policy / Group / User Bindings** an `hammond-users`. Prüfe, dass der Gruppenname im ID-Token unter `groups` enthalten ist.

| Feld | Beispiel oder Auswahl |
| --- | --- |
| Anwendung / Slug | Hammond Modern / `hammond` |
| Client Type / Client ID | Confidential / `hammond` |
| Client Secret | Generierten Wert für die Hammond-Konfiguration aufbewahren |
| Authorization Flow | Gewünschter Zustimmungsablauf, z. B. Explicit Consent |
| Redirect URI (Strict) | `https://hammond.example.org/api/auth/oidc/callback` |
| Signing Key / Encryption Key | RSA-Signaturschlüssel für RS256 / Verschlüsselungsschlüssel leer lassen |
| Scope Mappings | `openid` und `profile` mit Gruppen |
| Include claims in ID token | Aktiviert |
| Issuer mode | Eigener Issuer pro Provider |
| Subject mode | Für neue Anwendungen die Benutzer-UUID verwenden |

Rufe `https://auth.example.org/application/o/hammond/.well-known/openid-configuration` auf. Kopiere den Wert von `issuer` exakt, einschließlich des abschließenden Schrägstrichs, falls vorhanden.

### 3. Konten zuordnen und SSO aktivieren

Hammond legt beim SSO-Login keine Konten an. Lege jedes Zielkonto zuerst in Hammond an. Die lokalen Rollen und Fahrzeugfreigaben bleiben maßgeblich.

| Position in `HAMMOND_OIDC_SUBJECT_MAP` | Wert |
| --- | --- |
| Links | Exakter authentik-Claim `sub`. Bei UUID-Modus die Benutzer-UUID aus authentik verwenden. |
| Rechts | Lokale Benutzer-ID aus **Einstellungen → SSO / authentik** des jeweiligen Hammond-Kontos |

Wechsle zurück ins **Hammond-Verzeichnis**. Ergänze die folgenden Zeilen in dessen `.env`. Ersetze beide IDs, das Secret und die Domains. `SESSION_COOKIE_SECURE=1` muss bereits gesetzt sein.

```dotenv
HAMMOND_OIDC_ISSUER=https://auth.example.org/application/o/hammond/
HAMMOND_OIDC_CLIENT_ID=hammond
HAMMOND_OIDC_CLIENT_SECRET='CLIENT_SECRET_AUS_AUTHENTIK'
HAMMOND_OIDC_REDIRECT_URI=https://hammond.example.org/api/auth/oidc/callback
HAMMOND_OIDC_GROUP=hammond-users
HAMMOND_OIDC_SUBJECT_MAP='{"AUTHENTIK_SUB":"HAMMOND_BENUTZER_ID"}'
```

Mehrere Konten stehen in **einem** JSON-Objekt, z. B. `'{"SUB_A":"ID_A","SUB_B":"ID_B"}'`. Jede Ziel-ID darf nur einmal vorkommen. Für Dockhand-Variablen das JSON direkt als Wert eintragen, ohne die äußeren einfachen Anführungszeichen der `.env`.

Führe `docker compose config --quiet && docker compose up -d` aus. Öffne ein privates Browserfenster und wähle **Mit authentik anmelden**. Prüfe Fahrzeuge und Zugriffsrechte. Teste den lokalen Zugang als Rückfallmöglichkeit. [Details zu Kontozuordnung, Sitzungen und Fehlern](docs/AUTHENTIK.md)

## Passkeys

1. Prüfe, dass Hammond über HTTPS ohne Zertifikatswarnung erreichbar ist. Bei einer privaten Zertifizierungsstelle muss das Gerät deren Stammzertifikat akzeptieren.
2. Trage in der Hammond-`.env` die Adresse aus dem Browser ein. Nutze einen DNS-Namen ohne Pfad oder abschließenden Schrägstrich. Ein abweichender HTTPS-Port gehört zur Adresse.

```dotenv
SESSION_COOKIE_SECURE=1
HAMMOND_PASSKEY_ORIGIN=https://hammond.example.org
```

Übernimm die Änderung mit `docker compose up -d` und melde dich einmal lokal oder per SSO an. Öffne **Einstellungen → Passkeys → Passkey hinzufügen** und bestätige die Geräteabfrage, etwa mit Face ID auf dem iPhone. Melde dich ab und teste **Mit Passkey anmelden** unter derselben Adresse.

Passkeys sind an den Hostnamen gebunden. Nach einem Domainwechsel oder einer portablen Wiederherstellung musst du sie neu registrieren. Behalte einen zweiten Anmeldeweg. [Passkeys verwalten](docs/PASSKEYS.md)

## Weitere Integrationen

| Dienst | Einrichtung und Test |
| --- | --- |
| Tankerkönig | Eigenen Schlüssel in `TANKERKOENIG_API_KEY` eintragen, Container aktualisieren und die Tankstellensuche mit einer deutschen PLZ testen. |
| ntfy | `HAMMOND_NTFY_URL` auf den vollständigen privaten Endpunkt einschließlich Topic setzen, z. B. `https://ntfy.example.org/meine-wartung`. Bei Bedarf `HAMMOND_NTFY_TOKEN` setzen. Nach dem Update die Erinnerung an der jeweiligen Wartung aktivieren. |
| Home Assistant | Unter **Einstellungen → Home Assistant** einen persönlichen Leseschlüssel erstellen und sofort kopieren. In Home Assistant als `Bearer hmha_…` in `secrets.yaml` speichern. Im [Paket](homeassistant/hammond_modern.yaml) die Ressource auf `https://hammond.example.org/api/integrations/homeassistant/maintenance` ändern. [Paket einrichten und Sensoren prüfen](docs/HOME-ASSISTANT-REST.md) |

## Synology und Dockhand

Lege einen Compose-Stack mit der vollständigen YAML oben an. Hinterlege die Variablen in den Stack-Einstellungen. Verwende die bisherigen absoluten Pfade auf dem NAS. Beispiel für die beiden Einträge unter `volumes`:

```yaml
    volumes:
      - /volume1/docker/hammond/config:/config
      - /volume1/docker/hammond/assets:/assets
```

Wenn du stattdessen eine **eigene Container-IP per macvlan** verwendest, entferne den Abschnitt `ports`. Ergänze am Ende des Dienstes die Netzzuordnung und auf oberster Ebene die Netzwerkdefinition. Ersetze den Beispielnamen und die Beispiel-IP durch das vorhandene Netzwerk und eine freie Adresse aus dessen Subnetz.

```yaml
    networks:
      macvlan:
        ipv4_address: 192.0.2.36

networks:
  macvlan:
    external: true
    name: macvlan
```

Der Reverse Proxy verwendet dann `http://192.0.2.36:3000` als Ziel. Prüfe die Erreichbarkeit vom Proxy aus. Die externe HTTPS-Adresse, der Passkey-Origin und die Callback-URL bleiben unverändert. [Synology-Anleitung](docs/SYNOLOGY.md)

## Updates

1. Sichere `compose.yaml`, `.env` und beide Datenverzeichnisse extern. Halte den Container für eine Dateikopie der SQLite-Datenbanken an oder verwende eine konsistente Online-Sicherung.
2. Lies die [Release-Hinweise](https://github.com/Skoun181/hammond-modern/releases) und ändere in deiner bestehenden YAML nur den gewünschten Image-Tag. Für diese Version lautet er `skoun181/hammond-modern:1.3.5`.
3. Führe im Stack-Verzeichnis die folgenden Befehle aus oder wähle in Dockhand **Pull & Redeploy**.

```bash
docker compose config --quiet
docker compose pull
docker compose up -d
docker compose ps
```

Prüfe anschließend die Versionsnummer unten links, deine Fahrzeuge und die eingerichteten Anmeldewege. Bei einem unveränderten festen Tag führt `pull` keinen Versionssprung durch. Behalte `JWT_SECRET`, Datenpfade und Projektnamen bei.

### Develop separat testen

Benutze ein eigenes Verzeichnis mit eigener `.env`, eigenem `JWT_SECRET` und separaten Daten. Kopiere die vollständige Compose-Datei und ändere das Image auf `ghcr.io/skoun181/hammond-modern:develop`. Setze `HAMMOND_PORT=3007` und starte den Stack mit `docker compose -p hammond-develop up -d --pull always`. Nutze auch bei späteren Befehlen denselben Projektnamen.

Verwende für HTTPS einen eigenen Hostnamen, für SSO eine eigene authentik-Anwendung und für Passkeys den Origin der Testinstanz. Binde niemals die produktiven Datenverzeichnisse gleichzeitig in Develop ein. [Develop-Builds](https://github.com/Skoun181/hammond-modern/actions/workflows/develop-publish.yml)

## Was kann Hammond Modern?

| Bereich | Funktionen |
| --- | --- |
| **Fahrzeuge** | Mehrere Fahrzeuge, Hersteller- und Modellsuche, Kennzeichen, Fahrzeugfreigaben |
| **Reifen** | Reifeninventar, Mehrfachanlage (1–4), DOT, Profil, Druck, Radposition, Kauf und Lagerort |
| **Tankungen** | Menge, Kraftstoff, Kilometerstand, Preis, Gesamtbetrag, Tankstelle und Fahrer |
| **Tankstellensuche** | Suche per deutscher PLZ mit eigenem Tankerkönig-API-Key |
| **Kosten** | Tankungen, Fixkosten, Werkstatt und sonstige Ausgaben mit Rechnungen und Monatsvergleich |
| **Kostenpläne** | Versicherungen, Abos, Leasing und Finanzierung mit Ratenverlauf und Löschvorschau |
| **Wartung** | TÜV/HU, Inspektion und Service nach Datum und/oder Kilometerstand planen |
| **Dashboard** | Fahrzeugübersicht, anstehende Wartungen, Kostenübersicht und Verbrauch |
| **Backup & Umzug** | Portable ZIP-Sicherung mit Datenbank, Rechnungen, Uploads und geführter Wiederherstellung |
| **Datenmigration** | Original-Hammond-SQLite-Datei prüfen; Fahrzeuge gezielt auswählen und importieren |
| **Oberfläche** | Responsives Layout für PC und Smartphone, Dark-/Light-Mode, deutsche Beschriftungen |

Die Verbrauchsberechnung benötigt mindestens zwei geeignete Volltankungen mit aufsteigenden Kilometerständen. NHTSA-Modellvorschläge decken nicht alle europäischen Fahrzeuge ab; Modelle lassen sich manuell eingeben.

## Backup, Wiederherstellung und Serverumzug

> **Ab Stable v1.1.6 verfügbar.** Export und ZIP-Import wurden praktisch getestet. Vor einem produktiven Umzug immer extern sichern.

Unter **Einstellungen → Backup & Umzug** können Administratoren jetzt eine **portable ZIP-Sicherung**
erstellen, das ZIP auf einer frischen Installation prüfen und alle bisherigen
Anwendungsdaten wiederherstellen.

- **Im ZIP:** Fahrzeuge, Tankungen, Ausgaben, Wartungen, Fahrer, Zuordnungen,
  Reifen, Einstellungen und Uploads/Rechnungen aus `/assets`, dazu ein Manifest mit
  Exportzeit, App-/Schema-Version, Anzahl der Datensätze und SHA-256-Prüfsummen.
- **Nicht im ZIP:** Passwörter und Passwort-Hashes, Passkeys, JWT-Secret, API-Keys, Tokens,
  `.env`, Docker-Compose- oder Netzwerkkonfiguration.
- **Sicherheit:** Admin-only, Größenlimits, Integritäts- und Schema-Prüfung,
  sichere ZIP-Pfade, Vorab-Sicherheitsbackup und SQLite-Transaktion.
- **Wichtig:** Der Import **ersetzt** vorhandene Daten. Für den neuen Server
  muss ein Admin mit **gleicher E-Mail-Adresse** wie im Backup angelegt werden;
  dessen Passwort auf dem Zielserver bleibt erhalten. Weitere Konten benötigen
  neu vergebene Passwörter (Admin-Benutzerverwaltung).
- **Recovery:** Ein dauerhaftes Journal ermöglicht beim Neustart die automatische
  Wiederherstellung der ursprünglichen Daten bei einem unterbrochenen Import.
  Schäden an Datenträgern erfordern dennoch ein externes Offline-Backup.
  Jeden Restore zuerst in einer Testinstanz üben.

### Alternative für den lokalen Build mit benannten Volumes

```bash
git clone --branch v1.3.5 https://github.com/Skoun181/hammond-modern.git
cd hammond-modern
(umask 077; printf 'JWT_SECRET=%s\n' "$(openssl rand -hex 32)" > .env)
docker compose up -d --build
```

Die `docker-compose.yml` im Repository verwendet benannte Volumes
`hammond_config` und `hammond_assets`. Der öffentliche Port ist über
`HAMMOND_PORT` in der `.env` einstellbar (Standard `3006`, Containerport `3000`).

**Bestehende Installationen:** Bisherige Compose-Datei, Projektnamen, Mounts und JWT_SECRET beim Update beibehalten. Nicht einfach auf neue leere Volumes wechseln. Alte v1.1.5-Instanz zuerst auf v1.1.11 aktualisieren und dann exportieren.

### Umzug in fünf Schritten

1. Als Admin auf dem alten Server **Einstellungen → Backup & Umzug → Backup herunterladen (.zip)** wählen und extern sichern.
2. Auf dem neuen Server v1.3.5 installieren und einen Admin mit derselben E-Mail-Adresse wie im Backup anlegen. Neues Passwort und JWT_SECRET sind möglich.
3. ZIP auswählen und **Backup prüfen**. Maximal 512 MiB ZIP und 1 GiB entpackte Daten.
4. Warnung bestätigen, Checkbox setzen und `ERSETZEN` eingeben. **Daten endgültig wiederherstellen** startet den Import mit Sicherheitsbackup.
5. Mit dem Ziel-Admin-Passwort anmelden, weitere Benutzerpasswörter setzen und die SSO-Zuordnung prüfen. Passkeys neu registrieren und Fahrzeuge, Tankungen, Wartungen und Rechnungen prüfen. Alten Server erst danach abschalten.

**[Vollständige Schritt-für-Schritt-Anleitung für Anfänger: Export, Import,
Serverumzug, Datensicherheit und Offline-Volume-Backups](docs/BACKUP-RESTORE-SERVERUMZUG.md)**

## Original-Hammond zu Hammond Modern migrieren

> **Bitte vor der Migration zwei unabhängige Sicherungen anlegen:** eine vom ursprünglichen Hammond und eine vom bestehenden Hammond Modern. Niemals die alte `hammond.db` direkt in das neue Konfigurationsverzeichnis kopieren.

1. **Original-Hammond stoppen** oder eine konsistente SQLite-Online-Sicherung anlegen. Bei laufendem Betrieb können ungeschriebene Daten in `hammond.db-wal` liegen.
2. Die ursprüngliche `hammond.db` auf deinen Computer kopieren.
3. In Hammond Modern **Einstellungen → Backup & Umzug → Hammond-Migration starten** öffnen.
4. Die Datenbank über **„Datenbank auswählen“** hochladen und **„Sicherung prüfen“** klicken.
5. Die **Vorschau** prüfen. Identische Quellfahrzeuge werden zusammengefasst; die angezeigten Tankungen und Ausgaben prüfen.
6. Nur die gewünschten Fahrzeuge **per Checkbox** auswählen.
7. Erst nach eigener Kontrolle den Import bestätigen. Anschließend Fahrzeugdaten und Summen stichprobenartig überprüfen.

Doppelte Fahrzeuge werden nur bei passender Identität gruppiert; unterschiedliche Angaben können zu getrennten Fahrzeugen führen. Beim Import werden keine Währungen oder Kilometer/Meilen umgerechnet. Anhänge müssen vorerst separat behandelt werden.

[Mehr zur Migration, Grenzen und Fehlerbehebung](docs/MIGRATION-ORIGINAL-HAMMOND.md)

## Bedienung im Alltag

- **Reifen:** Fahrzeug zuordnen, Reifenart und Status wählen; bis zu vier Reifen gemeinsam anlegen und danach einzeln bearbeiten.
- **Fahrzeug hinzufügen:** Fahrzeug mit Name, Kennzeichen, Kraftstoffart und weiteren Angaben anlegen.
- **Tankung hinzufügen:** Fahrzeug auswählen; Datum, Kilometerstand, Liter, Preis und Tankstelle eingeben; speichern. Die Fotoerkennung ist optional und experimentell.
- **Ausgabe hinzufügen:** Werkstatt- oder sonstige Kosten samt optionaler Rechnung erfassen.
- **Wartungscenter:** z. B. „TÜV“ oder „Ölwechsel“ mit Datum bzw. Kilometerstand anlegen und später erledigt markieren.
- **Dashboard:** Kostenzeitraum auswählen und Ausgaben sowie anstehende Wartungen ansehen.
- **Design wechseln:** Dark-/Light-Mode über die Navigation umschalten.

## Fehlerdiagnose

Prüfe zuerst den Containerstatus und die letzten Meldungen im Verzeichnis deiner Compose-Datei.

```bash
docker compose config --quiet
docker compose ps
docker compose logs --tail=100 hammond-modern
```

| Problem | Nächster Prüfschritt |
| --- | --- |
| Container startet nicht | Prüfe die Länge von JWT_SECRET, die Schreibrechte für beide Datenpfade und die Verfügbarkeit des Host-Ports. |
| Leere Installation nach dem Update | Prüfe Projektnamen und Mounts, bevor du ein neues Konto anlegst. |
| Proxy meldet 502 | Prüfe das HTTP-Ziel vom Proxy aus. Die Loopback-Adresse zeigt immer auf die eigene Umgebung. |
| Anmeldung endet mit 403 | Vergleiche Browseradresse, Host-Header und SESSION_COOKIE_SECURE. |
| Passkeys fehlen | Prüfe die HTTPS-Adresse ohne abschließenden Schrägstrich, das Zertifikat und die WebAuthn-Unterstützung des Browsers. |
| SSO fehlt oder wird abgelehnt | Prüfe die sechs OIDC-Werte, die exakte Callback-URL, Gruppen im ID-Token und die Zuordnung von sub zur lokalen ID. |
| Neue Einstellung fehlt | Erstelle den Container mit der aktualisierten Konfiguration neu und prüfe die Versionsnummer in der Seitenleiste. |

Beim **Original-Hammond-Import** nur eine echte SQLite-`hammond.db`-Datei verwenden (max. 50 MB). Für **Backup & Umzug** dagegen ausschließlich eine portable ZIP-Sicherung (max. 512 MiB). Falls die Prüfung scheitert, zuerst prüfen, ob die Originaldatenbank konsistent gesichert wurde.

Für den Fernzugriff **HTTPS über Reverse Proxy oder VPN** verwenden und den HTTP-Port nicht ungeschützt im Internet veröffentlichen.

## Sicherheit und Einschränkungen

- Hammond Modern enthält ältere Abhängigkeiten aus dem Originalprojekt; ein vollständiges Sicherheits-Audit fehlt.
- Keine garantierte Kompatibilität mit allen sehr alten oder individuell veränderten Hammond-Datenbanken.
- Die Migrations-*Vorschau* einschließlich Duplikatgruppierung wurde praktisch bestätigt. Der portable ZIP-Restore wurde praktisch getestet; die vollständige Original-Hammond-Migration und alle Mehrnutzer-/Anhänge-Sonderfälle sind weiterhin nicht umfassend validiert.
- Erkannte Werte aus Foto oder PDF vor dem Speichern mit dem Tankbeleg abgleichen.
- Oberfläche und Dokumentation sind teilweise noch nicht vollständig übersetzt.
- Der Synology-/Dockhand-Start des Docker-Hub-Images wurde bestätigt; das ersetzt keinen vollständigen Funktions- oder Sicherheitstest auf DSM.

## Screenshots

### Dashboard
![Hammond Modern – Dashboard](docs/screenshots/dashboard.png)

### Tankung erfassen
![Hammond Modern – Tankung erfassen](docs/screenshots/tankung.png)

### Tankstellensuche
![Hammond Modern – Tankstellensuche](docs/screenshots/tankstellensuche.png)

## Weitere Dokumentation

- [authentik und Kontozuordnung](docs/AUTHENTIK.md)
- [Passkeys](docs/PASSKEYS.md)
- [Home Assistant](docs/HOME-ASSISTANT-REST.md)

- [Migration vom Original-Hammond](docs/MIGRATION-ORIGINAL-HAMMOND.md)
- [Versionshistorie](CHANGELOG-MODERN.md)
- [Testnotizen: Fahrzeug- und Tankstellensuche](docs/FAHRZEUG-TANKSTELLEN-TEST.md)
- [Weitere Funktionen](docs/HAMMOND-MODERN-NEUE-FUNKTIONEN.md)
- [Synology-Installation](docs/SYNOLOGY.md)
- [Backup, Wiederherstellung und Serverumzug](docs/BACKUP-RESTORE-SERVERUMZUG.md)

## Herkunft und Lizenz

Hammond Modern basiert auf [akhilrex/hammond](https://github.com/akhilrex/hammond) von Akhil Gupta. Vielen Dank an den ursprünglichen Autor und die bisherigen Mitwirkenden. Das Repository steht unter **[AGPL-3.0](LICENSE)**; ursprüngliche Lizenz- und Copyright-Hinweise bleiben erhalten.

[Repository](https://github.com/Skoun181/hammond-modern) · [Issues](https://github.com/Skoun181/hammond-modern/issues) · [Releases](https://github.com/Skoun181/hammond-modern/releases)
