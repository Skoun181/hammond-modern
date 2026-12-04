<script>
import Layout from '@layouts/main.vue'
import axios from 'axios'

const packageYaml = "# Hammond Modern – Home Assistant REST package (Develop)\n# Einmalig in configuration.yaml aktivieren:\n# homeassistant:\n#   packages: !include_dir_named packages\n#\n# Diese Datei als /homeassistant/packages/hammond_modern.yaml ablegen.\n# In /homeassistant/secrets.yaml:\n# hammond_modern_authorization: \"Bearer hmha_DEIN_SCHLUESSEL\"\n#\n# Der Schlüssel wird in Hammond Modern unter Einstellungen → Home Assistant erstellt.\nrest:\n  - resource: \"https://HAMMOND-DOMAIN/api/integrations/homeassistant/maintenance\"\n    method: GET\n    scan_interval: 300\n    timeout: 20\n    headers:\n      Authorization: !secret hammond_modern_authorization\n      Accept: \"application/json\"\n    sensor:\n      - name: \"Hammond Modern Wartungen\"\n        unique_id: hammond_modern_maintenance_rest\n        icon: mdi:car-wrench\n        value_template: \"{{ value_json.summary.total | int(0) }}\"\n        unit_of_measurement: \"Wartungen\"\n        json_attributes:\n          - summary\n          - tasks\n\ntemplate:\n  - sensor:\n      - name: \"Hammond Modern Überfällig\"\n        unique_id: hammond_modern_maintenance_overdue\n        icon: mdi:alert-circle\n        unit_of_measurement: \"Wartungen\"\n        availability: \"{{ has_value('sensor.hammond_modern_wartungen') }}\"\n        state: \"{{ state_attr('sensor.hammond_modern_wartungen', 'summary').get('overdue', 0) | int(0) if state_attr('sensor.hammond_modern_wartungen', 'summary') is mapping else 0 }}\"\n      - name: \"Hammond Modern Heute fällig\"\n        unique_id: hammond_modern_maintenance_due\n        icon: mdi:calendar-alert\n        unit_of_measurement: \"Wartungen\"\n        availability: \"{{ has_value('sensor.hammond_modern_wartungen') }}\"\n        state: \"{{ state_attr('sensor.hammond_modern_wartungen', 'summary').get('due', 0) | int(0) if state_attr('sensor.hammond_modern_wartungen', 'summary') is mapping else 0 }}\"\n      - name: \"Hammond Modern Bald fällig\"\n        unique_id: hammond_modern_maintenance_soon\n        icon: mdi:calendar-clock\n        unit_of_measurement: \"Wartungen\"\n        availability: \"{{ has_value('sensor.hammond_modern_wartungen') }}\"\n        state: \"{{ state_attr('sensor.hammond_modern_wartungen', 'summary').get('soon', 0) | int(0) if state_attr('sensor.hammond_modern_wartungen', 'summary') is mapping else 0 }}\"\n      - name: \"Hammond Modern Geplant\"\n        unique_id: hammond_modern_maintenance_planned\n        icon: mdi:calendar-check\n        unit_of_measurement: \"Wartungen\"\n        availability: \"{{ has_value('sensor.hammond_modern_wartungen') }}\"\n        state: \"{{ state_attr('sensor.hammond_modern_wartungen', 'summary').get('planned', 0) | int(0) if state_attr('sensor.hammond_modern_wartungen', 'summary') is mapping else 0 }}\"\n      - name: \"Hammond Modern Nächste Wartung\"\n        unique_id: hammond_modern_next_maintenance\n        icon: mdi:wrench-clock\n        availability: \"{{ has_value('sensor.hammond_modern_wartungen') }}\"\n        state: >-\n          {% set tasks = state_attr('sensor.hammond_modern_wartungen', 'tasks') %}\n          {{ tasks[0].title if tasks is sequence and tasks is not string and tasks | length > 0 else 'Keine offene Wartung' }}\n        attributes:\n          fahrzeug: >-\n            {% set tasks = state_attr('sensor.hammond_modern_wartungen', 'tasks') %}\n            {{ tasks[0].vehicle_name if tasks is sequence and tasks is not string and tasks | length > 0 else none }}\n          faellig_am: >-\n            {% set tasks = state_attr('sensor.hammond_modern_wartungen', 'tasks') %}\n            {{ tasks[0].due_date if tasks is sequence and tasks is not string and tasks | length > 0 else none }}\n          status: >-\n            {% set tasks = state_attr('sensor.hammond_modern_wartungen', 'tasks') %}\n            {{ tasks[0].severity if tasks is sequence and tasks is not string and tasks | length > 0 else none }}\n"
const ssoYaml = "environment:\n  SESSION_COOKIE_SECURE: \"1\"\n  HAMMOND_OIDC_ISSUER: \"https://AUTHENTIK-DOMAIN/application/o/hammond-develop/\"\n  HAMMOND_OIDC_CLIENT_ID: \"hammond-develop\"\n  HAMMOND_OIDC_CLIENT_SECRET: \"${HAMMOND_OIDC_CLIENT_SECRET}\"\n  HAMMOND_OIDC_REDIRECT_URI: \"https://HAMMOND-DOMAIN/api/auth/oidc/callback\"\n  HAMMOND_OIDC_GROUP: \"hammond-users\"\n  HAMMOND_OIDC_SUBJECT_MAP: '{\"AUTHENTIK-USER-UUID\":\"HAMMOND-USER-ID\"}'"
export default {
  components: { Layout },
  props: { topic: { type: String, required: true } },
  data() { return { packageYaml, ssoYaml, status: null } },
  async mounted() {
    if (this.topic === 'sso') {
      try { this.status = (await axios.get('/api/integrations/oidc/settings')).data }
      catch (_) { /* The guide remains available without the status. */ }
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
        <h2 class="title is-5">1. HTTPS und DNS vorbereiten</h2>
        <p>Hammond über einen vertrauenswürdigen HTTPS-Reverse-Proxy erreichbar machen. Der Proxy muss den externen Host-Header erhalten und an den tatsächlichen veröffentlichten Hammond-Port weiterleiten. Setze SESSION_COOKIE_SECURE=1 erst, wenn HTTPS funktioniert. Auch der Container benötigt DNS und vertrauenswürdiges TLS zu authentik.</p>
        <h2 class="title is-5">2. Gruppe und Anwendung erstellen</h2>
        <p>Directory → Groups: z. B. hammond-users erstellen und gewünschte Benutzer hinzufügen. Applications → Create with provider: Name Hammond Develop, Slug hammond-develop, OAuth2/OpenID Provider, Confidential, Authorization Flow (z. B. implicit consent). Client ID und Secret erzeugen.</p>
        <p>Signing Key: gültiger RSA-Schlüssel (RS256); Encryption Key leer. Redirect URI Strict: <code>https://HAMMOND-DOMAIN/api/auth/oidc/callback</code>. Issuer mode: eigener Issuer je Provider. Scope Mappings openid und profile, Include claims in ID token aktivieren. Subject mode: Based on user UUID. Keine Wildcards.</p>
        <p>Application → Policy / Group / User Bindings: dieselbe Gruppe aktiv binden. Gruppenname muss exakt zur Docker-Variable passen.</p>
      </section>
      <section class="box hm-guide">
        <h2 class="title is-5">3. Bestehende Konten zuordnen</h2>
        <p>Anders als PetDiary hat Hammond mehrere getrennte Benutzerkonten. Erst lokal anmelden. Die eigene unveränderliche Hammond-Benutzer-ID steht unter Settings → SSO.</p>
        <b-field v-if="status" label="Deine Hammond-Benutzer-ID"><b-input :value="status.localUserId" readonly /></b-field>
        <p>In authentik unter Directory → Users den richtigen Benutzer auswählen. Dessen user UUID (nicht Gruppen-UUID, Name, E-Mail, oder Hash) aus den Benutzerdetails bzw. der administrativen API <code>/api/v3/core/users/</code> (Feld uuid) übernehmen. Für jedes freigegebene Konto den signierten OIDC-sub (UUID) dem bestehenden Hammond-ID-Wert zuordnen. Eine Zuordnung darf nicht doppelt verwendet werden. Keine automatische Kontoerstellung oder Adminrechte aus Gruppennamen.</p>
        <h2 class="title is-5">4. Docker-Stack ergänzen</h2>
        <p>Vorher Backup erstellen, bestehenden Stack und Datenvolumes behalten. Werte ersetzen, Client Secret separat in Stack-Variablen hinterlegen, nie im Repository. Issuer exakt aus Discovery übernehmen. Für mehrere Konten weitere UUID:ID-Paare in das JSON-Objekt eintragen.</p>
        <pre>{{ ssoYaml }}</pre>
        <p>Stack neu deployen. Bei unvollständiger Konfiguration bleibt nur der lokale Login. Keine TLS-Prüfung abschalten.</p>
      </section>
      <section class="box hm-guide">
        <h2 class="title is-5">5. Testen und Probleme beheben</h2>
        <p>Lokalen Login über HTTPS im privaten Fenster testen; bestehende Sitzung geöffnet lassen. Abmelden und Mit authentik anmelden wählen. Prüfen, dass dieselben Fahrzeuge und Rechte wie beim zugeordneten lokalen Konto angezeigt werden. Nicht zugeordnete oder deaktivierte Benutzer müssen abgewiesen werden.</p>
        <p>SSO-Sitzungen laufen spätestens nach 8 Stunden serverseitig ab, auch wenn sie erneuert werden. Gruppen werden beim nächsten Login neu geprüft. Lokale Sitzungen behalten das bisherige Verhalten. Die authentik-SSO-Sitzung wird beim Hammond-Logout nicht beendet.</p>
        <dl><dt>SSO-Button fehlt</dt><dd>HTTPS, Secure Cookie, Client-Daten und gültiges JSON-Mapping prüfen.</dd><dt>Konto nicht freigegeben</dt><dd>Gruppe, ID-Token-Claims, Subject mode, UUID und Hammond-ID prüfen.</dd><dt>Token-Austausch oder Prüfung fehlgeschlagen</dt><dd>Issuer, Redirect URI, Client Secret, RSA Signing Key und erreichbare JWKS prüfen. Container-Logs zeigen feste Fehlerkategorien ohne Tokens.</dd><dt>SSO-Sitzung konnte nicht gestartet werden</dt><dd>Proxy-Host, HTTPS-Cookies, Browser und Container-Logs prüfen. Lokal anmelden bleibt möglich.</dd></dl>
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
