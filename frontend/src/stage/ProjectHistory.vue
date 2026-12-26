<script setup lang="ts">
import ServerPortfolio from './ServerPortfolio.vue'
import { computed, ref, onUnmounted } from 'vue'
import { projectHistory } from './local'
import { visible, type Side } from './project'
const props = defineProps<{ actor: string; side: Side }>()
const live =
  import.meta.env.VITE_DATA_MODE !== 'demo' && import.meta.env.VITE_AUTH_MODE === 'keycloak'
const projects = ref(live ? [] : projectHistory())
const stats = ref<{ completed: number; count: number; average: number | null }>()
const failed = ref(false)
async function load() {
  failed.value = false
  try {
    const r = await fetch('/api/reputation/me', {
      cache: 'no-store',
      signal: AbortSignal.timeout(15000),
    })
    if (r.status === 401) return location.replace('/login')
    if (!r.ok) throw Error()
    stats.value = (await r.json()).data
  } catch {
    failed.value = true
  }
}
if (live) void load()
const now = ref(Date.now())
const timer = window.setInterval(() => (now.value = Date.now()), 1000)
onUnmounted(() => window.clearInterval(timer))
function refresh() {
  if (!live) projects.value = projectHistory()
}
window.addEventListener('storage', refresh)
onUnmounted(() => window.removeEventListener('storage', refresh))
const own = computed(() => projects.value.filter((p) => p.members[props.side] === props.actor))
const closed = computed(() => own.value.filter((p) => p.closed))
const ratings = computed(() =>
  closed.value
    .filter((p) => visible(p, now.value))
    .flatMap((p) => {
      const review = p.reviews[props.side === 'team' ? 'business' : 'team']
      return review ? [review.rating] : []
    }),
)
</script>
<template>
  <section v-if="live" class="stage panel">
    <template v-if="props.side === 'team'">
      <h3>Мои принятые этапы</h3>
      <ServerPortfolio :key="props.actor" id="mine" />
    </template>
    <h3>Репутация</h3>
    <p v-if="stats">
      {{
        stats.average === null
          ? 'Отзывов пока нет'
          : stats.average.toFixed(1) + ' / 5 · отзывов ' + stats.count
      }}
      · завершено проектов {{ stats.completed }}
    </p>
    <button v-else-if="failed" @click="load">Повторить загрузку отзывов</button>
    <p v-else role="status">Загрузка…</p>
  </section>
  <section v-else class="stage panel">
    <h3>Репутация · локальные проекты</h3>
    <p>
      {{
        ratings.length
          ? (ratings.reduce((a, b) => a + b, 0) / ratings.length).toFixed(1) +
            ' / 5 · отзывов ' +
            ratings.length
          : 'Отзывов пока нет'
      }}
      · завершено проектов {{ closed.length }}
    </p>
    <RouterLink
      v-for="p in own"
      :key="p.proposalId"
      class="text-link"
      :to="{
        path: '/delivery/' + encodeURIComponent(p.proposalId),
        query: { task: p.taskId, tab: 'portfolio' },
      }"
      >{{ p.title }} · портфолио</RouterLink
    >
  </section>
</template>
