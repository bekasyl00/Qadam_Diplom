import { afterEach, expect, it, vi } from 'vitest'

afterEach(() => {
  vi.unstubAllGlobals()
  vi.unstubAllEnvs()
  vi.resetModules()
})

it('sends CSRF only to the current origin and removes the demo identity', async () => {
  vi.stubEnv('VITE_AUTH_MODE', 'keycloak')
  vi.stubEnv('VITE_DATA_MODE', 'api')
  vi.stubGlobal('location', { origin: 'https://test.example', pathname: '/profile' })
  const request = vi.fn(async (_url: URL | string, _init?: RequestInit) =>
    Response.json({ data: { csrf: 'test-value' } }),
  )
  vi.stubGlobal('fetch', request)
  const { sessionFetch } = await import('./session')
  await sessionFetch('/api/tasks', { method: 'POST', headers: { 'X-Demo-Actor': 'untrusted' } })
  const headers = new Headers(request.mock.calls[1][1]?.headers)
  expect(headers.has('X-Demo-Actor')).toBe(false)
  expect(headers.get('X-CSRF-Token')).toBe('test-value')
  await expect(sessionFetch('https://other.example/', { method: 'POST' })).rejects.toThrow()
  expect(request).toHaveBeenCalledTimes(2)
})
