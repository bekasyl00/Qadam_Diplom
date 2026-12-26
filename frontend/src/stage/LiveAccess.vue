<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { loadSession, session, logout } from '../services/session'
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
      <h3>Активные устройства</h3>
      <ul><li v-for="(device, i) in session.devices" :key="i">{{ device }}</li></ul>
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
