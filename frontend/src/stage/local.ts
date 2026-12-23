import { ref, watch, onUnmounted, type Ref } from 'vue'

// Browser-only adapter. Never put identity credentials here.
export function localDraft<T>(id: string, seed: T) {
  const key = 'qadam.stage1.v1.' + id
  const error = ref(false)
  function read() {
    try {
      return JSON.parse(localStorage.getItem(key) || 'null') ?? JSON.parse(JSON.stringify(seed))
    } catch {
      error.value = true
      return JSON.parse(JSON.stringify(seed))
    }
  }
  const state = ref(read()) as Ref<T>
  let receiving = false
  watch(
    state,
    (value) => {
      if (receiving) return
      try {
        localStorage.setItem(key, JSON.stringify(value))
        error.value = false
      } catch {
        error.value = true
      }
    },
    { deep: true, flush: 'sync' },
  )
  function sync(event: StorageEvent) {
    if (event.key !== key && event.key !== null) return
    receiving = true
    state.value = read()
    receiving = false
  }
  window.addEventListener('storage', sync)
  onUnmounted(() => window.removeEventListener('storage', sync))
  return { state, error }
}

import type { Project } from './project'
export function projectHistory() {
  const list: Project[] = []
  try {
    for (const key of Object.keys(localStorage)) {
      if (!key.startsWith('qadam.stage1.v1.project.')) continue
      const project = JSON.parse(localStorage.getItem(key) || 'null')
      if (project?.members) list.push(project)
    }
  } catch {
    /* Browser storage may be disabled. */
  }
  return list
}
