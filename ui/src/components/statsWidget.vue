<script>
import { addDays, addMonths } from 'date-fns'
import { mapState } from 'vuex'
import { formatMoney, normalizeCurrency } from '@utils/format-modern'
import { costCategories, costEntries, costSummaries, emptyCosts } from '@utils/cost-breakdown'

export default {
  props: { user: { type: Object, required: true } },
  data() {
    return {
      dateRangeOption: 'past_30_days',
      dateRangeOptions: [
        { label: 'Diese Woche', value: 'this_week' },
        { label: 'Dieser Monat', value: 'this_month' },
        { label: 'Letzte 30 Tage', value: 'past_30_days' },
        { label: 'Letzte 3 Monate', value: 'past_3_months' },
        { label: 'Dieses Jahr', value: 'this_year' },
        { label: 'Gesamter Zeitraum', value: 'all_time' },
      ],
    }
  },
  computed: {
    ...mapState('vehicles', ['vehicles']),
    summaries() {
      const end = new Date()
      const start = this.startDate(end)
      const results = costSummaries(costEntries(this.vehicles), start, end)
      return results.length ? results : [{ currency: normalizeCurrency(this.user.currency), ...emptyCosts() }]
    },
    categories() { return costCategories },
  },
  methods: {
    money(cents, currency) { return formatMoney(cents / 100, currency) },
    startDate(now) {
      const day = new Date(now.getFullYear(), now.getMonth(), now.getDate())
      switch (this.dateRangeOption) {
        case 'this_week': return addDays(day, -((day.getDay() + 6) % 7))
        case 'this_month': return new Date(now.getFullYear(), now.getMonth(), 1)
        case 'past_30_days': return addDays(day, -30)
        case 'past_3_months': return addMonths(day, -3)
        case 'this_year': return new Date(now.getFullYear(), 0, 1)
        default: return new Date(0)
      }
    },
  },
}
</script>

<template>
  <div class="cost-summary">
    <div class="hm-stats-heading">
      <h2 class="title is-4">Kostenübersicht – alle meine Fahrzeuge</h2>
      <b-select v-model="dateRangeOption" class="hm-stats-period" aria-label="Zeitraum der Kostenübersicht">
        <option v-for="option in dateRangeOptions" :key="option.value" :value="option.value">{{ option.label }}</option>
      </b-select>
    </div>
    <div v-for="summary in summaries" :key="summary.currency" class="cost-summary-grid">
      <div class="cost-summary-card total-card">
        <p>Gesamtausgaben</p>
        <strong>{{ money(summary.total, summary.currency) }}</strong>
      </div>
      <div v-for="category in categories" :key="category.key" class="cost-summary-card" :style="{ '--category-color': category.color }">
        <p>{{ category.label }}</p>
        <strong>{{ money(summary[category.key], summary.currency) }}</strong>
        <small>{{ summary.counts[category.key] }} Buchungen</small>
      </div>
    </div>
  </div>
</template>

<style scoped>
.cost-summary-grid { display:grid; grid-template-columns:repeat(5,minmax(0,1fr)); gap:10px; margin-bottom:22px; }
.cost-summary-card { min-width:0; padding:13px 15px; border:1px solid var(--hm-border); border-left:4px solid var(--category-color, var(--hm-border)); border-radius:10px; background:var(--hm-surface); }
.cost-summary-card p { margin:0 0 7px; color:var(--hm-muted); font-size:.72rem; text-transform:uppercase; letter-spacing:.04em; }
.cost-summary-card strong { display:block; font-size:clamp(1rem,1.6vw,1.5rem); overflow-wrap:anywhere; }
.cost-summary-card small { color:var(--hm-muted); font-size:.72rem; }
@media(max-width:1100px) { .cost-summary-grid { grid-template-columns:repeat(3,minmax(0,1fr)); } }
@media(max-width:600px) { .cost-summary-grid { grid-template-columns:repeat(2,minmax(0,1fr)); gap:8px; } .total-card { grid-column:1 / -1; } .cost-summary-card { padding:10px 12px; } }
</style>
