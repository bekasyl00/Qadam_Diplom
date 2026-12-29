import { createRenderer, nextTick } from 'vue'
import { expect, test, vi } from 'vitest'

vi.mock('../src/stage/ServerPortfolio.vue', () => ({ default: { render: () => null } }))
vi.mock('../src/stage/local', () => ({ projectHistory: () => [] }))

// Mount the production component in memory without starting a browser or a live server.
const make = (text = '') => ({ text, children: [], parent: null })
const content = (node) => node.text + node.children.map(content).join('')
const renderer = createRenderer({
  createElement: () => make(),
  createText: make,
  createComment: () => make(),
  patchProp() {},
  setText(node, text) { node.text = text },
  setElementText(node, text) {
    node.children = []
    node.text = text
  },
  parentNode: (node) => node.parent,
  nextSibling: (node) => node.parent?.children[node.parent.children.indexOf(node) + 1] ?? null,
  insert(node, parent, anchor) {
    node.parent = parent
    const index = parent.children.indexOf(anchor)
    if (index < 0) parent.children.push(node)
    else parent.children.splice(index, 0, node)
  },
  remove(node) {
    if (node.parent) node.parent.children = node.parent.children.filter(child => child !== node)
  },
})

test('QADAM-22 new team sees no reviews instead of a zero rating', async () => {
  vi.stubEnv('VITE_DATA_MODE', 'api')
  vi.stubEnv('VITE_AUTH_MODE', 'keycloak')
  vi.stubGlobal('window', { setInterval, clearInterval, addEventListener() {}, removeEventListener() {} })
  const fetchMock = vi.fn(async () => ({
    ok: true,
    status: 200,
    json: async () => ({ data: { average: null, count: 0, completed: 0 } }),
  }))
  vi.stubGlobal('fetch', fetchMock)
  const root = make()
  let app
  try {
    const { default: ProjectHistory } = await import('../src/stage/ProjectHistory.vue')
    app = renderer.createApp(ProjectHistory, { side: 'team', actor: 'fixture' })
    app.mount(root)
    await new Promise(resolve => setTimeout(resolve, 0))
    await nextTick()
    expect(fetchMock.mock.calls[0]?.[0]).toBe('/api/reputation/me')
    expect(content(root)).toContain('Отзывов пока нет')
    expect(content(root)).not.toMatch(/0(?:\.0)?\s*\/\s*5/)
  } finally {
    app?.unmount()
    vi.unstubAllGlobals()
    vi.unstubAllEnvs()
  }
})
