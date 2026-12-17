<script>
import { mapState } from 'vuex'
import { formatMoney } from '@utils/format-modern'
import { costCategories, costEntries, costMonths } from '@utils/cost-breakdown'

export default {
  computed: {
    ...mapState('vehicles', ['vehicles']),
    ...mapState('users', ['me']),
    charts() { return costMonths(costEntries(this.vehicles)) },
    categories() { return costCategories },
    perVehicle() {
      return (this.vehicles || []).map(v => {
        const fillups = v.fillups || []
        const expenses = v.expenses || []
        const total = fillups.reduce((s, f) => s + (Number(f.totalAmount) || 0), 0) +
          expenses.reduce((s, e) => s + (Number(e.amount) || 0), 0)
        const readings = fillups.concat(expenses).map(f => Number(f.odoReading))
          .filter(n => Number.isFinite(n) && n > 0)
        const distance = readings.length >= 2 ? Math.max(...readings) - Math.min(...readings) : 0
        return { id: v.id, nickname: v.nickname, total, distance, costPerKm: distance > 0 ? total / distance : null }
      })
    },
  },
  methods: {
    money(n, currency) { return formatMoney(n, currency || (this.me && this.me.currency) || 'EUR') },
    chartMax(chart) { return Math.max(1, ...chart.months.map(m => m.total)) },
    monthDescription(month, currency) {
      return [month.label, ...this.categories.map(c => c.label + ': ' + this.money(month[c.key] / 100, currency))].join(' · ')
    },
  },
}
</script>

<template>
  <section class="box">
    <div class="hm-page-heading">
      <div>
        <h2 class="title is-5">Kostenentwicklung – letzte 6 Monate</h2>
        <p class="hm-page-description">Aufteilung der gespeicherten Kosten aller angezeigten Fahrzeuge.</p>
      </div>
    </div>
    <div class="cost-legend">
      <span v-for="category in categories" :key="category.key">
        <i :style="{ backgroundColor: category.color }"></i>{{ category.label }}
      </span>
    </div>
    <div v-for="chart in charts" :key="chart.currency" class="cost-chart-group">
      <p class="cost-chart-total"><strong>{{ money(chart.months.reduce((sum, m) => sum + m.total, 0) / 100, chart.currency) }}</strong></p>
      <div class="hm-cost-chart" role="img" :aria-label="'Monatliche Kosten in ' + chart.currency + '. ' + chart.months.map(m => monthDescription(m, chart.currency)).join('; ')">
        <div v-for="month in chart.months" :key="month.key" class="hm-cost-column" :title="monthDescription(month, chart.currency)">
          <div class="hm-cost-value">{{ money(month.total / 100, chart.currency) }}</div>
          <div class="hm-cost-bar-area">
            <div class="hm-cost-bar" :style="{ height: Math.max(0, month.total / chartMax(chart) * 100) + '%' }">
              <template v-for="category in categories" :key="category.key">
                <div v-if="month[category.key] > 0" class="hm-cost-segment"
                  :style="{ flexGrow: month[category.key], backgroundColor: category.color }"></div>
              </template>
            </div>
          </div>
          <div class="hm-cost-month">{{ month.label }}</div>
        </div>
      </div>
      <details class="cost-details">
        <summary>Monatswerte anzeigen</summary>
        <div class="cost-table-scroll">
          <table class="table is-fullwidth is-small">
            <thead><tr><th>Monat</th><th v-for="c in categories" :key="c.key">{{ c.label }}</th><th>Gesamt</th></tr></thead>
            <tbody><tr v-for="month in chart.months" :key="month.key">
              <th>{{ month.label }}</th><td v-for="c in categories" :key="c.key">{{ money(month[c.key] / 100, chart.currency) }}</td>
              <td>{{ money(month.total / 100, chart.currency) }}</td>
            </tr></tbody>
          </table>
        </div>
      </details>
    </div>
    <p v-if="!charts.length" class="help">Keine Kosten für die letzten 6 Monate vorhanden.</p>
    <h3 class="title is-6">Kosten je Fahrzeug</h3>
    <div class="columns is-multiline">
      <div v-for="v in perVehicle" :key="v.id" class="column is-6">
        <div class="modern-stat-card">
          <strong>{{ v.nickname }}</strong>
          <p>Erfasste Gesamtkosten: {{ money(v.total) }}</p>
          <p v-if="v.costPerKm !== null">Kosten je erfasstem km: {{ money(v.costPerKm) }}/km</p>
          <p v-else class="help">€/km benötigt mindestens zwei unterschiedliche Kilometerstände.</p>
          <p class="help">Grundlage: alle gespeicherten Kosten, geteilt durch die Spanne der erfassten Kilometerstände. Keine vollständigen Lebenszykluskosten.</p>
        </div>
      </div>
    </div>
  </section>
</template>

<style scoped>
.cost-legend { display:flex; flex-wrap:wrap; gap:8px 18px; margin:14px 0; color:var(--hm-muted); font-size:.8rem; }
.cost-legend span { display:inline-flex; align-items:center; gap:6px; }
.cost-legend i { width:11px; height:11px; border-radius:3px; }
.cost-chart-total { text-align:right; }
.hm-cost-chart { display:flex; gap:8px; margin:12px 0; align-items:stretch; overflow-x:auto; }
.hm-cost-column { flex:1; min-width:65px; display:flex; flex-direction:column; align-items:center; }
.hm-cost-value { font-size:.72rem; color:var(--hm-text); white-space:nowrap; }
.hm-cost-bar-area { height:170px; width:100%; display:flex; justify-content:center; align-items:flex-end; border-bottom:1px solid var(--hm-border); }
.hm-cost-bar { width:65%; display:flex; flex-direction:column-reverse; overflow:hidden; border-radius:5px 5px 0 0; }
.hm-cost-segment { flex-basis:0; min-height:0; }
.hm-cost-month { margin-top:8px; font-size:.72rem; color:var(--hm-muted); }
.cost-details { margin:12px 0 20px; font-size:.85rem; }
.cost-details summary { cursor:pointer; color:var(--hm-muted); }
.cost-table-scroll { overflow-x:auto; margin-top:8px; }
</style>
