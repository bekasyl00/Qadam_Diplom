<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import { localDraft } from './local'
import type { publicEntry } from './project'
import { safeUrl } from '../domain/scoring'
const route = useRoute()
const { state } = localDraft<Record<number, ReturnType<typeof publicEntry>>>(
  'public.' + route.params.id,
  {},
)
const item = computed(() => state.value[Number(route.query.entry)])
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
