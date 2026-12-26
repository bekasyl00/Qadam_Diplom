<script setup lang="ts">
import { secure } from '../services/session'
import LiveAccess from './LiveAccess.vue'
import { ref, computed } from 'vue'
import { useRoute } from 'vue-router'
import { localDraft } from './local'
type Step = 'login' | 'register' | 'verify' | 'recover' | 'reset' | 'mfa'
const step = ref<Step>(useRoute().path === '/register' ? 'register' : 'login')
const titles = {
  login: 'Вход',
  register: 'Регистрация',
  verify: 'Подтверждение почты',
  recover: 'Восстановление доступа',
  reset: 'Новый пароль',
  mfa: 'Второй фактор',
}
const role = ref('Команда')
const email = ref('')
const message = ref('')
const { state: sessions, error } = localDraft('devices', [] as string[])
const codeStep = computed(() => ['mfa', 'verify', 'reset'].includes(step.value))
function go(next: Step) {
  step.value = next
  message.value = ''
}
function revoke(index: number) {
  if (index) {
    sessions.value.splice(index, 1)
    return
  }
  sessions.value = []
  go('login')
}
function submit(e: Event) {
  const form = e.target as HTMLFormElement
  const data = new FormData(form)
  if (codeStep.value && data.get('code') !== '123456') {
    message.value = 'Проверьте шестизначный код.'
    return
  }
  if (data.has('repeat') && data.get('repeat') !== data.get('password')) {
    message.value = 'Пароли не совпадают.'
    return
  }
  form.reset()
  if (step.value === 'recover') return go('reset')
  if (step.value === 'reset') {
    go('login')
    message.value = 'Пароль изменён в примере. Повторите вход.'
    return
  }
  if (step.value === 'register') return go('verify')
  if (step.value === 'login' && role.value === 'Администратор') return go('mfa')
  sessions.value = ['Этот браузер', 'Телефон · вчера']
  message.value = ''
}
</script>
<template>
  <LiveAccess v-if="secure" />
  <section v-else class="stage panel" style="max-width: 620px; margin: auto">
    <p class="note">
      Демонстрация входа. Используйте вымышленные данные. Почта не отправляется, права в Qadam не
      меняются.
    </p>
    <p v-if="error" role="alert">Хранилище браузера недоступно.</p>
    <template v-if="sessions.length">
      <h2>Активные устройства</h2>
      <p>Подтверждение компании оформляется отдельно.</p>
      <div class="row" v-for="(item, i) in sessions" :key="item">
        {{ item }}
        <button class="text-link" @click="revoke(i)">
          {{ i ? 'Завершить сеанс' : 'Выйти' }}
        </button>
      </div>
      <button
        class="button secondary"
        @click="
          () => {
            sessions = []
            go('login')
          }
        "
      >
        Выйти на всех устройствах
      </button>
    </template>
    <form v-else class="stage" :key="step" autocomplete="off" @submit.prevent="submit">
      <h2>{{ titles[step] }}</h2>
      <label v-if="!codeStep"
        >Почта<input
          v-model.trim="email"
          type="email"
          required
          maxlength="254"
          placeholder="user@example.org"
      /></label>
      <label v-if="['register', 'login'].includes(step)"
        >Роль в примере<select v-model="role">
          <option>Команда</option>
          <option>Бизнес</option>
          <option v-if="step === 'login'">Администратор</option>
        </select></label
      >
      <label v-if="codeStep"
        >Демонстрационный код · 123456<input
          name="code"
          inputmode="numeric"
          pattern="[0-9]{6}"
          required
      /></label>
      <label v-if="['login', 'register', 'reset'].includes(step)"
        >Тестовый пароль · от 12 символов<input
          type="password"
          autocomplete="new-password"
          name="password"
          required
          minlength="12"
          maxlength="128"
      /></label>
      <label v-if="['register', 'reset'].includes(step)"
        >Повторите пароль<input name="repeat" type="password" autocomplete="new-password" required
      /></label>
      <p role="status">{{ message }}</p>
      <button class="button primary">Продолжить</button>
      <div class="row">
        <button type="button" class="text-link" v-if="step !== 'login'" @click="go('login')">
          Войти
        </button>
        <template v-else
          ><button
            type="button"
            class="text-link"
            @click="
              () => {
                role = 'Команда'
                go('register')
              }
            "
          >
            Создать аккаунт</button
          ><button type="button" class="text-link" @click="go('recover')">
            Забыли пароль?
          </button></template
        >
      </div>
    </form>
  </section>
</template>
