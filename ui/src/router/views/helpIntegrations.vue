<script>
import Layout from '@layouts/main.vue'
import axios from 'axios'

const packageYaml = "# Hammond Modern – Home Assistant REST package (Develop)\n# Einmalig in configuration.yaml aktivieren:\n# homeassistant:\n#   packages: !include_dir_named packages\n#\n# Diese Datei als /homeassistant/packages/hammond_modern.yaml ablegen.\n# In /homeassistant/secrets.yaml:\n# hammond_modern_authorization: \"Bearer hmha_DEIN_SCHLUESSEL\"\n#\n# Der Schlüssel wird in Hammond Modern unter Einstellungen → Home Assistant erstellt.\nrest:\n  - resource: \"https://HAMMOND-DOMAIN/api/integrations/homeassistant/maintenance\"\n    method: GET\n    scan_interval: 300\n    timeout: 20\n    headers:\n      Authorization: !secret hammond_modern_authorization\n      Accept: \"application/json\"\n    sensor:\n      - name: \"Hammond Modern Wartungen\"\n        unique_id: hammond_modern_maintenance_rest\n        icon: mdi:car-wrench\n        value_template: \"{{ value_json.summary.total | int(0) }}\"\n        unit_of_measurement: \"Wartungen\"\n        json_attributes:\n          - summary\n          - tasks\n\ntemplate:\n  - sensor:\n      - name: \"Hammond Modern Überfällig\"\n        unique_id: hammond_modern_maintenance_overdue\n        icon: mdi:alert-circle\n        unit_of_measurement: \"Wartungen\"\n        availability: \"{{ has_value('sensor.hammond_modern_wartungen') }}\"\n        state: \"{{ state_attr('sensor.hammond_modern_wartungen', 'summary').get('overdue', 0) | int(0) if state_attr('sensor.hammond_modern_wartungen', 'summary') is mapping else 0 }}\"\n      - name: \"Hammond Modern Heute fällig\"\n        unique_id: hammond_modern_maintenance_due\n        icon: mdi:calendar-alert\n        unit_of_measurement: \"Wartungen\"\n        availability: \"{{ has_value('sensor.hammond_modern_wartungen') }}\"\n        state: \"{{ state_attr('sensor.hammond_modern_wartungen', 'summary').get('due', 0) | int(0) if state_attr('sensor.hammond_modern_wartungen', 'summary') is mapping else 0 }}\"\n      - name: \"Hammond Modern Bald fällig\"\n        unique_id: hammond_modern_maintenance_soon\n        icon: mdi:calendar-clock\n        unit_of_measurement: \"Wartungen\"\n        availability: \"{{ has_value('sensor.hammond_modern_wartungen') }}\"\n        state: \"{{ state_attr('sensor.hammond_modern_wartungen', 'summary').get('soon', 0) | int(0) if state_attr('sensor.hammond_modern_wartungen', 'summary') is mapping else 0 }}\"\n      - name: \"Hammond Modern Geplant\"\n        unique_id: hammond_modern_maintenance_planned\n        icon: mdi:calendar-check\n        unit_of_measurement: \"Wartungen\"\n        availability: \"{{ has_value('sensor.hammond_modern_wartungen') }}\"\n        state: \"{{ state_attr('sensor.hammond_modern_wartungen', 'summary').get('planned', 0) | int(0) if state_attr('sensor.hammond_modern_wartungen', 'summary') is mapping else 0 }}\"\n      - name: \"Hammond Modern Nächste Wartung\"\n        unique_id: hammond_modern_next_maintenance\n        icon: mdi:wrench-clock\n        availability: \"{{ has_value('sensor.hammond_modern_wartungen') }}\"\n        state: >-\n          {% set tasks = state_attr('sensor.hammond_modern_wartungen', 'tasks') %}\n          {{ tasks[0].title if tasks is sequence and tasks is not string and tasks | length > 0 else 'Keine offene Wartung' }}\n        attributes:\n          fahrzeug: >-\n            {% set tasks = state_attr('sensor.hammond_modern_wartungen', 'tasks') %}\n            {{ tasks[0].vehicle_name if tasks is sequence and tasks is not string and tasks | length > 0 else none }}\n          faellig_am: >-\n            {% set tasks = state_attr('sensor.hammond_modern_wartungen', 'tasks') %}\n            {{ tasks[0].due_date if tasks is sequence and tasks is not string and tasks | length > 0 else none }}\n          status: >-\n            {% set tasks = state_attr('sensor.hammond_modern_wartungen', 'tasks') %}\n            {{ tasks[0].severity if tasks is sequence and tasks is not string and tasks | length > 0 else none }}\n"
const ssoYaml = "environment:\n  SESSION_COOKIE_SECURE: \"1\"\n  HAMMOND_OIDC_ISSUER: \"https://AUTHENTIK-DOMAIN/application/o/hammond-develop/\"\n  HAMMOND_OIDC_CLIENT_ID: \"hammond-develop\"\n  HAMMOND_OIDC_CLIENT_SECRET: \"${HAMMOND_OIDC_CLIENT_SECRET}\"\n  HAMMOND_OIDC_REDIRECT_URI: \"https://HAMMOND-DOMAIN/api/auth/oidc/callback\"\n  HAMMOND_OIDC_GROUP: \"hammond-users\"\n  HAMMOND_OIDC_SUBJECT_MAP: '{\"AUTHENTIK-USER-UUID\":\"HAMMOND-USER-ID\"}'"
export default {
  components: { Layout },
  props: { topic: { type: String, required: true } },
  data() { return { packageYaml, ssoYaml, status: null, statusError: false } },
  computed: {
    mappingExample() {
      const id = this.status?.localUserId
      return id ? "HAMMOND_OIDC_SUBJECT_MAP: '" + JSON.stringify({ 'AUTHENTIK-USER-UUID': id }).replaceAll("'", "''") + "'" : ''
    },
  },
  async mounted() {
    if (this.topic === 'sso') {
      try { this.status = (await axios.get('/api/integrations/oidc/settings')).data }
      catch (_) { this.statusError = true }
    }
  },
}
</script>

