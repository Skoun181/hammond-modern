import { describe, expect, it } from 'vitest'
import { costEntries, costMonths, costSummaries, expenseCategory } from './cost-breakdown'

describe('Kostenübersicht', () => {
  it('ordnet automatische und manuelle Buchungen zu', () => {
    expect(expenseCategory({ source: 'RecurringCost', expenseType: 'Versicherung' })).toBe('fixed')
    expect(expenseCategory({ source: 'FinancingDownPayment' })).toBe('fixed')
    expect(expenseCategory({ expenseType: 'Kfz-Steuer' })).toBe('fixed')
    expect(expenseCategory({ expenseType: 'Werkstatt / Reparatur' })).toBe('workshop')
    expect(expenseCategory({ expenseType: 'Sonstiges', workshop: 'Autohaus' })).toBe('workshop')
    expect(expenseCategory({ expenseType: 'Parkgebühr' })).toBe('other')
  })

  it('summiert dieselben Buchungen für Karten und Monate getrennt nach Währung', () => {
    const entries = costEntries([{ fillups: [{ date: '2026-12-10T12:00:00Z', totalAmount: 50.25, currency: 'EUR' }],
      expenses: [
        { date: '2026-12-11T12:00:00Z', amount: 100, source: 'RecurringCost', currency: 'EUR' },
        { date: '2026-12-12T12:00:00Z', amount: 20, expenseType: 'Inspektion', currency: 'EUR' },
        { date: '2026-12-13T12:00:00Z', amount: 5, expenseType: 'Parken', currency: 'USD' },
      ] }])
    const summaries = costSummaries(entries, new Date('2026-12-01T00:00:00Z'), new Date('2026-12-18T12:00:00Z'))
    const eur = summaries.find(s => s.currency === 'EUR')
    expect(eur).toMatchObject({ fuel: 5025, fixed: 10000, workshop: 2000, other: 0, total: 17025 })
    expect(summaries.find(s => s.currency === 'USD').total).toBe(500)
    const months = costMonths(entries, new Date('2026-12-18T12:00:00Z'))
    expect(months.find(c => c.currency === 'EUR').months[5]).toMatchObject({ total: eur.total, fixed: eur.fixed })
  })

  it('ignoriert ungültige Daten und Buchungen außerhalb des Zeitraums', () => {
    const entries = costEntries([{ expenses: [
      { date: 'invalid', amount: 10 }, { date: '2025-01-01', amount: 10, currency: 'EUR' },
    ] }])
    expect(entries).toHaveLength(1)
    expect(costSummaries(entries, new Date('2026-01-01'), new Date('2026-12-31'))).toEqual([])
    expect(costMonths(entries, new Date('2026-12-18'))).toEqual([])
  })
})
