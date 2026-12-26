<script setup lang="ts">
import { computed, ref, inject } from 'vue'
import { type Side, type Criterion, type Verdict, accepted, last } from './project'
import { safeUrl } from '../domain/scoring'
const props = defineProps<{ item: Criterion; side: Side; closed: boolean }>()
const command = inject<(body: object) => void>('deliveryCommand')
const text = ref('')
const reason = ref('')
const verdict = ref<Verdict>('Принято')
const pending = computed(() => !!last(props.item) && !last(props.item)?.verdict)
function send() {
  if (props.closed || pending.value || accepted(props.item) || !text.value.trim()) return
  if (command) return command({ action: 'submit', id: props.item.id, evidence: text.value })
  props.item.history.push({ evidence: text.value, sent: new Date().toLocaleString('ru') })
  text.value = ''
}
function check() {
  const a = last(props.item)
  if (props.closed || !a || a.verdict || (!reason.value.trim() && verdict.value !== 'Принято'))
    return
  if (command)
    return command({
      action: 'check',
      id: props.item.id,
      verdict: verdict.value,
      reason: reason.value,
    })
  Object.assign(a, {
    checked: new Date().toLocaleString('ru'),
    reason: reason.value,
    verdict: verdict.value,
  })
  reason.value = ''
  verdict.value = 'Принято'
}
</script>
<template>
  <article class="stage panel">
    <small>{{ item.required ? 'Обязательно' : 'Дополнительно' }} · {{ item.weight }}%</small>
    <h3>{{ item.result }}</h3>
    <p>{{ item.condition }} → {{ item.action }}</p>
    <div class="note" v-for="(a, i) in item.history" :key="i">
      <small>Сдача {{ i + 1 }} · {{ a.sent }}</small>
      <p>
        <a
          v-if="safeUrl(a.evidence)"
          :href="safeUrl(a.evidence)!"
          rel="noreferrer"
          target="_blank"
          >{{ a.evidence }}</a
        ><template v-else>{{ a.evidence }}</template>
      </p>
      <b>{{ a.verdict || 'Ожидает проверки' }} {{ a.checked }}</b>
      <p>{{ a.reason }}</p>
    </div>
    <form
      class="stage"
      v-if="!closed && side === 'team' && !pending && !accepted(item)"
      @submit.prevent="send"
    >
      <label>Ссылка или комментарий<input v-model.trim="text" required /></label>
      <button class="button primary" :disabled="!text">Сдать пункт</button>
    </form>
    <form class="stage" v-if="!closed && side === 'business' && pending" @submit.prevent="check">
      <label
        >Решение<select v-model="verdict">
          <option>Принято</option>
          <option>Частично</option>
          <option>Доработать</option>
        </select></label
      >
      <label>Причина<input v-model.trim="reason" :required="verdict !== 'Принято'" /></label>
      <button class="button primary">Сохранить решение</button>
    </form>
  </article>
</template>
