<script>
import axios from 'axios'
import { usePasskey } from '@src/passkeys'

export default {
  data() { return { enabled: false, keys: [], busy: false, message: '' } },
  async mounted() {
    try {
      const { data } = await axios.get('/api/auth/passkey/status')
      this.enabled = !!data.enabled
      if (this.enabled) await this.load()
    } catch (error) { this.message = error.message }
  },
  methods: {
    async load() { this.keys = (await axios.get('/api/passkeys')).data },
    async add() {
      this.busy = true
      this.message = ''
      try { await usePasskey(true); await this.load(); this.message = 'Passkey hinzugefügt.' }
      catch (error) { this.message = error.message || 'Passkey konnte nicht hinzugefügt werden.' }
      finally { this.busy = false }
    },
    async remove(key) {
      if (!window.confirm('Diesen Passkey entfernen? Stelle sicher, dass du noch einen anderen Anmeldeweg hast.')) return
      this.busy = true
      this.message = ''
      try { await axios.delete('/api/passkeys/' + key.id); await this.load() }
      catch (error) { this.message = error.message }
      finally { this.busy = false }
    },
  },
}
</script>
<template>
  <section v-if="enabled" class="box hm-settings-panel">
    <h2 class="title is-5">Passkeys</h2>
    <p>Mit Face ID, Touch ID oder einem Sicherheitsschlüssel anmelden.</p>
    <div v-for="key in keys" :key="key.id" class="level mt-3">
      <span>{{ key.name }} · {{ new Date(key.createdAt).toLocaleDateString() }}</span>
      <button class="button is-danger is-light" :disabled="busy" @click="remove(key)">Entfernen</button>
    </div>
    <button class="button is-primary mt-3" :disabled="busy" @click="add">Passkey hinzufügen</button>
    <p v-if="message" class="mt-2" role="status">{{ message }}</p>
  </section>
</template>
