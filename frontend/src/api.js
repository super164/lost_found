function getToken() {
  return localStorage.getItem('token') || ''
}

function clearAuth(reason) {
  localStorage.removeItem('token')
  localStorage.removeItem('user')
  localStorage.removeItem('loggedIn')
  if (reason) sessionStorage.setItem('logoutReason', reason)
  window.dispatchEvent(new Event('auth-changed'))
  if (window.location.hash.indexOf('#/login') !== 0) {
    const q = reason ? `?reason=${encodeURIComponent(reason)}` : ''
    window.location.hash = `#/login${q}`
  }
}

export async function api(path, options = {}) {
  const headers = { ...(options.headers || {}) }
  if (!headers['Content-Type'] && !(options.body instanceof FormData)) {
    headers['Content-Type'] = 'application/json'
  }
  const token = getToken()
  if (token) headers.Authorization = `Bearer ${token}`

  const res = await fetch(`/api${path}`, { ...options, headers })
  const text = await res.text()
  const data = text ? JSON.parse(text) : null

  if (res.status === 401 || res.status === 403) {
    const reason = (data && data.reason) || (res.status === 403 ? 'disabled' : 'deleted')
    clearAuth(reason)
    throw new Error((data && data.message) || 'unauthorized')
  }
  if (!res.ok) {
    throw new Error((data && data.message) || 'request_failed')
  }
  return data
}

export function setAuth(token, user) {
  localStorage.setItem('token', token)
  localStorage.setItem('user', JSON.stringify(user))
  localStorage.setItem('loggedIn', 'true')
  window.dispatchEvent(new Event('auth-changed'))
}

export function logout(reason) {
  clearAuth(reason)
}

export function getUser() {
  return JSON.parse(localStorage.getItem('user') || '{}')
}

