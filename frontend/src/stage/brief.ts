import type { FieldKey, Fields } from '../domain/types'
export interface Question {
  id: string
  field: FieldKey
  title: string
  hint: string
  multi: boolean
  options: string[]
}
export interface Answer {
  choices: string[]
  text: string
  unknown: boolean
  version: number
}
export const questions: Question[] = [
  {
    id: 'process',
    field: 'context',
    title: 'Где сейчас принимаете заказы?',
    hint: 'Укажите все каналы, включая офлайн.',
    multi: true,
    options: ['WhatsApp', 'Instagram', 'Сайт'],
  },
  {
    id: 'people',
    field: 'users',
    title: 'Кто работает с заказами?',
    hint: 'Кто будет пользоваться результатом каждый день?',
    multi: true,
    options: ['Менеджер', 'Бариста', 'Владелец'],
  },
  {
    id: 'problem',
    field: 'need',
    title: 'На каком шаге возникают ошибки?',
    hint: 'Опишите наблюдаемую проблему.',
    multi: false,
    options: ['Заказы теряются', 'Данные дублируются', 'Закупки приходится считать вручную'],
  },
  {
    id: 'frequency',
    field: 'usageScenario',
    title: 'Как часто это происходит?',
    hint: 'Можно привести пример за последнюю неделю.',
    multi: false,
    options: ['Ежедневно', 'Еженедельно', 'Реже'],
  },
  {
    id: 'impact',
    field: 'need',
    title: 'К чему приводит ошибка?',
    hint: 'Сумму потерь указывать необязательно.',
    multi: true,
    options: ['Задержки', 'Лишние закупки', 'Жалобы клиентов'],
  },
  {
    id: 'date',
    field: 'deadline',
    title: 'Есть ли согласованный срок?',
    hint: 'Если даты нет, выберите «Не знаю».',
    multi: false,
    options: [],
  },
]
export function answerText(a: Answer) {
  return a.unknown ? '' : [...a.choices, a.text.trim()].filter(Boolean).join(', ')
}
export function conflicts(f: Fields) {
  const result: { keys: FieldKey[]; question: string }[] = []
  const date = (s: string | null) => s?.match(/\b\d{4}-\d{2}-\d{2}\b/)?.[0]
  const due = date(f.deadline.value),
    start = date(f.constraints.value)
  if (due && start && /не ранее|старт|начало/i.test(f.constraints.value!) && start > due)
    result.push({
      keys: ['deadline', 'constraints'],
      question: 'Старт позже срока сдачи. Какую дату изменить?',
    })
  if (
    /без доступа|нет доступа|запрещ/i.test(f.dataAccess.value || '') &&
    /доступ к|из базы/i.test(f.dataSource.value || '')
  )
    result.push({
      keys: ['dataSource', 'dataAccess'],
      question: 'Доступ ограничен. Как команда получит данные?',
    })
  if (/минут/i.test(f.successMetric.value || '') && /%/.test(f.successTarget.value || ''))
    result.push({
      keys: ['successMetric', 'successTarget'],
      question: 'Время или процент? Согласуйте единицы измерения.',
    })
  const limits = f.constraints.value || ''
  const need = f.need.value || ''
  if (
    /автономн|без интернета/i.test(limits) &&
    !/не (?:нужна |требуется )?автономн/i.test(limits) &&
    /мгновенн\S* синхронизац/i.test(need) &&
    !/не (?:нужна |требуется )?мгновенн|синхронизация не нужна/i.test(need)
  )
    result.push({
      keys: ['constraints', 'need'],
      question:
        'Без связи нельзя синхронизировать города сразу. Подойдёт обновление при восстановлении связи?',
    })
  return result
}
export function invalidate(fields: Fields, id: string) {
  for (const field of Object.values(fields))
    if (field.source?.id === id) {
      field.source = null
      field.value = null
      field.confirmed = false
    }
}
