<script>
import axios from 'axios'

export default {
  data() {
    return {
      loading: true,
      busy: false,
      configured: false,
      createdAt: '',
      token: '',
      error: '',
      success: '',
      baseUrl: '',
    }
  },
  mounted() {
    this.baseUrl = window.location.origin
    this.load()
  },
  beforeUnmount() {
    this.token = ''
  },
  methods: {
    async load() {
      this.loading = true
      try {
        const response = await axios.get('/api/integrations/homeassistant/key')
        this.configured = !!response.data.configured
        this.createdAt = response.data.createdAt || ''
      } catch (e) {
        this.error = 'Der Home-Assistant-Zugang konnte nicht abgefragt werden.'
      } finally {
        this.loading = false
      }
    },
    async generate() {
      if (this.busy) return
      if (this.configured && !window.confirm('Der bisherige Home-Assistant-Schlüssel wird sofort ungültig. Wirklich einen neuen erstellen?')) return
      this.busy = true
      this.error = ''
      this.success = ''
      this.token = ''
      try {
        const response = await axios.post('/api/integrations/homeassistant/key')
        this.token = response.data.token
        this.configured = true
        this.createdAt = response.data.createdAt || ''
        this.success = 'Schlüssel erstellt. Bitte jetzt kopieren – er wird nur einmal angezeigt.'
      } catch (e) {
        this.error = 'Der Schlüssel konnte nicht erzeugt werden.'
      } finally {
        this.busy = false
      }
    },
    async revoke() {
      if (this.busy || !this.configured || !window.confirm('Home Assistant verliert sofort den Zugriff auf deine Wartungen. Schlüssel widerrufen?')) return
      this.busy = true
      this.error = ''
      this.success = ''
      try {
        await axios.delete('/api/integrations/homeassistant/key')
        this.configured = false
        this.createdAt = ''
        this.token = ''
        this.success = 'Home-Assistant-Schlüssel widerrufen.'
      } catch (e) {
        this.error = 'Der Schlüssel konnte nicht widerrufen werden.'
      } finally {
        this.busy = false
      }
    },
    async copyToken() {
      if (!this.token) return
      try {
        await navigator.clipboard.writeText(this.token)
        this.success = 'Schlüssel in die Zwischenablage kopiert.'
      } catch (e) {
        this.error = 'Automatisches Kopieren nicht möglich. Bitte den Schlüssel im Feld markieren und manuell kopieren.'
      }
    },
  },
}
</script>

<template>
  <section id="home-assistant" class="box hm-settings-panel">
    <div class="hm-settings-heading"><h2 class="title is-5">Home Assistant</h2><router-link class="hm-help-link" :to="{ name: 'help-home-assistant' }" aria-label="Hilfe zu Home Assistant" title="Home Assistant einrichten">?</router-link></div>
    <p class="hm-page-description">Offene Wartungen in Home Assistant als Sensoren anzeigen.</p>
    <b-notification v-if="error" type="is-danger" @close="error = ''">{{ error }}</b-notification>
    <b-notification v-if="success" type="is-success" @close="success = ''">{{ success }}</b-notification>
    <div class="ha-panel">
      <h3 class="title is-6">Persönlicher Lesezugriff</h3>
      <p>Die Integration darf nur deine offenen Wartungen und deren Fälligkeit lesen. Sie kann keine Wartungen abschließen oder Ausgaben, Tankdaten und Passwörter abrufen.</p>
      <p v-if="loading">Verbindung wird geprüft …</p>
      <p v-else><strong>Status:</strong> {{ configured ? 'Schlüssel aktiv' : 'Kein Schlüssel angelegt' }}<span v-if="createdAt"> · Erstellt am {{ new Date(createdAt).toLocaleDateString('de-DE') }}</span></p>
      <div class="buttons">
        <b-button type="is-primary" :disabled="busy || loading" :loading="busy" @click="generate">{{ configured ? 'Schlüssel erneuern' : 'Schlüssel erstellen' }}</b-button>
        <b-button v-if="configured" type="is-danger" outlined :disabled="busy" @click="revoke">Schlüssel widerrufen</b-button>
      </div>
      <div v-if="token" class="ha-secret">
        <b-field label="Neuer API-Schlüssel – wird nur jetzt angezeigt">
          <b-input :value="token" readonly expanded />
        </b-field>
        <b-button @click="copyToken">Schlüssel kopieren</b-button>
        <p class="help">Speichere den Schlüssel im Passwortmanager oder direkt in Home Assistant. Beim nächsten Öffnen kann Hammond ihn nicht erneut anzeigen.</p>
      </div>
    </div>
    <b-field label="API-Endpunkt"><b-input :value="baseUrl + '/api/integrations/homeassistant/maintenance'" readonly expanded /></b-field>
    <p class="help">Empfohlen: native REST-Sensoren. Einrichtung, YAML und Fehlerbehebung findest du über das Fragezeichen.</p>
  </section>
</template>

<style scoped>
.ha-panel { max-width: 900px; display: flex; flex-direction: column; gap: 12px; overflow-wrap: anywhere; }
.ha-panel strong { color: var(--hm-text); }
.ha-panel code { overflow-wrap: anywhere; }
.ha-secret { border: 1px solid var(--hm-border); background: var(--hm-input); border-radius: 10px; padding: 14px; }
.ha-secret .help { margin-top: 10px; }
</style>
