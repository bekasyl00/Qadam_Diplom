import { shallowRef } from 'vue'

export const secure =
  import.meta.env.VITE_DATA_MODE !== 'demo' && import.meta.env.VITE_AUTH_MODE === 'keycloak'
export interface Session {
  accountId: string
  actorId: string
  name: string
  role: 'team' | 'business' | ''
  devices: string[]
  csrf: string
}
export const session = shallowRef<Session>()
export async function loadSession() {
  const res = await fetch('/api/auth/session', {
    cache: 'no-store',
    signal: AbortSignal.timeout(15000),
  })
  if (res.status === 401) {
    session.value = undefined
    return
  }
  if (!res.ok) throw Error('Сервис входа недоступен')
  session.value = (await res.json()).data
  return session.value
}
export async function sessionFetch(input: string, init: RequestInit = {}) {
  if (!secure) return fetch(input, init)
  const url = new URL(input, location.origin)
  if (url.origin !== location.origin) throw Error('Требуется единый домен API')
  const headers = new Headers(init.headers)
  headers.delete('X-Demo-Actor')
  if (init.method && init.method !== 'GET') {
    const user = session.value || (await loadSession())
    if (!user) throw Error('Войдите в аккаунт')
    headers.set('X-CSRF-Token', user.csrf)
  }
  const res = await fetch(url, { ...init, headers, redirect: 'error', cache: 'no-store' })
  if (res.status === 401) {
    session.value = undefined
    if (location.pathname !== '/login') location.replace('/login')
  }
  return res
}
export async function logout() {
  const res = await sessionFetch('/api/auth/logout-all', { method: 'POST' })
  if (!res.ok) throw Error('Не удалось завершить сеансы')
  session.value = undefined
  location.replace('/login')
}
