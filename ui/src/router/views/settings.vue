<script>
import Layout from '@layouts/main.vue'
import { mapState } from 'vuex'
import store from '@state/store'
import axios from 'axios'
import HomeAssistant from './homeAssistant.vue'
import Backup from './backup.vue'
import SiteDefaults from './siteSettings.vue'
import SSOSettings from './ssoSettings.vue'
import Passkeys from './passkeys.vue'

export default {
  page: {
    title: 'Settings',
  },
  components: { Layout, HomeAssistant, Backup, SiteDefaults, SSOSettings, Passkeys },
  props: {
    user: {
      type: Object,
      required: true,
    },
    me: {
      type: Object,
      required: true,
    },
  },
  data: function() {
    return {
      version: __HAMMOND_VERSION__,
      settingsModel: {
        currency: this.me?.currency || '',
        distanceUnit: this.me?.distanceUnit,
        dateFormat: this.me?.dateFormat,
      },
      tryingToSave: false,
      tryingToSavePass: false,
      changePassModel: {
        old: '',
        new: '',
        renew: '',
      },
      dateFormatMasters: ['dd/MM/yyyy', 'MM/dd/yyyy', 'yyyy/MM/dd'],
    }
  },
  computed: {
    ...mapState('vehicles', ['currencyMasters', 'distanceUnitMasters']),
    ...mapState('utils', { siteDefaults: 'settings' }),
    isAdmin() { return this.user && this.user.role === 'ADMIN' },
    passwordValid() {
      if (this.changePassModel.new === '' || this.changePassModel.renew === '') {
        return true
      }

      return this.changePassModel.new === this.changePassModel.renew
    },
    filteredCurrencyMasters() {
      return this.currencyMasters.filter((option) => {
        return (
          option.namePlural
            .toString()
            .toLowerCase()
            .indexOf(this.settingsModel.currency.toLowerCase()) >= 0 ||
          option.code
            .toString()
            .toLowerCase()
            .indexOf(this.settingsModel.currency.toLowerCase()) >= 0
        )
      })
    },
  },
  methods: {
    changePassword() {
      if (!this.passwordValid) {
        return
      }
      this.tryingToSavePass = true

      axios
        .post('/api/changePassword', {
          oldPassword: this.changePassModel.old,
          newPassword: this.changePassModel.new,
        })
        .then((data) => {
          this.$buefy.toast.open({
            message: 'Password changed successfully. You will be logged out now.',
            type: 'is-success',
            duration: 3000,
          })
          this.$router
            .push({ name: 'logout' })
            .then((succ) => {
              console.log(succ)
            })
            .catch((err) => console.log('error:', err))
        })
        .catch((ex) => {
          let errorMessage = ex.message
          if (ex.response && ex.response.data?.errors?.changePassword) {
            errorMessage = ex.response.data?.errors?.changePassword
          }
          this.$buefy.toast.open({
            duration: 5000,
            message: errorMessage,
            position: 'is-bottom',
            type: 'is-danger',
          })
        })
        .finally(() => {
          this.tryingToSavePass = false
        })
    },
    saveSettings() {
      this.tryingToSave = true
      store
        .dispatch(`utils/saveUserSettings`, { settings: this.settingsModel })
        .then((data) => {
          this.$buefy.toast.open({
            message: 'Settings saved successfully',
            type: 'is-success',
            duration: 3000,
          })
        })
        .catch((ex) => {
          this.$buefy.toast.open({
            duration: 5000,
            message: ex,
            position: 'is-bottom',
            type: 'is-danger',
          })
        })
        .finally(() => {
          this.tryingToSave = false
        })
    },
    formatCurrency(option) {
      return `${option.namePlural} (${option.code})`
    },
  },
}
</script>

