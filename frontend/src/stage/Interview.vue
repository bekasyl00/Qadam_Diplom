<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { questions, answerText, type Answer } from './brief'
import { localDraft } from './local'
import { actorHeaders } from '../services/api-contract'
import { useWorkspace } from '../stores/workspace'
import VoiceRecorder from '../components/VoiceRecorder.vue'
const props = defineProps<{ scope: string; start: boolean }>()
const emit = defineEmits<{ apply: [answers: Record<string, Answer>, focus: string] }>()
const { state: d, error } = localDraft('interview.' + props.scope, {
  index: 0,
  answers: Object.fromEntries(
    questions.map((q) => [q.id, { choices: [], text: '', unknown: false, version: 1 } as Answer]),
  ),
})
const open = ref(props.start)
const question = computed(() => questions[d.value.index])
const answer = computed(() => d.value.answers[question.value.id])
const help = ref(false)
const facts = computed(() =>
  questions.map((q) => ({ ...q, value: answerText(d.value.answers[q.id]) })).filter((q) => q.value),
)
const workspace = useWorkspace()
const trail = ref<number[]>([])
const loadingGuide = ref(false)
const guideError = ref(false)
const suggestions = ref<{ id: string; value: string; version: number }[]>([])
let lastFinish = false
async function advance(finish = false) {
  lastFinish = finish
  const current = d.value.index
  if (workspace.mode === 'demo') {
    d.value.index = finish ? questions.length : current + 1
    return
  }
  loadingGuide.value = true
  guideError.value = false
  try {
    const facts = Object.fromEntries(questions.map(({ id }) => {
      const a = d.value.answers[id]
      return [id, { id, value: answerText(a), version: a.version, unknown: a.unknown }]
    }))
    const base = (import.meta.env.VITE_API_BASE_URL || '/api').replace(/\/$/, '')
    const response = await fetch(base + '/ai/interview', {
      method: 'POST',
      headers: { ...actorHeaders(workspace.actorId), 'Content-Type': 'application/json' },
      body: JSON.stringify(facts),
      signal: AbortSignal.timeout(15000),
    })
    if (!response.ok) throw Error()
    const { data } = await response.json()
    suggestions.value = data.hypotheses.filter((h: { id: string; value: string; version: number }) =>
      facts[h.id]?.value === h.value && facts[h.id].version === h.version)
    trail.value.push(current)
    const next = questions.findIndex(q => q.id === data.next)
    d.value.index = finish || next < 0 ? questions.length : next
  } catch {
    guideError.value = true
  } finally {
    loadingGuide.value = false
  }
}
const hypotheses = computed(() => workspace.mode === 'api' ? suggestions.value :
  ['problem', 'impact', 'process']
    .map((id) => facts.value.find((q) => q.id === id))
    .filter((q) => !!q),
)
watch(
  () => d.value.index,
  () => (help.value = false),
)
function restart() {
  if (!window.confirm('Удалить локальные ответы интервью?')) return
  trail.value = []
  suggestions.value = []
  d.value.index = 0
  for (const a of Object.values(d.value.answers)) {
    a.text = ''
    a.choices = []
    a.unknown = false
    a.version++
  }
}
function choose(value: string) {
  const a = answer.value
  a.unknown = false
  a.choices = question.value.multi
    ? a.choices.includes(value)
      ? a.choices.filter((v) => v !== value)
      : [...a.choices, value]
    : [value]
  a.version++
}
</script>
<template>
  <section class="panel stage">
    <div class="row">
      <button class="text-link" @click="open = !open">
        {{ open ? 'Пауза' : d.index ? 'Продолжить интервью' : 'Помоги найти задачу' }}</button
      ><small>Пример для заказов · ответы сохраняются в браузере</small>
    </div>
    <button v-if="open && facts.length" class="text-link" @click="restart">Начать заново</button>
    <p v-if="error" role="alert">Не удалось сохранить ответы.</p>
    <p v-if="loadingGuide">Выбираем следующий вопрос…</p>
    <p v-if="guideError" role="alert">Проверьте соединение и вход. <button @click="advance(lastFinish)">Повторить</button></p>
    <template v-if="open && !loadingGuide">
      <template v-if="question">
        <small>Вопрос {{ d.index + 1 }} из {{ questions.length }}</small>
        <h2>{{ question.id === 'problem' && /вручную/i.test(d.answers.process.text) ? 'На что уходит больше всего времени и когда произошла последняя ошибка?' : question.title }}</h2>
        <p>
          {{ question.multi ? 'Можно выбрать несколько' : 'Выберите один ответ или напишите свой' }}
        </p>
        <div class="tiles">
          <label class="pick" v-for="v in question.options" :key="v"
            ><input
              :type="question.multi ? 'checkbox' : 'radio'"
              :checked="!answer.unknown && answer.choices.includes(v)"
              @change="choose(v)"
            />{{ v }}</label
          >
        </div>
        <label
          >Свой вариант<textarea
            rows="2"
            maxlength="1000"
            v-model="answer.text"
            @input="
              () => {
                answer.unknown = false
                answer.version++
              }
            "
          />
        </label>
        <div class="row">
          <VoiceRecorder
            :key="question.id"
            :context="question.title"
            :max-length="1000"
            v-model="answer.text"
            @update:model-value="
              () => {
                answer.unknown = false
                answer.version++
              }
            "
          />
          <button class="text-link" @click="help = !help">Объяснить</button>
        </div>
        <p v-if="help" class="note">{{ question.hint }}</p>
        <div class="row">
          <button class="button primary" :disabled="!answerText(answer)" @click="advance()">
            Далее
          </button>
          <button
            class="button secondary"
            @click="
              () => {
                answer.choices = []
                answer.text = ''
                answer.unknown = true
                answer.version++
                advance()
              }
            "
          >
            Не знаю
          </button>
          <button class="text-link" @click="advance(true)">Завершить сейчас</button>
        </div>
      </template>
      <template v-else>
        <h2>Что перенести в черновик?</h2>
        <p v-if="!facts.length">Вернитесь и добавьте хотя бы один факт.</p>
        <button
          class="pick"
          v-for="q in hypotheses.length ? hypotheses : facts.slice(0, 1)"
          :key="q.id"
          @click="emit('apply', d.answers, q.id)"
        >
          {{
            q.id === 'process'
              ? 'Упорядочить процесс'
              : q.id === 'impact'
                ? 'Снизить последствия'
                : q.id === 'people' ? 'Упростить работу участников' : q.id === 'frequency' ? 'Сократить частоту ошибок' : 'Решить проблему'
          }}
          · «{{ q.value }}»
        </button>
        <p>Перенесутся известные ответы. Проверьте их перед подтверждением.</p>
      </template>
      <button v-if="d.index" class="text-link" @click="d.index = trail.pop() ?? d.index - 1">Назад</button>
    </template>
  </section>
</template>
