import { normalizeCurrency } from './format-modern'

export const costCategories = [
  { key: 'fuel', label: 'Tankungen', color: '#f59e0b' },
  { key: 'fixed', label: 'Fixkosten', color: '#3b82f6' },
  { key: 'workshop', label: 'Werkstatt', color: '#a855f7' },
  { key: 'other', label: 'Sonstige Ausgaben', color: '#14b8a6' },
]

// Legacy expenses have a free-text type. Recurring bookings are explicitly marked.
export function expenseCategory(expense) {
  const type = String(expense.expenseType || '').toLowerCase().trim()
  if (['RecurringCost', 'FinancingDownPayment'].includes(expense.source) ||
      /finanzierung|leasing|versicherung|kfz.?steuer|kraftfahrzeugsteuer|stellplatz|abonnement|abo\b|fixkosten/.test(type)) return 'fixed'
  if (String(expense.workshop || '').trim() ||
      /werkstatt|reparatur|inspektion|wartung|service|reifen|tüv|tuev/.test(type)) return 'workshop'
  return 'other'
}

export function emptyCosts() {
  return { fuel: 0, fixed: 0, workshop: 0, other: 0, total: 0, counts: { fuel: 0, fixed: 0, workshop: 0, other: 0 } }
}

// Use integer cents while aggregating to keep the cards and chart in agreement.
export function costEntries(vehicles) {
  const entries = []
  for (const vehicle of vehicles || []) {
    for (const [items, isFuel] of [[vehicle.fillups, true], [vehicle.expenses, false]]) {
      for (const item of items || []) {
        const date = new Date(item.date)
        const amount = Number(isFuel ? item.totalAmount : item.amount)
        if (!Number.isFinite(date.getTime()) || !Number.isFinite(amount)) continue
        entries.push({ date, cents: Math.round(amount * 100), currency: normalizeCurrency(item.currency), key: isFuel ? 'fuel' : expenseCategory(item) })
      }
    }
  }
  return entries
}

export function addCost(costs, entry) {
  costs[entry.key] += entry.cents
  costs.total += entry.cents
  costs.counts[entry.key]++
}

export function costSummaries(entries, start, end) {
  const currencies = new Map()
  for (const entry of entries) {
    if (entry.date < start || entry.date > end) continue
    if (!currencies.has(entry.currency)) currencies.set(entry.currency, emptyCosts())
    addCost(currencies.get(entry.currency), entry)
  }
  return Array.from(currencies, ([currency, costs]) => ({ currency, ...costs }))
}

export function monthKey(date) {
  return `${date.getFullYear()}-${String(date.getMonth() + 1).padStart(2, '0')}`
}

export function costMonths(entries, today = new Date()) {
  const months = Array.from({ length: 6 }, (_, index) => {
    const date = new Date(today.getFullYear(), today.getMonth() - 5 + index, 1)
    return { key: monthKey(date), label: date.toLocaleDateString('de-DE', { month: 'short', year: '2-digit' }) }
  })
  const currencies = new Map()
  for (const entry of entries) {
    const index = months.findIndex(month => month.key === monthKey(entry.date))
    if (index < 0 || entry.date > today) continue
    if (!currencies.has(entry.currency)) currencies.set(entry.currency, months.map(month => ({ ...month, ...emptyCosts() })))
    addCost(currencies.get(entry.currency)[index], entry)
  }
  return Array.from(currencies, ([currency, values]) => ({ currency, months: values }))
}