<template>
  <Layout>
    <router-link :to="{ name: 'settings', hash: topic === 'sso' ? '#sso' : '#home-assistant' }">← Zurück zu Settings</router-link>
    <div class="hm-page-heading">
      <div><p class="hm-eyebrow">INTEGRATION · HILFE</p><h1 class="title hm-page-title">{{ topic === 'sso' ? 'authentik (OIDC) einrichten' : 'Home Assistant einrichten' }}</h1></div>
    </div>
    <template v-if="topic === 'sso'">
      <section class="box hm-guide">
        <h2 class="title is-5">1. Voraussetzungen und HTTPS</h2>
        <p>Mit authentik kannst du dich zusätzlich zu deinem lokalen Hammond-Konto über OpenID Connect (OIDC) anmelden. Bestehende Konten, Rollen und Fahrzeugfreigaben bleiben erhalten.</p>
        <ol>
          <li>Lege einen DNS-Namen für Hammond an, zum Beispiel <code>hammond.example.org</code>.</li>
          <li>Richte einen HTTPS-Reverse-Proxy mit gültigem Zertifikat ein. Leite an den tatsächlich veröffentlichten Hammond-Port weiter und erhalte den externen Host-Header.</li>
          <li>Teste den lokalen Login über die HTTPS-Adresse. Setze <code>SESSION_COOKIE_SECURE: "1"</code> erst, wenn HTTPS funktioniert.</li>
          <li>Prüfe, dass der Hammond-Container auch authentik per DNS und vertrauenswürdigem HTTPS erreichen kann.</li>
        </ol>
        <p class="help">Behalte dein lokales Passwort als Notfallzugang. Vor Änderungen ein Backup erstellen.</p>
      </section>
      <section class="box hm-guide">
        <h2 class="title is-5">2. Gruppe in authentik anlegen</h2>
        <ol>
          <li>Öffne in der authentik-Adminoberfläche <strong>Directory → Groups → Create</strong>.</li>
          <li>Erstelle zum Beispiel die Gruppe <code>hammond-users</code>. Superuser-Rechte sind nicht erforderlich.</li>
          <li>Füge die Benutzer hinzu, die sich bei Hammond anmelden dürfen. Eine bereits vorhandene Gruppe ist ebenfalls möglich.</li>
        </ol>
        <p>Der Gruppenname muss exakt mit <code>HAMMOND_OIDC_GROUP</code> übereinstimmen, einschließlich Groß- und Kleinschreibung.</p>
      </section>
      <section class="box hm-guide">
        <h2 class="title is-5">3. Anwendung und OIDC-Provider erstellen</h2>
        <p>Öffne <strong>Applications → Applications → Create with provider</strong>. Lege die Anwendung an und wähle <strong>OAuth2/OpenID Provider</strong>.</p>
        <div class="table-container">
          <table class="table is-fullwidth is-hoverable hm-guide-table">
            <thead><tr><th>Einstellung</th><th>Beispiel / Sollwert</th></tr></thead>
            <tbody>
              <tr><td>Application Name</td><td>Hammond Modern</td></tr>
              <tr><td>Slug</td><td><code>hammond-develop</code></td></tr>
              <tr><td>Provider Name</td><td>Hammond-OIDC</td></tr>
              <tr><td>Client Type</td><td>Confidential</td></tr>
              <tr><td>Client ID</td><td><code>hammond-develop</code></td></tr>
              <tr><td>Client Secret</td><td>Generierten Wert sicher aufbewahren</td></tr>
              <tr><td>Authorization Flow</td><td>Implicit consent oder gewünschter Consent-Flow</td></tr>
              <tr><td>Signing Key</td><td>Gültiges RSA-Zertifikat (RS256), z. B. authentik Self-signed Certificate</td></tr>
              <tr><td>Encryption Key</td><td>Leer lassen</td></tr>
              <tr><td>Redirect URI</td><td>Strict, <code>https://HAMMOND-DOMAIN/api/auth/oidc/callback</code></td></tr>
            </tbody>
          </table>
        </div>
        <p class="help">HAMMOND-DOMAIN durch deine tatsächliche HTTPS-Adresse ersetzen. Keine Wildcards verwenden. Hammond akzeptiert ausschließlich RS256-signierte ID-Tokens; ohne RSA Signing Key kann die Anmeldung bei der Token-Prüfung scheitern.</p>
        <h3 class="title is-6">Advanced protocol settings</h3>
        <div class="table-container">
          <table class="table is-fullwidth is-hoverable hm-guide-table">
            <tbody>
              <tr><th>Scope mappings</th><td>openid und profile (Standard-Mappings)</td></tr>
              <tr><th>Include claims in ID token</th><td>Aktiviert – der groups-Claim muss im ID-Token stehen</td></tr>
              <tr><th>Issuer mode</th><td>Each provider has a different issuer</td></tr>
              <tr><th>Subject mode</th><td>Based on user UUID (für neue Einrichtungen empfohlen)</td></tr>
            </tbody>
          </table>
        </div>
        <p>Speichern. Unter <strong>Applications → Hammond Modern → Policy / Group / User Bindings</strong> die zuvor erstellte Gruppe aktiv binden (Enabled an, Negate aus).</p>
      </section>
      <section class="box hm-guide">
        <h2 class="title is-5">4. Bestehende Konten zuordnen</h2>
        <p>Hammond verwaltet mehrere getrennte Benutzerkonten. Jedes zugelassene authentik-Konto muss ausdrücklich einem bereits vorhandenen Hammond-Konto zugeordnet werden. Die lokale Rolle entscheidet über die Berechtigungen.</p>
        <h3 class="title is-6">4.1 Hammond-Konto ermitteln</h3>
        <p>Melde dich lokal mit dem gewünschten Konto an. Der Loginname in Hammond ist die E-Mail-Adresse, zum Beispiel <code>admin@example.org</code>, nicht der Anzeigename.</p>
        <div v-if="status" class="hm-account-details">
          <b-field label="Deine Hammond-Anmelde-E-Mail"><input class="input" :value="status.localEmail || 'Nicht verfügbar'" readonly /></b-field>
          <b-field label="Deine Hammond-Benutzer-ID (für die Zuordnung)"><input id="help-hammond-user-id" class="input" :value="status.localUserId || 'Nicht verfügbar'" readonly /></b-field>
          <p v-if="!status.localUserId" class="help is-danger">Die Benutzer-ID konnte nicht ermittelt werden. Bitte erneut anmelden und die Seite neu laden.</p>
        </div>
        <p v-else-if="statusError" class="help is-danger">Kontoinformationen konnten nicht geladen werden. Bitte erneut anmelden und die Seite neu laden.</p>
        <p v-else>Kontoinformationen werden geladen …</p>
        <p>Die Benutzer-ID wird automatisch aus deinem angemeldeten Konto geladen und ist nicht editierbar. Du kannst sie markieren und kopieren. Wenn sie mit deiner E-Mail-Adresse übereinstimmt, verwendest du genau diese E-Mail; andernfalls die angezeigte ID.</p>
        <h3 class="title is-6">4.2 authentik-Benutzer ermitteln</h3>
        <ol>
          <li>Öffne <strong>Directory → Users</strong> und wähle den Benutzer aus, der sich anmelden soll.</li>
          <li>Bei Subject mode <strong>Based on user UUID</strong> benötigst du dessen Benutzer-UUID, nicht den Namen, die E-Mail-Adresse oder die Gruppen-UUID. Die Benutzer-UUID findest du gegebenenfalls über die authentik-Admin-API <code>/api/v3/core/users/</code> im Feld <code>uuid</code>.</li>
          <li>Der linke Wert der Zuordnung muss exakt dem signierten OIDC-Claim <code>sub</code> entsprechen. Falls deine bestehende Einrichtung <strong>Based on the User's Email</strong> verwendet, ist links die authentik-E-Mail statt der UUID einzutragen – nicht der Anzeigename. Bei E-Mail-Subjects müssen E-Mail-Adressen eindeutig und vor eigenmächtiger Änderung geschützt sein; für neue Einrichtungen wird die stabile UUID empfohlen.</li>
          <li>Bei bereits funktionierendem SSO den Subject mode und die bisherige Zuordnung nicht ändern.</li>
        </ol>
        <h3 class="title is-6">4.3 Zuordnung in Docker hinterlegen</h3>
        <p>Links steht das authentik-Subject (bei UUID-Modus die Benutzer-UUID), rechts die lokale Hammond-Benutzer-ID. Bei einer Instanz, deren Benutzer-ID der Login-E-Mail entspricht, sieht das beispielsweise so aus:</p>
        <pre>HAMMOND_OIDC_SUBJECT_MAP: '{"AUTHENTIK-USER-UUID":"admin@example.org"}'</pre>
        <p>Bei einer bestehenden E-Mail-basierten Subject-Konfiguration kann die linke Seite z. B. <code>admin@example.org</code> sein. Rechts bleibt immer die tatsächliche lokale Hammond-ID.</p>
        <p v-if="mappingExample">Beispiel mit deiner aktuellen lokalen Benutzer-ID (links das tatsächliche authentik-Subject einsetzen):</p>
        <pre v-if="mappingExample">{{ mappingExample }}</pre>
        <p>Mehrere Benutzer werden als weitere Schlüssel-Wert-Paare im selben JSON-Objekt angegeben. Jede Hammond-ID darf nur einmal zugeordnet werden. Es werden keine Benutzer automatisch erstellt und keine Adminrechte aus authentik übernommen.</p>
      </section>
      <section class="box hm-guide">
        <h2 class="title is-5">5. Docker-Stack ergänzen</h2>
        <ol>
          <li>Sichere deine Daten und behalte die vorhandenen Volumes und Ports.</li>
          <li>Ergänze im bestehenden Service den <code>environment</code>-Abschnitt (nicht doppelt anlegen).</li>
          <li>Setze den tatsächlichen Issuer, Client ID, Redirect URI, Gruppe und die Zuordnung aus Schritt 4 ein.</li>
        </ol>
        <pre>{{ ssoYaml }}</pre>
        <p>Den echten Client Secret separat in den Stack-Variablen hinterlegen. Niemals Secrets in Git oder Screenshots veröffentlichen.</p>
        <p>Issuer exakt aus dem OpenID-Discovery-Dokument übernehmen: <code>https://AUTHENTIK-DOMAIN/application/o/hammond-develop/.well-known/openid-configuration</code>. Vergleiche den dort enthaltenen Wert <code>issuer</code> inklusive abschließendem Schrägstrich.</p>
        <p>Stack speichern und neu deployen. Bei unvollständiger Konfiguration bleibt der lokale Login verfügbar.</p>
      </section>
      <section class="box hm-guide">
        <h2 class="title is-5">6. Beide Anmeldemethoden testen</h2>
        <ol>
          <li>Bestehende Sitzung geöffnet lassen und ein privates Browserfenster öffnen.</li>
          <li>Mit lokaler E-Mail-Adresse und Passwort anmelden. Abmelden.</li>
          <li>Mit authentik anmelden und prüfen, ob dieselben Fahrzeuge und Rechte angezeigt werden.</li>
          <li>Ein nicht zugeordnetes oder deaktiviertes Konto muss abgewiesen werden.</li>
        </ol>
        <p>SSO-Sitzungen laufen spätestens nach 8 Stunden serverseitig ab. Gruppen und Zuordnungen werden beim neuen SSO-Login geprüft. Lokale Sitzungen behalten das bisherige Verhalten. Die zentrale authentik-Sitzung wird beim Hammond-Logout nicht beendet.</p>
      </section>
      <section class="box hm-guide">
        <h2 class="title is-5">7. Häufige Probleme und Lösungen</h2>
        <dl>
          <dt>SSO-Button fehlt</dt><dd>HTTPS, SESSION_COOKIE_SECURE, Client-Daten und gültiges JSON-Mapping prüfen. Stack neu deployen.</dd>
          <dt>OIDC-Token konnte nicht verifiziert werden</dt><dd>Im Provider einen gültigen RSA Signing Key auswählen, Encryption Key leer lassen. Den JWKS-Endpunkt aus der Discovery öffnen und prüfen, ob ein RSA-Schlüssel vorhanden ist. Issuer, Client ID und Systemzeit abgleichen. Keine Signatur- oder TLS-Prüfung deaktivieren.</dd>
          <dt>Konto nicht freigegeben</dt><dd>Gruppe und Gruppenmitgliedschaft, profile-Mapping, Include claims in ID token und Subject-Zuordnung prüfen. Rechts muss die lokale Hammond-ID aus Schritt 4 stehen, nicht der Anzeigename.</dd>
          <dt>Token-Austausch fehlgeschlagen</dt><dd>Client ID, Client Secret, exakte Redirect URI und DNS/TLS prüfen.</dd>
          <dt>SSO-Sitzung konnte nicht gestartet werden</dt><dd>Externen Proxy-Host, HTTPS-Cookies und Container-Logs prüfen. Erneut im privaten Browserfenster testen.</dd>
          <dt>authentik nicht erreichbar</dt><dd>Die lokale Anmeldung verwenden. Zum Abschalten von SSO die OIDC-Variablen entfernen und den Stack neu deployen.</dd>
        </dl>
        <p>Container-Logs verwenden feste Fehlerkategorien. Zugangsdaten, Tokens und Callback-URLs nicht veröffentlichen.</p>
        <p><a href="https://github.com/Skoun181/hammond-modern/blob/develop/hammond-modern-next/docs/AUTHENTIK.md" target="_blank" rel="noopener noreferrer">Ausführliche Projektdokumentation</a></p>
      </section>
    </template>
    <template v-else>
      <section class="box hm-guide">
        <h2 class="title is-5">1. Persönlichen API-Schlüssel erstellen</h2>
        <p>Settings → Home Assistant → Schlüssel erstellen. Einmalig angezeigten hmha_-Schlüssel sicher kopieren. Ein neuer Schlüssel widerruft den alten. Kein Home-Assistant-Zugriffstoken und kein JWT_SECRET verwenden. Die API ist lesend und auf die Wartungen des angemeldeten Benutzers begrenzt.</p>
        <h2 class="title is-5">2. Home Assistant vorbereiten</h2>
        <p>Hammond muss aus Home Assistant über DNS/Firewall erreichbar sein. HTTPS bevorzugen. In configuration.yaml im bestehenden homeassistant-Block ergänzen:</p>
        <pre>homeassistant:
  packages: !include_dir_named packages</pre>
        <p>In secrets.yaml eintragen (Beispielwert ersetzen, Bearer-Leerzeichen beibehalten):</p>
        <pre>hammond_modern_authorization: "Bearer hmha_DEIN_API_KEY"</pre>
        <h2 class="title is-5">3. REST-Paket anlegen</h2>
        <p>Im Home-Assistant-Konfigurationsverzeichnis unter packages/hammond_modern.yaml folgenden Inhalt speichern und die resource-URL durch die eigene erreichbare Hammond-Adresse ersetzen.</p>
        <pre>{{ packageYaml }}</pre>
      </section>
      <section class="box hm-guide">
        <h2 class="title is-5">4. Prüfen und Dashboard einrichten</h2>
        <p>Konfiguration unter Entwicklerwerkzeuge → YAML prüfen und Home Assistant neu starten. Unter Zustände nach sensor.hammond_modern_wartungen, sensor.hammond_modern_uberfallig, sensor.hammond_modern_heute_fallig, sensor.hammond_modern_bald_fallig, sensor.hammond_modern_geplant und sensor.hammond_modern_nachste_wartung suchen. Bei abweichenden Entity-IDs Template-Referenzen anpassen.</p>
        <p>Im Dashboard eine Entitäten-Karte mit den gewünschten Sensoren erstellen. Die Abfrage erfolgt alle fünf Minuten. Bei Wechsel von der optionalen Custom-Integration alte doppelte Sensoren entfernen; vorhandene funktionierende Installationen müssen nicht umgestellt werden.</p>
        <h2 class="title is-5">5. Fehlerbehebung</h2>
        <dl><dt>HTTP 401</dt><dd>Persönlichen API-Schlüssel, Bearer-Präfix und Widerruf prüfen.</dd><dt>Timeout / nicht verfügbar</dt><dd>HA-seitige DNS-Auflösung, Firewall, Port und Zertifikat prüfen.</dd><dt>0 Wartungen</dt><dd>Offene Wartungen und Fahrzeugfreigaben des Schlüsselinhabers prüfen.</dd><dt>Sensor doppelt / _2</dt><dd>Alte Entitäten entfernen oder Template-Entity-IDs anpassen.</dd></dl>
        <p>Die API bleibt lesend und unabhängig von Browser-SSO. Weitere Details: <a href="https://github.com/Skoun181/hammond-modern/blob/develop/hammond-modern-next/docs/HOME-ASSISTANT-REST.md" target="_blank" rel="noopener noreferrer">REST-Dokumentation</a> · <a href="https://github.com/Skoun181/hammond-modern/blob/develop/hammond-modern-next/docs/HOME-ASSISTANT.md" target="_blank" rel="noopener noreferrer">optionale Custom-Integration</a>.</p>
      </section>
    </template>
    <router-link class="button" :to="{ name: 'settings', hash: topic === 'sso' ? '#sso' : '#home-assistant' }">Zurück zu Settings</router-link>
  </Layout>
</template>
