<script setup lang="ts">
import ServerPortfolio from './ServerPortfolio.vue'
import { ref, provide, onMounted, computed } from 'vue'
import {
  type Project,
  type Side,
  criterion,
  validList,
  example,
  sides,
  labels,
  keys,
  weights,
  score,
  closable,
} from './project'
import CheckItem from './CheckItem.vue'
import Changes from './Changes.vue'
import Reputation from './Reputation.vue'

type Remote = Project & {
  readOnly: boolean
  hasChanges: boolean
  hasReviews: boolean
  hasQuality: boolean
  revision: number
  side: Side
  progress: number
  result: number | null
  fields: Record<string, { value: string }>
}
const props = defineProps<{ id: string }>()
const project = ref<Remote>()
const pending = ref(false)
const error = ref('')
const initial = ref('')
function definitions(p: Remote) {
  return p.criteria.map(({ id, action, condition, result, required, weight }) => ({
    id,
    action,
    condition,
    result,
    required,
    weight,
  }))
}
const changed = computed(
  () => project.value && JSON.stringify(definitions(project.value)) !== initial.value,
)
async function request(body?: object) {
  if (pending.value) return
  pending.value = true
  error.value = ''
  try {
    const signal = AbortSignal.timeout(20000)
    const auth = await fetch('/api/auth/session', { cache: 'no-store', signal })
    if (auth.status === 401) return location.replace('/login')
    if (!auth.ok) throw Error('Не удалось проверить сеанс')
    const { data } = await auth.json()
    const res = await fetch('/api/delivery/' + encodeURIComponent(props.id), {
      cache: 'no-store',
      signal,
      method: body ? 'POST' : 'GET',
      headers: { 'Content-Type': 'application/json', 'X-CSRF-Token': data.csrf },
      body: body ? JSON.stringify({ ...body, revision: project.value?.revision }) : undefined,
    })
    if (res.status === 401) return location.replace('/login')
    if (res.status === 403) {
      project.value = undefined
      throw Error('Доступ к проекту закрыт')
    }
    if (res.status === 409) throw Error('Данные изменились. Загрузите новую версию.')
    if (!res.ok) throw Error('Не удалось выполнить действие. Проверьте данные и обновите проект.')
    const p: Remote = (await res.json()).data
    initial.value = JSON.stringify(definitions(p))
    if (!p.criteria.length) {
      const f = p.fields
      p.criteria = [
        criterion(100, f.successMetric?.value, f.acceptanceMethod?.value, f.successTarget?.value),
      ]
    }
    const defaults = example()
    p.marks ??= defaults.marks
    p.notes ??= defaults.notes
    project.value = p
  } catch (e) {
    error.value = e instanceof Error ? e.message : 'Ошибка сети'
  } finally {
    pending.value = false
  }
}
provide('deliveryCommand', request)
onMounted(() => request())
</script>
<template>
  <p v-if="error" role="alert">{{ error }}</p>
  <button class="text-link" :disabled="pending" @click="request()">
    {{ pending ? 'Загрузка…' : 'Обновить проект' }}
  </button>
  <fieldset
    class="stage"
    v-if="project"
    :key="project.revision"
    :disabled="pending || project.readOnly"
  >
    <h2>{{ project.title }} · {{ sides[project.side] }}</h2>
    <p>
      Полнота {{ project.readiness }}/100 · Прогресс {{ project.progress }}% · Результат
      {{ project.result ?? 'После приёмки' }}
    </p>
    <template v-if="project.agreed.length < 2">
      <h3>Критерии · согласовано {{ project.agreed.length }}/2</h3>
      <article class="panel stage" v-for="(item, i) in project.criteria" :key="item.id">
        <label>Условие<input v-model.trim="item.condition" /></label>
        <label>Действие<input v-model.trim="item.action" /></label>
        <label>Результат<input v-model.trim="item.result" /></label>
        <label>Вес<input type="number" min="1" max="100" v-model.number="item.weight" /></label>
        <label><input type="checkbox" v-model="item.required" />Обязательно</label>
        <button @click="project.criteria.splice(i, 1)">Удалить</button>
      </article>
      <button @click="project.criteria.push(criterion())">Добавить проверку</button>
      <button
        v-if="changed"
        :disabled="!validList(project.criteria)"
        @click="request({ action: 'criteria', criteria: definitions(project) })"
      >
        Сохранить новую версию и сбросить согласования
      </button>
      <button
        v-else
        :disabled="project.agreed.includes(project.side)"
        @click="request({ action: 'agree' })"
      >
        Согласовать список
      </button>
      <p>
        Веса оценки · <span v-for="k in keys" :key="k">{{ labels[k] }} {{ weights[k] }} · </span>
      </p>
    </template>
    <template v-else>
      <CheckItem
        v-for="item in project.criteria"
        :key="item.id"
        :item="item"
        :side="project.side"
        :closed="!!project.closed"
      />
      <Changes v-if="project.hasChanges" :project="project" :side="project.side" />
      <section
        class="panel stage"
        v-if="
          project.hasQuality &&
          (project.closed || (project.side === 'business' && closable(project)))
        "
      >
        <h3>Оценка результата</h3>
        <div v-for="k in keys" :key="k">
          <label
            >{{ labels[k] }} · {{ weights[k] }}
            <select v-model="project.marks[k]" :disabled="!!project.closed">
              <option v-for="n in [0, 0.5, 1]" :key="n" :value="n">{{ n * 100 }}%</option>
            </select>
          </label>
          <label
            >Обоснование<input v-model.trim="project.notes[k]" :disabled="!!project.closed"
          /></label>
        </div>
        <button
          v-if="!project.closed"
          :disabled="Object.values(project.notes).some((v) => !v.trim())"
          @click="request({ action: 'close', marks: project.marks, notes: project.notes })"
        >
          Закрыть проект · прогноз {{ score(project) }}/100
        </button>
      </section>
      <Reputation v-if="project.hasReviews" :project="project" :side="project.side" />
    </template>
  </fieldset>
  <section v-if="project && !project.readOnly" class="stage panel">
    <h3>Портфолио</h3>
    <ServerPortfolio :key="project.revision" :id="props.id" />
  </section>
</template>
