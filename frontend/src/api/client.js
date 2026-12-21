// Singurul loc din aplicație care trimite cereri. Paginile nu apelează fetch direct.

export const USE_MOCK = import.meta.env.VITE_USE_MOCK === 'true'

export class ApiError extends Error {
  constructor(status, message) {
    super(message)
    this.status = status
  }
}

// request('POST', '/posts', { body: {...} })      trimite JSON
// request('PUT', '/me/avatar', { form: formData }) trimite un fișier
export async function request(method, path, { body, form } = {}) {
  const { status, data } = USE_MOCK
    ? await sendToMock(method, path, form ?? body)
    : await sendToServer(method, path, body, form)

  if (status >= 400) {
    // Sesiunea a expirat în timpul folosirii: AuthContext ascultă evenimentul.
    // La /me și /login, 401 este un răspuns obișnuit.
    if (status === 401 && path !== '/me' && path !== '/login') {
      window.dispatchEvent(new Event('session-expired'))
    }
    throw new ApiError(status, data?.error ?? 'A apărut o eroare. Încearcă din nou.')
  }
  return data
}

async function sendToServer(method, path, body, form) {
  const options = { method }
  if (form) {
    // Browserul completează singur Content-Type, împreună cu separatorul multipart.
    options.body = form
  } else if (body) {
    options.headers = { 'Content-Type': 'application/json' }
    options.body = JSON.stringify(body)
  }

  let response
  try {
    response = await fetch('/api' + path, options)
  } catch {
    throw new ApiError(0, 'Nu există conexiune cu serverul.')
  }

  if (response.status === 204) return { status: 204, data: null }

  const isJSON = response.headers.get('Content-Type')?.includes('application/json')
  if (!isJSON) {
    // Go răspunde mereu cu JSON, deci răspunsul vine de la proxy: backendul nu rulează.
    throw new ApiError(502, 'Serverul nu răspunde. Verifică dacă backendul rulează pe portul 8080.')
  }
  return { status: response.status, data: await response.json() }
}

async function sendToMock(method, path, body) {
  const { handle } = await import('../mock/server.js')
  await new Promise((resolve) => setTimeout(resolve, 150)) // ca să se vadă starea de încărcare
  return handle(method, path, body)
}

// Construiește "?q=ana&page=2", sărind peste valorile goale.
export function query(params) {
  const search = new URLSearchParams()
  for (const [key, value] of Object.entries(params)) {
    if (value !== undefined && value !== null && value !== '') search.set(key, value)
  }
  const text = search.toString()
  return text ? '?' + text : ''
}
