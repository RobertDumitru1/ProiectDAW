export const USE_MOCK = import.meta.env.VITE_USE_MOCK === 'true'

export class ApiError extends Error {
  constructor(status, message) {
    super(message)
    this.status = status
  }
}

export async function request(method, path, { body, form } = {}) {
  const { status, data } = USE_MOCK
    ? await sendToMock(method, path, form ?? body)
    : await sendToServer(method, path, body, form)

  if (status >= 400) {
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
    throw new ApiError(502, 'Serverul nu răspunde. Verifică dacă backendul rulează pe portul 8080.')
  }
  return { status: response.status, data: await response.json() }
}

async function sendToMock(method, path, body) {
  const { handle } = await import('../mock/server.js')
  await new Promise((resolve) => setTimeout(resolve, 150))
  return handle(method, path, body)
}

export function query(params) {
  const search = new URLSearchParams()
  for (const [key, value] of Object.entries(params)) {
    if (value !== undefined && value !== null && value !== '') search.set(key, value)
  }
  const text = search.toString()
  return text ? '?' + text : ''
}