<template>
  <Layout>
    <h1 class="title">Your Settings</h1>
    <div class="columns"
      ><div class="column">
        <form class="box " @submit.prevent="saveSettings">
          <h1 class="subtitle">
            These will be used as default values whenever you create a new fillup or expense.
          </h1>
          <b-field label="Currency">
            <b-autocomplete
              v-model="settingsModel.currency"
              :custom-formatter="formatCurrency"
              placeholder="Currency"
              :data="filteredCurrencyMasters"
              :keep-first="true"
              :open-on-focus="true"
              required
              @select="(option) => (selected = option)"
            ></b-autocomplete>
          </b-field>
          <b-field label="Distance Unit">
            <b-select v-model.number="settingsModel.distanceUnit" placeholder="Distance Unit" required expanded>
              <option v-for="(option, key) in distanceUnitMasters" :key="key" :value="key">
                {{ `${option.long} (${option.short})` }}
              </option>
            </b-select>
          </b-field>
          <b-field label="Date Format">
            <b-select v-model.number="settingsModel.dateFormat" placeholder="Date Format" required expanded>
              <option v-for="option in dateFormatMasters" :key="option" :value="option">
                {{ `${option}` }}
              </option>
            </b-select>
          </b-field>
          <br />
          <b-field>
            <b-button tag="input" native-type="submit" :disabled="tryingToSave" type="is-primary" value="Save" expanded> </b-button>
          </b-field>
        </form>
      </div>
      <div class="column">
        <form class="box" @submit.prevent="changePassword">
          <h1 class="subtitle">Change password</h1>
          <b-field label="Old Password">
            <b-input v-model="changePassModel.old" required minlength="6" password-reveal type="password"></b-input>
          </b-field>
          <b-field label="New Password">
            <b-input v-model="changePassModel.new" required minlength="6" password-reveal type="password"></b-input>
          </b-field>
          <b-field label="Repeat New Password">
            <b-input v-model="changePassModel.renew" required minlength="6" password-reveal type="password"></b-input>
          </b-field>
          <p v-if="!passwordValid" class="help is-danger">Password values don't match</p>
          <b-field>
            <b-button tag="input" native-type="submit" :disabled="!passwordValid" type="is-primary" value="Change Password" expanded> </b-button>
          </b-field>
        </form>
      </div>
    </div>
    <Passkeys />
    <div class="columns is-multiline hm-integration-settings">
      <div class="column is-half"><HomeAssistant /></div>
      <div class="column is-half"><SSOSettings /></div>
    </div>
    <SiteDefaults v-if="isAdmin && siteDefaults" :user="user" :settings="siteDefaults" />
    <Backup v-if="isAdmin" />
    <section v-else id="backup" class="box hm-settings-panel">
      <h2 class="title is-5">Datenimport</h2>
      <p>Vollständige Backups und Wiederherstellungen sind Administratoren vorbehalten.</p>
      <router-link :to="{ name: 'import' }">Eigene Daten importieren</router-link>
    </section>
    <section class="box hm-settings-panel project-info" aria-labelledby="project-title">
      <h2 id="project-title" class="title is-5">Weitere Informationen</h2>
      <p>Hammond Modern · Installierte Version <strong>{{ version }}</strong></p>
      <div class="project-links">
        <div>
          <h3 class="heading">Projekt</h3>
          <a href="https://github.com/Skoun181/hammond-modern" target="_blank" rel="noopener noreferrer">Projektseite auf GitHub</a>
          <a href="https://github.com/Skoun181/hammond-modern/releases" target="_blank" rel="noopener noreferrer">Versionen und Änderungen</a>
          <a href="https://github.com/Skoun181/hammond-modern/discussions" target="_blank" rel="noopener noreferrer">Fragen und Hilfe</a>
        </div>
        <div>
          <h3 class="heading">Feedback</h3>
          <a href="https://github.com/Skoun181/hammond-modern/issues/new?template=bug_report.md" target="_blank" rel="noopener noreferrer">Fehler melden</a>
          <a href="https://github.com/Skoun181/hammond-modern/issues/new?template=feature_request.md" target="_blank" rel="noopener noreferrer">Neue Funktion vorschlagen</a>
          <a href="https://github.com/Skoun181/hammond-modern/issues/new?template=improvement_request.md" target="_blank" rel="noopener noreferrer">Verbesserung vorschlagen</a>
        </div>
      </div>
      <p class="help">Die Links öffnen GitHub in einem neuen Tab. Entferne persönliche Daten und Zugangsdaten aus Screenshots und Protokollen, bevor du sie veröffentlichst.</p>
    </section>
  </Layout>
</template>

<style scoped>
.project-links { display:grid; grid-template-columns:repeat(auto-fit,minmax(min(100%,16rem),1fr)); gap:1rem; margin:1.25rem 0; }
.project-links .heading { color:var(--hm-muted); margin-bottom:.4rem; }
.project-links a { display:block; width:fit-content; padding:.45rem 0; text-decoration:underline; text-underline-offset:.2em; }
</style>
