<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { useWorkspace } from '../stores/workspace'
import { example, type Project } from './project'
import Board from './Board.vue'
import LiveDelivery from './LiveDelivery.vue'
const live =
  import.meta.env.VITE_DATA_MODE !== 'demo' && import.meta.env.VITE_AUTH_MODE === 'keycloak'
const route = useRoute()
const store = useWorkspace()
const boardKey = computed(() => JSON.stringify([route.params.id, route.query.task, store.actorId]))
const seed = ref<Project>()
const failed = ref(false)
let request = 0
watch(
  boardKey,
  async () => {
    if (live) return
    const actor = store.actorId
    const id = String(route.params.id)
    const tick = ++request
    seed.value = undefined
    failed.value = false
    if (id === 'example') {
      seed.value = example()
      return
    }
    const taskId = String(route.query.task || '')
    try {
      if (!taskId || !actor) throw Error()
      const [task, offers] = await Promise.all([
        store.api.getTask(taskId),
        store.api.listProposals(taskId),
      ])
      const offer = offers.find((o) => o.id === id && o.status === 'accepted')
      if (!offer || !task.confirmedSnapshot || (actor !== task.ownerId && actor !== offer.teamId))
        throw Error()
      if (tick === request)
        seed.value = {
          ...example(
            task.confirmedSnapshot,
            store.teams.find((t) => t.id === offer.teamId)?.technologies.join(', ') || '',
          ),
          taskId,
          proposalId: id,
          members: { business: task.ownerId, team: offer.teamId },
        }
    } catch {
      if (tick === request) failed.value = true
    }
  },
  { immediate: true },
)
</script>
<template>
  <LiveDelivery v-if="live" :key="boardKey" :id="String(route.params.id)" />
  <Board v-else-if="seed" :key="boardKey" :seed="seed" :id="seed.proposalId" />
  <p v-else role="status">
    {{ failed ? 'Принятый проект недоступен для этой роли.' : 'Загружаем проект…' }}
  </p>
</template>
