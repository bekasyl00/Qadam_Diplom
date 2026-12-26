<script setup lang="ts">
import { computed, onUnmounted, ref, inject } from 'vue'
import { type Side, type Project, sides, visible, reviewEnd } from './project'
const props = defineProps<{ project: Project; side: Side }>()
const command = inject<(body: object) => void>('deliveryCommand')
function respond(r: { reply?: string; reported?: boolean }, report: boolean) {
  if (command)
    return command(report ? { action: 'report' } : { action: 'reply', reply: reply.value })
  if (report) r.reported = true
  else r.reply = reply.value
}
const now = ref(Date.now())
const timer = setInterval(() => (now.value = Date.now()), 1000)
onUnmounted(() => clearInterval(timer))
const rating = ref(5),
  text = ref(''),
  reply = ref('')
const shown = computed(() => visible(props.project, now.value))
function submit() {
  const p = props.project
  if (!p.closed || p.reviews[props.side] || Date.now() >= reviewEnd(p) || !text.value) return
  if (command) return command({ action: 'review', rating: rating.value, comment: text.value })
  p.reviews[props.side] = { rating: rating.value, text: text.value }
}
</script>
<template>
  <p v-if="!project.closed">
    Отзывов пока нет. Оценить сотрудничество можно после закрытия проекта.
  </p>
  <template v-else>
    <p>
      Отзывы откроются после ответа обеих сторон или
      {{ new Date(reviewEnd(project)).toLocaleString('ru') }}.
    </p>
    <form
      v-if="!project.reviews[side] && now < reviewEnd(project)"
      class="stage panel"
      @submit.prevent="submit"
    >
      <label
        >Оценка<select v-model="rating">
          <option v-for="n in 5" :key="n" :value="n">{{ n }}</option>
        </select></label
      >
      <label>Как прошла работа?<textarea required v-model.trim="text" /></label>
      <button class="button primary" :disabled="!text">Оставить отзыв</button>
    </form>
    <p v-else-if="!shown">Ваш отзыв сохранён.</p>
    <template v-if="shown">
      <template v-for="(r, author) in project.reviews" :key="author"
        ><article v-if="r" class="panel stage">
          <h3>{{ author === 'team' ? 'Заказчик' : 'Команда' }} · {{ r.rating }} / 5</h3>
          <small v-if="!command"
            >Среднее по этому проекту · 1 проект · оценил {{ sides[author] }}</small
          >
          <p>{{ r.text }}</p>
          <p v-if="r.reply">Ответ · {{ r.reply }}</p>
          <div v-if="side !== author" class="row">
            <template v-if="!r.reply"
              ><label>Ответ<input v-model.trim="reply" /></label
              ><button class="text-link" :disabled="!reply" @click="respond(r, false)">
                Ответить
              </button></template
            >
            <button class="text-link" :disabled="r.reported" @click="respond(r, true)">
              {{ r.reported ? 'Жалоба отмечена локально' : 'Пожаловаться' }}
            </button>
          </div>
        </article></template
      ></template
    >
  </template>
</template>
