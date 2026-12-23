<script setup lang="ts">
import { ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { useWorkspace } from '../stores/workspace'
import { example, type Project } from './project'
import Board from './Board.vue'
const route = useRoute()
const store = useWorkspace()
const id = String(route.params.id)
const seed = ref<Project>()
const failed = ref(false)
let request = 0
watch(
  () => store.actorId,
  async (actor) => {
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
  <Board v-if="seed" :seed="seed" :id="id" />
  <p v-else role="status">
    {{ failed ? 'Принятый проект недоступен для этой роли.' : 'Загружаем проект…' }}
  </p>
</template>
