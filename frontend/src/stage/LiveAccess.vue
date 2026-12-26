<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { loadSession, session, logout, sessionFetch } from '../services/session'
const offerId = ref('')
const target = ref('')
const role = ref('manager')
const result = ref('')
async function invite(action: string) {
  result.value = ''
  const response = await sessionFetch('/api/auth/invitations', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({
      action,
      offerId: offerId.value,
      target: target.value,
      role: role.value,
    }),
  })
  if (!response.ok) {
    result.value = 'Проверьте права, идентификаторы и срок приглашения.'
    return
  }
  result.value =
    action === 'accept'
      ? 'Приглашение принято'
      : action === 'invite'
        ? 'Приглашение создано'
        : 'Доступ отозван'
}
const pending = ref(false)
const error = ref('')
async function run(action: () => Promise<unknown>) {
  pending.value = true
  error.value = ''
  try {
    await action()
  } catch {
    error.value = 'Сервис недоступен. Повторите попытку.'
  } finally {
    pending.value = false
  }
}
onMounted(() => run(loadSession))
</script>
<template>
  <section class="stage panel">
    <h2>Доступ к Qadam</h2>
    <p v-if="pending" role="status">Загрузка…</p>
    <template v-else-if="error">
      <p role="alert">{{ error }}</p>
      <button @click="run(loadSession)">Повторить</button>
    </template>
    <template v-else-if="session">
      <p>{{ session.name || 'Ожидайте назначения роли' }}</p>
      <details>
        <summary>Доступ к одному проекту</summary>
        <p>Мой ID · {{ session.accountId }}</p>
        <label>ID принятой заявки<input v-model.trim="offerId" /></label>
        <button :disabled="!offerId" @click="run(() => invite('accept'))">
          Принять приглашение
        </button>
        <RouterLink v-if="offerId" :to="'/delivery/' + encodeURIComponent(offerId)"
          >Открыть проект</RouterLink
        >
        <template v-if="session.role === 'business'">
          <label>ID участника<input v-model.trim="target" /></label>
          <label
            >Роль<select v-model="role">
              <option value="manager">Менеджер</option>
              <option value="teacher">Преподаватель · только чтение</option>
            </select></label
          >
          <button :disabled="!offerId || !target" @click="run(() => invite('invite'))">
            Пригласить
          </button>
          <button :disabled="!offerId || !target" @click="run(() => invite('revoke'))">
            Отозвать доступ
          </button>
        </template>
      </details>
      <p role="status">{{ result }}</p>
      <h3>Активные устройства</h3>
      <ul>
        <li v-for="(device, i) in session.devices" :key="i">{{ device }}</li>
      </ul>
      <RouterLink v-if="session.role" to="/profile">В кабинет</RouterLink>
      <button class="button secondary" @click="run(logout)">Выйти на всех устройствах</button>
    </template>
    <template v-else>
      <a class="button primary" href="/api/auth/login">Войти через Keycloak</a>
      <a href="/api/auth/register">Регистрация</a>
      <p>Для восстановления доступа выберите «Забыли пароль?» на странице входа.</p>
    </template>
  </section>
</template>
