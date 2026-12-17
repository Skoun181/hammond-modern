import axios from 'axios'

function decode(value) {
  const raw = atob(value.replace(/-/g, '+').replace(/_/g, '/'))
  return Uint8Array.from(raw, c => c.charCodeAt(0))
}
function encode(value) {
  const bytes = new Uint8Array(value)
  let raw = ''
  for (const byte of bytes) raw += String.fromCharCode(byte)
  return btoa(raw).replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, '')
}
function optionsForBrowser(options, registration) {
  const publicKey = { ...options.publicKey }
  publicKey.challenge = decode(publicKey.challenge)
  if (registration) publicKey.user = { ...publicKey.user, id: decode(publicKey.user.id) }
  for (const field of ['allowCredentials', 'excludeCredentials']) {
    if (publicKey[field]) publicKey[field] = publicKey[field].map(c => ({ ...c, id: decode(c.id) }))
  }
  return publicKey
}
function credentialJSON(credential) {
  if (typeof credential.toJSON === 'function') return credential.toJSON()
  const response = credential.response
  const result = {
    id: credential.id, rawId: encode(credential.rawId), type: credential.type,
    clientExtensionResults: credential.getClientExtensionResults(),
    response: { clientDataJSON: encode(response.clientDataJSON) },
  }
  if (response.attestationObject) {
    result.response.attestationObject = encode(response.attestationObject)
    if (response.getTransports) result.response.transports = response.getTransports()
  } else {
    result.response.authenticatorData = encode(response.authenticatorData)
    result.response.signature = encode(response.signature)
    result.response.userHandle = response.userHandle ? encode(response.userHandle) : null
  }
  return result
}
export async function usePasskey(registration = false) {
  if (!window.isSecureContext || !window.PublicKeyCredential || !navigator.credentials)
    throw new Error('Passkeys benötigen HTTPS und einen unterstützten Browser.')
  const base = registration ? '/api/passkeys' : '/api/auth/passkey/login'
  const { data } = await axios.post(base + '/begin', {})
  const publicKey = optionsForBrowser(data.options, registration)
  const credential = registration
    ? await navigator.credentials.create({ publicKey })
    : await navigator.credentials.get({ publicKey })
  if (!credential) throw new Error('Passkey-Vorgang abgebrochen.')
  await axios.post(base + '/finish', credentialJSON(credential), {
    headers: { 'X-Passkey-Transaction': data.transaction },
  })
}
