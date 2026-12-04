<script>
import axios from 'axios'

export default {
  data() { return { status: null, error: false } },
  async mounted() {
    try { this.status = (await axios.get('/api/integrations/oidc/settings')).data }
    catch (_) { this.error = true }
  },
}
</script>

<template>
  <section id="sso" class="box hm-settings-panel">
    <div class="hm-settings-heading"><h2 class="title is-5">SSO / authentik</h2><router-link class="hm-help-link" :to="{ name: 'help-sso' }" aria-label="Hilfe zur Einrichtung von SSO" title="authentik einrichten">?</router-link></div>
    <p>Optionale Anmeldung über OpenID Connect. Lokale Konten, Rollen und Fahrzeugfreigaben bleiben erhalten.</p>
    <p v-if="error" class="help is-danger">SSO-Status konnte nicht geladen werden.</p>
    <p v-else-if="!status">Konfiguration wird geladen …</p>
    <template v-else>
      <p><strong>Status:</strong> {{ status.enabled ? 'Aktiviert' : status.configured ? 'Konfiguration unvollständig oder ungültig' : 'Nicht eingerichtet' }}</p>
      <b-field label="Issuer"><input class="input" :value="status.issuer || 'Nicht gesetzt'" readonly /></b-field>
      <b-field label="Client ID"><input class="input" :value="status.clientId || 'Nicht gesetzt'" readonly /></b-field>
      <b-field label="Redirect URI"><input class="input" :value="status.redirectUri || 'Nicht gesetzt'" readonly /></b-field>
      <b-field label="Benötigte Gruppe"><input class="input" :value="status.group" readonly /></b-field>
      <b-field label="Deine lokale Anmelde-E-Mail"><input class="input" :value="status.localEmail || 'Nicht verfügbar'" readonly /></b-field>
      <b-field label="Deine lokale Benutzer-ID (für die SSO-Zuordnung)"><input id="settings-hammond-user-id" class="input" :value="status.localUserId || 'Nicht verfügbar'" readonly /></b-field>
      <p class="help">Die ID wird automatisch geladen. Verwende sie rechts im Subject-Mapping. Wenn ID und Login-E-Mail gleich sind, ist die E-Mail der richtige Wert; der Anzeigename ist es nicht.</p>
      <p><strong>Client Secret:</strong> {{ status.secretSet ? 'Hinterlegt (verborgen)' : 'Nicht hinterlegt' }}</p>
      <p><strong>Secure Cookie:</strong> {{ status.secureCookie ? 'Aktiviert' : 'Nicht aktiviert' }}</p>
      <p><strong>Kontozuordnung:</strong> {{ status.mapped ? 'Vorhanden' : 'Nicht aktiv' }}</p>
      <p><strong>Lokaler Login:</strong> Verfügbar</p>
      <p><strong>Maximale SSO-Sitzung:</strong> {{ status.ssoMaxMinutes }} Minuten</p>
      <p class="help">Werte stammen aus der Container-Konfiguration. Einrichtung im Docker-Stack; der Status ist kein Live-Verbindungstest. Der Secret und fremde Kontozuordnungen werden nie angezeigt.</p>
    </template>
  </section>
</template>
