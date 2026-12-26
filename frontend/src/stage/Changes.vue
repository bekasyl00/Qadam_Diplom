<script setup lang="ts">
import { ref, inject } from 'vue'
import { type Project, type Side, sides, decide } from './project'
const props = defineProps<{ project: Project; side: Side }>()
const command = inject<(body: object) => void>('deliveryCommand')
function canChange(p: Project) {
  return !p.closed && p.agreed.includes('team') && p.agreed.includes('business')
}
function respond(i: number, ok: boolean) {
  const c = props.project.changes[i] as Project['changes'][number] & { id?: number }
  if (command)
    return command({ action: ok ? 'accept' : 'reject', requestId: c.id, reply: replies.value[i] })
  decide(props.project, c, props.side, ok, replies.value[i])
}
const field = ref<'scope' | 'deadline'>('scope')
const after = ref(''),
  reason = ref(''),
  impact = ref('')
const replies = ref<Record<number, string>>({})
function submit() {
  const p = props.project
  if (!canChange(p)) return
  if (after.value === p[field.value] || !after.value || !reason.value || !impact.value) return
  if (command)
    return command({
      action: 'propose',
      field: field.value,
      after: after.value,
      reason: reason.value,
      impact: impact.value,
    })
  p.changes.push({
    field: field.value,
    author: props.side,
    version: p.version,
    before: p[field.value],
    after: after.value,
    reason: reason.value,
    impact: impact.value,
    created: new Date().toLocaleString('ru'),
  })
  after.value = reason.value = impact.value = ''
}
</script>
<template>
  <p>v{{ project.version }} · {{ project.scope }} · {{ project.deadline }}</p>
  <p v-if="!project.closed && !canChange(project)">Сначала согласуйте критерии приёмки.</p>
  <form class="stage panel" v-if="canChange(project)" @submit.prevent="submit">
    <label
      >Что изменить<select v-model="field">
        <option value="scope">Объём работ</option>
        <option value="deadline">Срок</option>
      </select></label
    >
    <p>Было · {{ project[field] }}</p>
    <label>Станет<input required v-model.trim="after" /></label>
    <label>Причина<input required v-model.trim="reason" /></label
    ><label>Влияние на сроки<input required v-model.trim="impact" /></label>
    <button class="button primary" :disabled="!after || after === project[field]">
      Предложить изменение
    </button>
  </form>
  <article class="panel stage" v-for="(c, i) in project.changes" :key="i">
    <small>{{ sides[c.author] }} · {{ c.created }} · v{{ c.version }}</small>
    <h3>{{ c.field === 'scope' ? 'Объём' : 'Срок' }} · {{ c.before }} → {{ c.after }}</h3>
    <p>{{ c.reason }} · {{ c.impact }}</p>
    <p v-if="c.by">{{ c.decision }} · {{ sides[c.by] }} · {{ c.date }} · {{ c.reply }}</p>
    <p v-else-if="side === c.author">Ждём ответа второй стороны</p>
    <template v-else
      ><label>Ответ<input v-model.trim="replies[i]" /></label>
      <div class="row">
        <button
          v-for="ok in [true, false]"
          :key="String(ok)"
          :disabled="!replies[i]"
          class="button secondary"
          @click="respond(i, ok)"
        >
          {{ ok ? 'Согласовать' : 'Отклонить' }}
        </button>
      </div></template
    >
  </article>
</template>
