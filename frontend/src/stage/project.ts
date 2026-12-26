import type { Snapshot } from '../domain/types'
export type Side = 'business' | 'team'
export const sides = { business: 'Заказчик', team: 'Команда' }
export const weights = {
  requirements: 35,
  works: 25,
  implementation: 15,
  time: 10,
  docs: 5,
  feedback: 10,
}
export const labels = {
  requirements: 'Требования',
  works: 'Работоспособность',
  implementation: 'Реализация',
  time: 'Сроки',
  docs: 'Документация',
  feedback: 'Отзыв заказчика',
}
export type Mark = keyof typeof weights
export type Verdict = 'Принято' | 'Частично' | 'Доработать'
export interface Attempt {
  evidence: string
  sent: string
  verdict?: Verdict
  reason?: string
  checked?: string
}
export interface Criterion {
  id: string
  condition: string
  action: string
  result: string
  required: boolean
  weight: number
  history: Attempt[]
}
export interface Review {
  rating: number
  text: string
  reply?: string
  reported?: boolean
}
export interface Change {
  version: number
  field: 'scope' | 'deadline'
  before: string
  after: string
  reason: string
  impact: string
  author: Side
  created: string
  decision?: 'Принято' | 'Отклонено' | 'Конфликт'
  by?: Side
  reply?: string
  date?: string
}
export interface Entry {
  stage: string
  role: string
  tech: string
  work: string
  url: string
  approved: boolean
  published: boolean
}
export interface Project {
  proposalId: string
  taskId: string
  members: Record<Side, string>
  title: string
  readiness: number
  scope: string
  deadline: string
  version: number
  criteria: Criterion[]
  agreed: Side[]
  changes: Change[]
  marks: Record<Mark, number>
  notes: Record<Mark, string>
  closed: number
  reviews: Partial<Record<Side, Review>>
  entries: Entry[]
}
export function criterion(weight = 0, condition = '', action = '', result = ''): Criterion {
  return { id: crypto.randomUUID(), condition, action, result, weight, required: true, history: [] }
}
export function example(snapshot?: Snapshot, tech = 'Vue, Go'): Project {
  const f = snapshot?.fields
  return {
    proposalId: 'example',
    taskId: 'example',
    members: { team: 'team-1', business: 'demo-business-1' },
    title: snapshot?.title ?? 'Кофейня · план закупок',
    readiness: snapshot?.total ?? 95,
    scope: f ? f.deliverable.value || 'Уточните результат' : 'Импорт заказов и экспорт закупок',
    deadline: f?.deadline.value || 'Не согласован',
    version: 1,
    criteria: f
      ? [
          criterion(
            100,
            f.successMetric.value || '',
            f.acceptanceMethod.value || '',
            f.successTarget.value || '',
          ),
        ]
      : [
          criterion(50, 'Тестовый CSV', 'Загрузить заказы', 'Все строки видны в списке'),
          criterion(50, 'Заказы загружены', 'Экспортировать закупки', 'CSV готов за 15 минут'),
        ],
    agreed: [],
    changes: [],
    marks: { requirements: 1, works: 1, implementation: 1, time: 1, docs: 1, feedback: 1 },
    notes: { requirements: '', works: '', implementation: '', time: '', docs: '', feedback: '' },
    closed: 0,
    reviews: {},
    entries: [newEntry(tech)],
  }
}
export function newEntry(tech: string): Entry {
  return { stage: '', role: '', tech, work: '', url: '', approved: false, published: false }
}
export function validList(list: Criterion[]) {
  return (
    list.length > 0 &&
    new Set(list.map((c) => c.id)).size === list.length &&
    list.every(
      (c) =>
        c.condition.trim() &&
        c.action.trim() &&
        c.result.trim() &&
        Number.isInteger(c.weight) &&
        c.weight > 0,
    ) &&
    list.reduce((n, c) => n + c.weight, 0) === 100
  )
}
export const last = (c: Criterion) => c.history.at(-1)
export const accepted = (c: Criterion) => last(c)?.verdict === 'Принято'
export function progress(p: Project) {
  return p.criteria.reduce((n, c) => n + (accepted(c) ? c.weight : 0), 0)
}
export function validMarks(p: Project) {
  return keys.every((k) => [0, 0.5, 1].includes(p.marks[k]) && !!p.notes[k]?.trim())
}
export const keys = Object.keys(weights) as Mark[]
export function score(p: Project) {
  return Math.round(keys.reduce((n, k) => n + weights[k] * p.marks[k], 0))
}
export function closable(p: Project) {
  return (
    !p.closed &&
    validList(p.criteria) &&
    p.agreed.includes('team') &&
    p.agreed.includes('business') &&
    p.criteria.some(accepted) &&
    p.criteria.every((c) => accepted(c) || (!c.required && (!last(c) || last(c)?.verdict))) &&
    p.changes.every((c) => c.decision)
  )
}
export function decide(p: Project, c: Change, by: Side, approve: boolean, reply: string) {
  if (p.closed || c.author === by || c.decision || !reply.trim()) return
  c.by = by
  c.reply = reply
  c.date = new Date().toLocaleString('ru')
  c.decision = c.version !== p.version ? 'Конфликт' : approve ? 'Принято' : 'Отклонено'
  if (c.decision === 'Принято') {
    p[c.field] = c.after
    p.version++
  }
}
export const reviewEnd = (p: Project) => p.closed + 7 * 86400000
export const visible = (p: Project, now: number) =>
  !!p.closed && ((!!p.reviews.business && !!p.reviews.team) || now >= reviewEnd(p))
export function publicEntry(p: Project, e: Entry) {
  const stage = p.criteria.find((c) => c.id === e.stage && accepted(c))
  if (!stage || !e.approved || !e.published) return null
  return {
    title: p.title,
    role: e.role,
    tech: e.tech,
    work: e.work,
    stage: stage.result,
    date: last(stage)?.checked,
    url: e.url,
  }
}
