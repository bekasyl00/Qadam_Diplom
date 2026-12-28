<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { localDraft } from './local'
import type { publicEntry } from './project'
import { safeUrl } from '../domain/scoring'
const route = useRoute()
const demo = import.meta.env.VITE_DATA_MODE === 'demo' || route.params.id === 'example'
const remote = ref<ReturnType<typeof publicEntry>>(null)
const { state } = !demo
  ? { state: ref<Record<number, ReturnType<typeof publicEntry>>>({}) }
  : localDraft<Record<number, ReturnType<typeof publicEntry>>>('public.' + route.params.id, {})
watch(
  () => route.params.id,
  (id, _, cleanup) => {
    if (demo) return
    remote.value = null
    let active = true
    let timer: number | undefined
    async function refresh() {
      try {
        const base = (import.meta.env.VITE_API_BASE_URL || '/api').replace(/\/$/, '')
        const response = await fetch(base + '/public/portfolio/' + encodeURIComponent(String(id)), {
          cache: 'no-store',
          credentials: 'omit',
          signal: AbortSignal.timeout(10000),
        })
        const data = response.ok ? (await response.json()).data : null
        if (active) remote.value = data
      } catch {
        if (active) remote.value = null
      }
      if (active) timer = window.setTimeout(refresh, 10000)
    }
    void refresh()
    cleanup(() => {
      active = false
      window.clearTimeout(timer)
    })
  },
  { immediate: true },
)
const item = computed(() => (!demo ? remote.value : state.value[Number(route.query.entry)]))
function print() {
  window.print()
}
</script>
<template>
  <main id="main" class="stage panel" style="max-width: 740px; margin: 5vh auto">
    <span class="eyebrow">QADAM · ПОРТФОЛИО</span>
    <template v-if="item"
      ><h1>{{ item.title }}</h1>
      <h2>{{ item.role }} · {{ item.tech }}</h2>
      <p>{{ item.work }}</p>
      <strong>{{ item.stage }}</strong
      ><small>Принято {{ item.date }}</small>
      <a v-if="safeUrl(item.url)" class="text-link" :href="safeUrl(item.url)!" rel="noreferrer"
        >Посмотреть результат</a
      >
      <button class="button secondary no-print" @click="print">Печать / PDF</button></template
    >
    <p v-else>Запись недоступна или разрешение отозвано.</p>
  </main>
</template>
