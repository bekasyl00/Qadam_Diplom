<script setup lang="ts">
import ServerPortfolio from './ServerPortfolio.vue'
import { useWorkspace } from '../stores/workspace'
import { computed } from 'vue'
import { type Side, type Project, accepted, newEntry, last, publicEntry } from './project'
import { safeUrl } from '../domain/scoring'
import { localDraft } from './local'
const props = defineProps<{ project: Project; side: Side; id: string }>()
const store = useWorkspace()
const server = computed(() => store.mode === 'api' && props.id !== 'example')
const stages = computed(() => props.project.criteria.filter(accepted))
const { state: published, error } = localDraft<Record<number, ReturnType<typeof publicEntry>>>(
  'public.' + props.id,
  {},
)
function publish(i: number, allowed: boolean) {
  const e = props.project.entries[i]
  e.published = allowed
  published.value[i] = publicEntry(props.project, e)
}
</script>
<template>
  <ServerPortfolio v-if="server" :id="id" :key="id + store.actorId" />
  <p v-else-if="!stages.length">
    Запись можно создать после приёмки этапа. Откройте раздел «Приёмка».
  </p>
  <template v-else>
    <p>
      Публичный пример доступен в этом браузере. Укажите только открытые материалы. Заказчик
      согласует название, этап, дату и все поля ниже.
    </p>
    <p role="alert" v-if="error">Не удалось обновить публичную копию.</p>
    <article v-for="(e, i) in project.entries" :key="i" class="stage panel">
      <h3>{{ project.title }} · Участник {{ i + 1 }}</h3>
      <fieldset
        :disabled="side !== 'team' || e.approved"
        class="stage"
        style="border: none; padding: 0; margin: 0"
      >
        <label
          >Принятый этап<select v-model="e.stage">
            <option value="">Выберите этап</option>
            <option v-for="c in stages" :key="c.id" :value="c.id">
              {{ c.result }} · {{ last(c)?.checked }}
            </option>
          </select></label
        >
        <div class="tiles">
          <label>Роль<input v-model.trim="e.role" /></label
          ><label>Технологии<input v-model.trim="e.tech" /></label>
        </div>
        <label>Личный вклад<textarea v-model.trim="e.work" /></label>
        <label
          >Публичная ссылка на результат<input
            type="url"
            v-model.trim="e.url"
            placeholder="https://example.org/demo"
        /></label>
      </fieldset>
      <p v-if="e.approved">Вклад подтверждён руководителем команды</p>
      <button
        v-if="side === 'team' && !e.approved"
        class="button primary"
        :disabled="!e.role || !e.tech || !e.work || !e.stage || !safeUrl(e.url)"
        @click="e.approved = true"
      >
        Подтвердить как руководитель
      </button>
      <button
        v-if="side === 'team' && e.approved && !e.published"
        class="text-link"
        @click="e.approved = false"
      >
        Вернуть на редактирование
      </button>
      <button
        v-if="side === 'business' && e.approved"
        class="button secondary"
        @click="publish(i, !e.published)"
      >
        {{ e.published ? 'Отозвать разрешение' : 'Разрешить публикацию' }}
      </button>
      <RouterLink
        v-if="e.published"
        class="text-link"
        target="_blank"
        :to="'/portfolio/' + encodeURIComponent(id) + '?entry=' + i"
        >Открыть публичную страницу</RouterLink
      >
    </article>
    <button v-if="side === 'team'" class="text-link" @click="project.entries.push(newEntry(''))">
      Добавить участника
    </button>
  </template>
</template>
