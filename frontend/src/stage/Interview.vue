<script setup lang="ts">
import { sessionFetch } from '../services/session'
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { actorHeaders } from '../services/api-contract'
import { questions as defaults, type Question, answerText, type Answer } from './brief'
import { localDraft } from './local'
import VoiceRecorder from '../components/VoiceRecorder.vue'
const props = defineProps<{ actor: string; scope: string; start: boolean }>()
const emit = defineEmits<{ apply: [answers: Record<string, Answer>, focus: string] }>()
const live = import.meta.env.VITE_DATA_MODE !== 'demo'
const catalog = ref<(Question & { ids: string[] })[]>([])
const questions = computed(() => (live ? catalog.value : defaults))
const initial = {
  index: 0,
  answers: Object.fromEntries(
    defaults.map((q) => [q.id, { choices: [], text: '', unknown: false, version: 1 } as Answer]),
  ),
}
const { state: d, error } = live
  ? { state: ref(initial), error: ref(false) }
  : localDraft('interview.' + props.scope, initial)
const saving = ref(false)
const message = ref('')
let revision = 0
let generation = 0
onBeforeUnmount(() => {
  generation++
})
function requestGuard() {
  const token = ++generation
  const actor = props.actor
  const scope = props.scope
  return () => token === generation && actor === props.actor && scope === props.scope
}
let retry = () => sync(false)
async function sync(write: boolean, index = 0) {
  if (!live) {
    d.value.index = index
    return
  }
  const active = requestGuard()
  saving.value = true
  message.value = ''
  retry = () => sync(write, index)
  try {
    const key = 'qadam.interview.' + props.scope
    const draft = sessionStorage.getItem(key) || crypto.randomUUID()
    sessionStorage.setItem(key, draft)
    const answers = Object.fromEntries(
      catalog.value.map((q) => {
        const a = d.value.answers[q.id]
        return [q.id, { ...a, choices: a.choices.map((v) => q.ids[q.options.indexOf(v)]) }]
      }),
    )
    const base = (import.meta.env.VITE_API_BASE_URL || '/api').replace(/\/$/, '')
    const response = await sessionFetch(base + '/interviews/' + draft, {
      method: write ? 'PUT' : 'GET',
      headers: { ...actorHeaders(props.actor), 'Content-Type': 'application/json' },
      body: write ? JSON.stringify({ revision, answers }) : undefined,
      signal: AbortSignal.timeout(20000),
    })
    if (!active()) return
    if (response.status === 409) {
      retry = () => sync(false)
      message.value = 'Ответы изменены. Повтор загрузит серверную версию вместо ваших изменений.'
      return
    }
    if ([401, 403].includes(response.status)) {
      message.value = 'Войдите как владелец задачи.'
      return
    }
    if (!response.ok) throw Error()
    const { data } = await response.json()
    if (!active()) return
    catalog.value = data.questions
    for (const q of catalog.value) {
      const a: Answer = data.state.answers[q.id] || {
        choices: [],
        text: '',
        unknown: false,
        version: 0,
      }
      d.value.answers[q.id] = { ...a, choices: a.choices.map((v) => q.options[q.ids.indexOf(v)]) }
    }
    revision = data.state.revision
    d.value.index = index
  } catch {
    message.value = 'Не удалось синхронизировать интервью.'
  } finally {
    saving.value = false
  }
}
if (live) void sync(false)
const open = ref(props.start)
const question = computed(() => questions.value[d.value.index])
const answer = computed(() => d.value.answers[question.value.id])
const help = ref(false)
const facts = computed(() =>
  questions.value
    .map((q) => ({ ...q, value: answerText(d.value.answers[q.id]) }))
    .filter((q) => q.value),
)
import { actorHeaders as guideHeaders } from '../services/api-contract'
import { useWorkspace } from '../stores/workspace'
import { questions as guideQuestions } from './brief'
const workspace = useWorkspace()
const trail = ref<number[]>([])
const loadingGuide = ref(false)
const guideError = ref(false)
const suggestions = ref<{ id: string; value: string; version: number }[]>([])
let lastIndex = 0
let redirecting = false
function jump(index: number) {
  redirecting = true
  d.value.index = index
  redirecting = false
}
watch(
  () => d.value.index,
  (index, previous) => {
    if (redirecting || workspace.mode !== 'api') return
    if (index < previous) {
      if (index === 0 && !Object.values(d.value.answers).some((a) => a.unknown || answerText(a))) {
        trail.value = []
        return
      }
      jump(trail.value.pop() ?? index)
      return
    }
    void advance(index >= guideQuestions.length, previous)
  },
  { flush: 'sync' },
)
let lastFinish = false
async function advance(finish: boolean, current: number) {
  const active = requestGuard()
  const actor = workspace.actorId
  lastFinish = finish
  lastIndex = current
  loadingGuide.value = true
  guideError.value = false
  try {
    const facts = Object.fromEntries(
      guideQuestions.map(({ id }) => {
        const a = d.value.answers[id]
        return [id, { id, value: answerText(a), version: a.version, unknown: a.unknown }]
      }),
    )
    const base = (import.meta.env.VITE_API_BASE_URL || '/api').replace(/\/$/, '')
    const response = await sessionFetch(base + '/ai/interview', {
      method: 'POST',
      headers: { ...guideHeaders(workspace.actorId), 'Content-Type': 'application/json' },
      body: JSON.stringify(facts),
      signal: AbortSignal.timeout(15000),
    })
    if (!response.ok) throw Error()
    const { data } = await response.json()
    if (!active() || actor !== workspace.actorId) return
    if (
      Object.values(facts).some((f) => {
        const a = d.value.answers[f.id]
        return a.version !== f.version || answerText(a) !== f.value || a.unknown !== f.unknown
      })
    )
      throw Error()
    suggestions.value = data.hypotheses.filter(
      (h: { id: string; value: string; version: number }) =>
        facts[h.id]?.value === h.value && facts[h.id].version === h.version,
    )
    trail.value.push(current)
    const next = guideQuestions.findIndex((q) => q.id === data.next)
    jump(finish || next < 0 ? guideQuestions.length : next)
  } catch {
    if (active()) guideError.value = true
  } finally {
    if (active()) loadingGuide.value = false
  }
}
const hypotheses = computed(() =>
  workspace.mode === 'api'
    ? suggestions.value
    : ['problem', 'impact', 'process']
        .map((id) => facts.value.find((q) => q.id === id))
        .filter((q) => !!q),
)
watch(
  () => d.value.index,
  () => (help.value = false),
)
function restart() {
  if (!window.confirm('Удалить ответы интервью?')) return
  for (const a of Object.values(d.value.answers)) {
    a.text = ''
    a.choices = []
    a.unknown = false
    a.version++
  }
  d.value.index = 0
  void sync(true)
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
  <p v-if="loadingGuide">Выбираем следующий вопрос…</p>
  <p v-else-if="guideError" role="alert">
    Проверьте вход и соединение.
    <button @click="advance(lastFinish, lastIndex)">Повторить</button>
  </p>
  <section v-show="!loadingGuide && !guideError" class="panel stage">
    <div class="row">
      <button class="text-link" @click="open = !open">
        {{ open ? 'Пауза' : d.index ? 'Продолжить интервью' : 'Помоги найти задачу' }}</button
      ><small>{{
        live ? 'Ответы сохраняются на сервере при переходе' : 'Ответы сохраняются в браузере'
      }}</small>
    </div>
    <p v-if="saving">Синхронизация…</p>
    <p v-if="message" role="alert">{{ message }} <button @click="retry()">Повторить</button></p>
    <button v-if="open && !saving && !message && facts.length" class="text-link" @click="restart">
      Начать заново
    </button>
    <p v-if="error" role="alert">Не удалось сохранить ответы.</p>
    <template v-if="open && !message && !saving">
      <template v-if="question">
        <small>Вопрос {{ d.index + 1 }} из {{ questions.length }}</small>
        <h2>
          {{
            question.id === 'problem' && /вручную/i.test(d.answers.process.text)
              ? 'На что уходит больше всего времени и когда произошла последняя ошибка?'
              : question.title
          }}
        </h2>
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
          <button
            class="button primary"
            :disabled="!answerText(answer)"
            @click="sync(true, d.index + 1)"
          >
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
                sync(true, d.index + 1)
              }
            "
          >
            Не знаю
          </button>
          <button class="text-link" @click="sync(true, questions.length)">Завершить сейчас</button>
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
                : q.id === 'people'
                  ? 'Упростить работу участников'
                  : q.id === 'frequency'
                    ? 'Сократить частоту ошибок'
                    : 'Решить проблему'
          }}
          · «{{ q.value }}»
        </button>
        <p>Перенесутся известные ответы. Проверьте их перед подтверждением.</p>
      </template>
      <button v-if="d.index" class="text-link" @click="sync(true, d.index - 1)">Назад</button>
    </template>
  </section>
</template>
