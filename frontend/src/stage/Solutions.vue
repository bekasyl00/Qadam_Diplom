<script setup lang="ts">
import { sessionFetch } from '../services/session'
import { computed, ref, watch } from 'vue'
import { actorHeaders } from '../services/api-contract'
import { useWorkspace } from '../stores/workspace'
import type { Fields } from '../domain/types'
const props = defineProps<{ fields: Fields }>()
const emit = defineEmits<{ apply: [result: string, format: string] }>()
const examples = [
  {
    name: 'Панель',
    result: 'Панель заказов с фильтрами',
    format: 'Веб-приложение',
    data: 'История заказов',
    limit: 'Нужен браузер',
    risk: 'Задержка обновления',
    test: 'Сверить итог за день',
  },
  {
    name: 'Таблица',
    result: 'Список закупок по заказам',
    format: 'CSV',
    data: 'Выгрузка заказов',
    limit: 'Ручной импорт',
    risk: 'Разные форматы строк',
    test: 'Открыть CSV и сверить позиции',
  },
]
const selected = ref<string[]>([])
const store = useWorkspace()
const options = ref(store.mode === 'demo' ? examples : [])
const pending = ref(false)
const error = ref('')
const facts = computed(() =>
  Object.fromEntries(
    (['context', 'need', 'users', 'constraints', 'usageScenario'] as const)
      .map((k) => [k, props.fields[k].value?.trim() || ''])
      .filter((pair) => pair[1]),
  ),
)
let sequence = 0
watch([() => JSON.stringify(facts.value), () => store.actorId], () => {
  sequence++
  pending.value = false
  selected.value = []
  if (store.mode === 'api') options.value = []
})
async function compare() {
  const current = ++sequence
  pending.value = true
  error.value = ''
  selected.value = []
  options.value = []
  try {
    const base = (import.meta.env.VITE_API_BASE_URL || '/api').replace(/\/$/, '')
    const response = await sessionFetch(base + '/ai/solutions', {
      method: 'POST',
      headers: { ...actorHeaders(store.actorId), 'Content-Type': 'application/json' },
      body: JSON.stringify(facts.value),
      signal: AbortSignal.timeout(20000),
    })
    if (!response.ok)
      throw Error(
        [401, 403].includes(response.status)
          ? 'Войдите как заказчик.'
          : 'Сервис недоступен. Повторите запрос.',
      )
    const body = await response.json()
    if (current === sequence) options.value = body.data
  } catch (e) {
    if (current === sequence) error.value = e instanceof Error ? e.message : 'Ошибка сети'
  } finally {
    if (current === sequence) pending.value = false
  }
}
const chosen = computed(() => options.value.filter((o) => selected.value.includes(o.name)))
const result = computed(() => chosen.value.map((o) => o.result).join(' + '))
const format = computed(() => chosen.value.map((o) => o.format).join(' + '))
const ask = ref(false)
</script>
<template>
  <details class="stage panel">
    <summary>Сравнить варианты решения</summary>
    <div class="stage">
      <p>Срок и стоимость требуют оценки команды.</p>
      <template v-if="store.mode === 'api'">
        <p v-if="!facts.need">Укажите проблему для сравнения.</p>
        <p v-for="(value, key) in facts" :key="key">{{ key }} · {{ value }}</p>
        <button
          type="button"
          class="button secondary"
          :disabled="pending || !facts.need"
          @click="compare"
        >
          {{ pending ? 'Сравниваем…' : 'Подтвердить эти данные и сравнить с помощью ИИ' }}
        </button>
        <p v-if="error" role="alert">{{ error }}</p>
      </template>
      <div class="tiles">
        <div class="stage note" v-for="o in options" :key="o.name">
          <label class="pick"
            ><input type="checkbox" v-model="selected" :value="o.name" />{{ o.name }}</label
          >
          <strong>{{ o.result }} · {{ o.format }}</strong>
          <p>Данные — {{ o.data }}</p>
          <p>Ограничение — {{ o.limit }}</p>
          <p>Риск — {{ o.risk }}</p>
          <p>Приёмка — {{ o.test }}</p>
        </div>
      </div>
      <template v-if="chosen.length">
        <p>Результат · {{ props.fields.deliverable.value || 'пусто' }} → {{ result }}</p>
        <p>Формат · {{ fields.deliveryFormat.value || 'пусто' }} → {{ format }}</p>
        <div class="row">
          <button class="button primary" @click="emit('apply', result, format)">
            {{ chosen.length > 1 ? 'Объединить' : 'Применить' }}
          </button>
          <button class="text-link" @click="ask = !ask">Уточнить у команды</button>
        </div>
        <label v-if="ask"
          >Текст для отправки команде<textarea
            readonly
            :value="
              'Оцените сроки, стоимость и ограничения для варианта «' +
              result +
              '» в формате ' +
              format +
              '.'
            "
          />
        </label>
      </template>
    </div>
  </details>
</template>
