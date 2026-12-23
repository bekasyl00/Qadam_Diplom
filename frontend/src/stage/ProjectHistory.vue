<script setup lang="ts">
import { computed, ref, onUnmounted } from 'vue'
import { projectHistory } from './local'
import { visible, type Side } from './project'
const props = defineProps<{ actor: string; side: Side }>()
const projects = ref(projectHistory())
function refresh() {
  projects.value = projectHistory()
}
window.addEventListener('storage', refresh)
onUnmounted(() => window.removeEventListener('storage', refresh))
const own = computed(() => projects.value.filter((p) => p.members[props.side] === props.actor))
const closed = computed(() => own.value.filter((p) => p.closed))
const ratings = computed(() =>
  closed.value
    .filter((p) => visible(p, Date.now()))
    .flatMap((p) => {
      const review = p.reviews[props.side === 'team' ? 'business' : 'team']
      return review ? [review.rating] : []
    }),
)
</script>
<template>
  <section class="stage panel">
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
