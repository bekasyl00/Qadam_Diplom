<script setup lang="ts">
import { ref, computed } from 'vue'
import { useRoute } from 'vue-router'
import { localDraft } from './local'
import {
  type Project,
  type Side,
  sides,
  validList,
  validMarks,
  progress,
  criterion,
  score,
  closable,
  keys,
  labels,
  weights,
} from './project'
import { useWorkspace } from '../stores/workspace'
import CheckItem from './CheckItem.vue'
import Changes from './Changes.vue'
import Reputation from './Reputation.vue'
import Portfolio from './Portfolio.vue'
const props = defineProps<{ id: string; seed: Project }>()
const { state: p, error } = localDraft('project.' + props.id, props.seed)
const side = ref<Side>(props.id !== 'example' && useWorkspace().isTeam ? 'team' : 'business')
const tabs = {
  checks: 'Приёмка',
  changes: 'Изменения',
  quality: 'Баллы',
  reviews: 'Отзывы',
  portfolio: 'Портфолио',
}
const tab = ref<keyof typeof tabs>(useRoute().query.tab === 'portfolio' ? 'portfolio' : 'checks')
const agreed = computed(() => p.value.agreed.length === 2)
function approve() {
  if (validList(p.value.criteria) && !p.value.agreed.includes(side.value))
    p.value.agreed.push(side.value)
}
function finish() {
  if (closable(p.value) && validMarks(p.value) && side.value === 'business')
    p.value.closed = Date.now()
}
</script>
<template>
  <section class="stage">
    <div class="row">
      <span class="eyebrow">{{ p.closed ? 'Закрыт' : 'Версия ' + p.version }}</span>
      <h2>{{ p.title }}</h2>
    </div>
    <div class="row note">
      <label
        >Демо · действовать как<select v-model="side" :disabled="id !== 'example'">
          <option v-for="(name, key) in sides" :key="key" :value="key">{{ name }}</option>
        </select></label
      >
      <small
        >{{
          id === 'example' ? 'Переключайте стороны для проверки.' : 'Сторона определяется профилем.'
        }}
        Данные только в этом браузере.</small
      >
    </div>
    <p v-if="error" role="alert">Не удалось сохранить изменения в браузере.</p>
    <div class="tiles" aria-live="polite">
      <div class="panel">
        Полнота описания<b class="metric">{{ p.readiness }} / 100</b>
      </div>
      <div class="panel">
        Принятые этапы<b class="metric">{{ progress(p) }}%</b
        ><progress :value="progress(p)" max="100" />
      </div>
      <div class="panel">
        Результат<b class="metric">{{ p.closed ? score(p) + ' / 100' : 'После приёмки' }}</b>
      </div>
    </div>
    <nav class="row tabs" aria-label="Раздел проекта">
      <button
        v-for="(name, key) in tabs"
        :key="key"
        :aria-pressed="tab === key"
        :class="{ active: tab === key }"
        @click="tab = key"
      >
        {{ name }}
      </button>
    </nav>
    <template v-if="tab === 'checks'">
      <p>{{ p.scope }} · Срок — {{ p.deadline }}</p>
      <template v-if="!agreed">
        <p>
          Заполните проверки и распределите 100 баллов. Изменение списка отменяет согласование. Веса
          оценки результата доступны в разделе «Баллы».
        </p>
        <div v-for="(c, i) in p.criteria" :key="c.id" class="panel stage" @input="p.agreed = []">
          <div class="row">
            <h3>Проверка {{ i + 1 }}</h3>
            <button
              class="text-link"
              @click="
                () => {
                  p.criteria.splice(i, 1)
                  p.agreed = []
                }
              "
            >
              Удалить
            </button>
          </div>
          <div class="tiles">
            <label>Условие<input v-model="c.condition" /></label
            ><label>Действие<input v-model="c.action" /></label
            ><label>Ожидаемый результат<input v-model="c.result" /></label>
          </div>
          <div class="row">
            <label>Вес<input type="number" min="1" max="100" v-model.number="c.weight" /></label
            ><label class="pick"><input type="checkbox" v-model="c.required" />Обязательно</label>
          </div>
        </div>
        <div class="row">
          <button
            class="button secondary"
            @click="
              () => {
                p.criteria.push(criterion())
                p.agreed = []
              }
            "
          >
            Добавить проверку
          </button>
          <button
            class="button primary"
            :disabled="!validList(p.criteria) || p.agreed.includes(side)"
            @click="approve"
          >
            Согласовать список
          </button>
          <span
            >{{ p.criteria.reduce((s, c) => s + Number(c.weight), 0) }} / 100 · Согласовали
            {{ p.agreed.map((s) => sides[s]).join(', ') || '0 из 2' }}</span
          >
        </div>
      </template>
      <template v-else>
        <p>
          Команда сдаёт каждый пункт отдельно. Заказчик проверяет результат и закрывает проект в
          разделе «Баллы».
        </p>
        <CheckItem
          v-for="c in p.criteria"
          :key="c.id"
          :item="c"
          :side="side"
          :closed="!!p.closed"
        /> </template
    ></template>
    <Changes v-if="tab === 'changes'" :project="p" :side="side" />
    <template v-if="tab === 'quality'">
      <div class="stage panel">
        <h2>Качество результата · v1</h2>
        <p>
          Доля выполнения умножается на вес. Сумма округляется один раз. Награда команды учитывается
          отдельно.
        </p>
        <div class="tiles" v-for="k in keys" :key="k">
          <label
            >{{ labels[k] }} · {{ weights[k] }} баллов<select
              v-model="p.marks[k]"
              :disabled="side !== 'business' || !agreed || !!p.closed"
            >
              <option v-for="n in [0, 0.5, 1]" :key="n" :value="n">
                {{ n * 100 }}% · {{ weights[k] * n }} баллов
              </option>
            </select></label
          >
          <label
            >Обоснование<input
              v-model="p.notes[k]"
              :disabled="side !== 'business' || !agreed || !!p.closed"
          /></label>
        </div>
        <template v-if="!p.closed"
          ><p v-if="!closable(p)">
            Согласуйте список, примите хотя бы один этап и все обязательные пункты, завершите
            открытые проверки и запросы изменений.
          </p>
          <p v-else-if="!validMarks(p)">Заказчику нужно обосновать каждую оценку.</p>
          <button v-else-if="side === 'business'" class="button primary" @click="finish">
            Подтвердить {{ score(p) }} / 100 и закрыть проект
          </button></template
        >
      </div></template
    >
    <Reputation v-if="tab === 'reviews'" :project="p" :side="side" :key="side" />
    <Portfolio v-if="tab === 'portfolio'" :project="p" :side="side" :id="id" />
  </section>
</template>
