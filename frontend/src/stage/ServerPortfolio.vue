<script setup lang="ts">
import { sessionFetch } from '../services/session'
import { ref, onMounted } from 'vue'
import { useWorkspace } from '../stores/workspace'
import { actorHeaders } from '../services/api-contract'
import type { publicEntry } from './project'

type Row = {
  project: string
  student: string
  id: string
  role: 'student' | 'lead' | 'customer'
  material: NonNullable<ReturnType<typeof publicEntry>>
  revision: number
  approved: boolean
  published: boolean
  publicLinks: string[]
}
const props = defineProps<{ id: string }>()
const store = useWorkspace()
const rows = ref<Row[]>([])
const busy = ref(false)
const error = ref('')
async function request(row?: Row, action?: string) {
  busy.value = true
  error.value = ''
  try {
    const base = (import.meta.env.VITE_API_BASE_URL || '/api').replace(/\/$/, '')
    const response = await sessionFetch(
      base + '/portfolio/' + encodeURIComponent(row?.project || props.id),
      {
        method: row ? 'POST' : 'GET',
        headers: { ...actorHeaders(store.actorId), 'Content-Type': 'application/json' },
        body: row
          ? JSON.stringify({
              id: row.id,
              revision: row.revision,
              action,
              work: row.material.work,
              url: row.material.url,
            })
          : undefined,
        signal: AbortSignal.timeout(15000),
      },
    )
    if (!response.ok) {
      error.value =
        response.status === 409
          ? 'Запись изменена. Обновите список.'
          : response.status === 503
            ? 'Сервис портфолио временно недоступен.'
            : 'Проверьте права и соединение.'
      return
    }
    const { data } = await response.json()
    if (row) Object.assign(row, data)
    else rows.value = data || []
  } catch {
    error.value = 'Не удалось связаться с сервером.'
  } finally {
    busy.value = false
  }
}
onMounted(() => request())
</script>
<template>
  <p v-if="busy">Загрузка…</p>
  <p v-else-if="error" role="alert">{{ error }}</p>
  <p v-else-if="!rows.length">Пока нет принятых этапов.</p>
  <button type="button" :disabled="busy" @click="request()">Обновить список</button>
  <fieldset v-for="row in rows" :key="row.id" :disabled="busy" class="stage panel">
    <legend>{{ row.material.title }} · {{ row.material.stage }} · {{ row.material.date }}</legend>
    <p v-if="row.role !== 'student'">Участник · {{ row.student }}</p>
    <p>{{ row.material.role }} · {{ row.material.tech }}</p>
    <template v-if="row.role === 'student' && !row.published">
      <label>Личный вклад<textarea v-model.trim="row.material.work" maxlength="2000" /></label>
      <label
        >Открытый материал<select v-model="row.material.url">
          <option value="">Без ссылки</option>
          <option v-for="url in row.publicLinks" :key="url">{{ url }}</option>
        </select></label
      >
      <button @click="request(row, 'save')">Сохранить и передать на проверку</button>
    </template>
    <template v-else>
      <p>{{ row.material.work }} · {{ row.material.url }}</p>
      <button
        v-if="row.role === 'lead' && row.material.work && !row.approved"
        @click="request(row, 'approve')"
      >
        Подтвердить вклад
      </button>
      <button
        v-if="row.role === 'customer' && row.approved"
        @click="request(row, row.published ? 'revoke' : 'publish')"
      >
        {{ row.published ? 'Отозвать разрешение' : 'Разрешить публикацию этих данных' }}
      </button>
    </template>
    <RouterLink v-if="row.published" :to="'/portfolio/' + encodeURIComponent(row.id)"
      >Открыть публикацию</RouterLink
    >
  </fieldset>
</template>
