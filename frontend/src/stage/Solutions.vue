<script setup lang="ts">
import { computed, ref } from 'vue'
import type { Fields } from '../domain/types'
const props = defineProps<{ fields: Fields }>()
const emit = defineEmits<{ apply: [result: string, format: string] }>()
const options = [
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
const chosen = computed(() => options.filter((o) => selected.value.includes(o.name)))
const result = computed(() => chosen.value.map((o) => o.result).join(' + '))
const format = computed(() => chosen.value.map((o) => o.format).join(' + '))
const ask = ref(false)
</script>
<template>
  <details class="stage panel">
    <summary>Сравнить варианты решения</summary>
    <div class="stage">
      <p>Примеры для заказов. Срок и стоимость требуют оценки команды.</p>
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
