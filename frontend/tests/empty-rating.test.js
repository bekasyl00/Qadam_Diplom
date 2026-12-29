import { createSSRApp } from 'vue'
import { renderToString } from 'vue/server-renderer'
import { expect, test, vi } from 'vitest'

vi.mock('../src/stage/ServerPortfolio.vue', () => ({ default: { render: () => null } }))
vi.mock('../src/stage/local', () => ({ projectHistory: () => [] }))

test('QADAM-22 new team sees no reviews instead of a zero rating', async () => {
  vi.stubEnv('VITE_DATA_MODE', 'api')
  vi.stubEnv('VITE_AUTH_MODE', 'keycloak')
  vi.stubGlobal('window', { setInterval: vi.fn(), addEventListener: vi.fn() })
  const fetchMock = vi.fn(async () => ({
    ok: true,
    status: 200,
    json: async () => ({ data: { average: null, count: 0, completed: 0 } }),
  }))
  vi.stubGlobal('fetch', fetchMock)
  try {
    const { default: ProjectHistory } = await import('../src/stage/ProjectHistory.vue')
    const app = createSSRApp(ProjectHistory, { side: 'team', actor: 'fixture' })
    // Let the component finish its asynchronous reputation request before rendering.
    app.mixin({ serverPrefetch: () => new Promise(resolve => setTimeout(resolve, 0)) })
    const html = await renderToString(app)
    expect(fetchMock.mock.calls[0]?.[0]).toBe('/api/reputation/me')
    expect(html).toContain('Отзывов пока нет')
    expect(html).not.toMatch(/0(?:\.0)?\s*\/\s*5/)
  } finally {
    vi.unstubAllGlobals()
    vi.unstubAllEnvs()
  }
})
