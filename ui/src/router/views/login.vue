<script>
import Layout from '@layouts/main.vue'
import { authMethods } from '@state/helpers'
import appConfig from '@src/app.config'
import axios from 'axios'
import { usePasskey } from '@src/passkeys'

export default {
  page: {
    title: 'Log in',
    meta: [{ name: 'description', content: `Log in to ${appConfig.title}` }],
  },
  components: { Layout },
  data() {
    return {
      username: '',
      password: '',
      authError: null,
      tryingToLogIn: false,
      errorMessage: '',
      ssoEnabled: false,
      passkeyEnabled: false,
    }
  },
  async mounted() {
    try {
      const { data } = await axios.get('/api/auth/passkey/status')
      this.passkeyEnabled = !!data.enabled && window.isSecureContext && !!window.PublicKeyCredential
    } catch (_) { this.passkeyEnabled = false }
    try {
      const { data } = await axios.get('/api/auth/oidc/status')
      this.ssoEnabled = !!data.enabled
    } catch (_) { this.ssoEnabled = false }
  },
  computed: {
    ssoError() {
      const errors = {
        denied: 'Dein authentik-Konto ist nicht freigegeben oder keinem Hammond-Konto zugeordnet.',
        state: 'SSO-Anmeldung abgelaufen oder abgebrochen. Bitte erneut versuchen.',
        disabled: 'SSO ist nicht vollständig eingerichtet.',
        provider: 'authentik ist momentan nicht erreichbar.',
        exchange: 'OIDC-Token-Austausch fehlgeschlagen.',
        token: 'OIDC-Token konnte nicht verifiziert werden.',
        session: 'Die Hammond-Sitzung konnte nicht gestartet werden.',
      }
      return Object.prototype.hasOwnProperty.call(errors, this.$route.query.sso) ? errors[this.$route.query.sso] : ''
    },
    placeholders() {
      return import.meta.env.PROD
        ? {}
        : {
            username: 'Enter your username',
            password: 'Enter your password',
          }
    },
  },
  methods: {
    ...authMethods,
    async loginWithPasskey() {
      this.tryingToLogIn = true
      this.authError = null
      try {
        await usePasskey()
        await this.$store.dispatch('auth/completeSSO')
        await this.$store.dispatch('users/forceMe')
        await this.$router.push(this.$route.query.redirectFrom || { name: 'home' })
      } catch (error) {
        this.errorMessage = error.message || 'Passkey-Anmeldung fehlgeschlagen.'
        this.authError = error
      } finally { this.tryingToLogIn = false }
    },
    // Try to log the user in with the username
    // and password they provided.
    tryToLogIn() {
      this.tryingToLogIn = true
      this.errorMessage = ''
      // Reset the authError if it existed.
      this.authError = null
      return this.logIn({
        username: this.username,
        password: this.password,
      })
        .then((token) => {
          this.tryingToLogIn = false
          return this.$store.dispatch('users/forceMe').then(() =>
            this.$router.push(this.$route.query.redirectFrom || { name: 'home' }))
          // Redirect to the originally requested page, or to the home page
        })
        .catch((error) => {
          if (error.response?.data?.errors?.login) {
            this.errorMessage = error.response.data.errors.login
          }
          this.tryingToLogIn = false
          this.authError = error
        })
    },
  },
}
</script>

<template>
  <Layout>
    <form @submit.prevent="tryToLogIn">
      <b-field label="Email"> <b-input v-model="username" tag="b-input" name="username" type="email" :placeholder="placeholders.username"/></b-field>
      <b-field label="Password">
        <b-input v-model="password" tag="b-input" name="password" type="password" :placeholder="placeholders.password" />
      </b-field>
      <b-button tag="input" native-type="submit" :disabled="tryingToLogIn" type="is-primary">
        <BaseIcon v-if="tryingToLogIn" name="sync" spin />
        <span v-else>
          Log in
        </span>
      </b-button>
      <p v-if="authError"> There was an error logging in to your account. {{ errorMessage }} </p>
    </form>
    <b-button v-if="passkeyEnabled" class="mt-4" type="is-primary" outlined
      :disabled="tryingToLogIn" @click="loginWithPasskey">Mit Passkey anmelden</b-button>
    <b-notification v-if="ssoError" type="is-danger" :closable="false" class="mt-4">{{ ssoError }} Die lokale Anmeldung bleibt möglich.</b-notification>
    <form v-if="ssoEnabled" method="post" action="/api/auth/oidc/start" class="mt-4">
      <b-button native-type="submit" type="is-primary" outlined>Mit authentik anmelden</b-button>
    </form>
  </Layout>
</template>
