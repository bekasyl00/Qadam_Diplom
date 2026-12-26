import { describe, it, expect } from 'vitest'
import { emptyFields } from '../domain/scoring'
import { answerText, conflicts, invalidate } from './brief'
import {
  example,
  criterion,
  progress,
  score,
  validList,
  validMarks,
  keys,
  closable,
  decide,
  visible,
  reviewEnd,
  publicEntry,
  type Change,
} from './project'

describe('Stage 1', () => {
  it('keeps custom answers alongside cards and excludes unknown facts', () => {
    const a = { choices: ['WhatsApp', 'Instagram'], text: ' Telegram ', unknown: false, version: 1 }
    expect(answerText(a)).toBe('WhatsApp, Instagram, Telegram')
    expect(answerText({ ...a, unknown: true })).toBe('')
  })
  it('removes dependent values when the quoted answer changes', () => {
    const f = emptyFields()
    f.deadline = {
      value: 'до пятницы',
      confirmed: true,
      source: { id: 'date', quote: 'до пятницы' },
    }
    f.users.value = 'Бариста'
    invalidate(f, 'date')
    expect(f.deadline).toEqual({ value: null, confirmed: false, source: null })
    expect(f.users.value).toBe('Бариста')
  })
  it('recomputes a conflict once per pair', () => {
    const f = emptyFields()
    f.constraints.value = 'Старт 2027-01-21'
    f.deadline.value = '2027-01-15'
    expect(conflicts(f)).toHaveLength(1)
    expect(conflicts(f)).toHaveLength(1)
    f.deadline.value = '2027-02-15'
    expect(conflicts(f)).toEqual([])
  })
  it('counts accepted stages once, blocks returns and rounds quality once', () => {
    const p = example()
    p.criteria = Array.from({ length: 4 }, () => criterion(25, 'CSV', 'Загрузить', 'Готово'))
    p.agreed = ['team', 'business']
    expect(validList(p.criteria)).toBe(true)
    for (const c of p.criteria.slice(0, 2))
      c.history.push({ sent: '1', evidence: 'file', verdict: 'Принято' })
    expect(progress(p)).toBe(50)
    expect(closable(p)).toBe(false)
    for (const c of p.criteria.slice(2))
      c.history.push(
        { sent: '1', evidence: 'file', verdict: 'Доработать' },
        { sent: '2', evidence: 'fixed', verdict: 'Принято' },
      )
    expect(progress(p)).toBe(100)
    expect(closable(p)).toBe(true)
    p.marks.time = 0.5
    expect(score(p)).toBe(95)
    p.closed = 1
    expect(closable(p)).toBe(false)
  })
  it('rejects self approval, preserves scope on rejection and flags stale requests', () => {
    const p = example()
    const change: Change = {
      version: 1,
      field: 'scope',
      before: p.scope,
      after: 'Payment',
      reason: 'New request',
      impact: '+2d',
      author: 'business',
      created: '1',
    }
    const next = { ...change },
      stale = { ...change }
    decide(p, change, 'business', true, 'ok')
    expect(change.decision).toBeUndefined()
    decide(p, change, 'team', false, 'no')
    expect(p.scope).toBe(change.before)
    decide(p, next, 'team', true, 'ok')
    decide(p, stale, 'team', true, 'ok')
    expect(p.version).toBe(2)
    expect(stale.decision).toBe('Конфликт')
  })
  it('hides unilateral feedback until the end of the review window', () => {
    const p = example()
    p.closed = 100
    p.reviews.team = { rating: 5, text: 'ok' }
    expect(visible(p, 101)).toBe(false)
    expect(visible(p, reviewEnd(p))).toBe(true)
    p.reviews.business = { rating: 4, text: 'ok' }
    expect(visible(p, 101)).toBe(true)
  })
  it('publishes only approved fields and honors revocation', () => {
    const p = example(),
      e = p.entries[0]
    e.stage = p.criteria[0].id
    e.approved = true
    p.criteria[0].history.push({ sent: '1', verdict: 'Принято', evidence: 'private' })
    expect(publicEntry(p, e)).toBeNull()
    e.published = true
    expect(publicEntry(p, e)?.title).toBe(p.title)
    expect(JSON.stringify(publicEntry(p, e))).not.toContain('private')
    e.published = false
    expect(publicEntry(p, e)).toBeNull()
  })
})

describe('Delivery safeguards', () => {
  it('requires distinct approvals and criterion IDs', () => {
    const p = example()
    for (const c of p.criteria)
      c.history.push({ sent: '1', evidence: 'CSV', verdict: 'Принято' })
    p.agreed = ['team', 'team']
    expect(closable(p)).toBe(false)
    p.agreed = ['team', 'business']
    expect(closable(p)).toBe(true)
    p.criteria[1].id = p.criteria[0].id
    expect(closable(p)).toBe(false)
  })
  it('requires explanations and permits only agreed fractions', () => {
    const p = example()
    expect(validMarks(p)).toBe(false)
    for (const k of keys) p.notes[k] = 'Проверено'
    p.marks.time = 0.5
    expect(validMarks(p)).toBe(true)
    expect(score(p)).toBe(95)
    p.marks.time = 0.75
    expect(validMarks(p)).toBe(false)
  })
})
