<script setup>
import { ref, onMounted, onBeforeUnmount, watch } from 'vue'
import * as echarts from 'echarts'

// series: [{ name, points: [[ms, count], ...] }]  (points are cumulative counts)
// mode: 'cumulative' (raw counts, line) | 'daily' (new rows per day, bar)
const props = defineProps({
  series: { type: Array, required: true },
  mode: { type: String, default: 'cumulative' },
})

const el = ref(null)
let chart = null

const DAY_MS = 86400000

// Convert cumulative points into per-day deltas: take the last count seen on
// each calendar day, then diff against the previous day. Robust to any sample
// frequency (the pre-baked history is daily; the live collector is per-minute).
function toDaily(points) {
  const lastByDay = new Map()
  for (const [ms, c] of points) lastByDay.set(Math.floor(ms / DAY_MS), c)
  const days = [...lastByDay.keys()].sort((a, b) => a - b)
  const out = []
  let prev = null
  for (const d of days) {
    const c = lastByDay.get(d)
    if (prev !== null) out.push([d * DAY_MS, Math.max(0, c - prev)])
    prev = c
  }
  return out
}

function render() {
  if (!chart) return
  const daily = props.mode === 'daily'
  chart.setOption({
    tooltip: { trigger: 'axis' },
    legend: { type: 'scroll', textStyle: { color: '#9aa3af' }, top: 0 },
    grid: { left: 50, right: 16, top: 36, bottom: 28 },
    xAxis: { type: 'time', axisLine: { lineStyle: { color: '#262a33' } } },
    yAxis: {
      type: 'value',
      splitLine: { lineStyle: { color: '#262a33' } },
      axisLabel: { formatter: (v) => Intl.NumberFormat('en', { notation: 'compact' }).format(v) },
    },
    series: props.series.map((s) => ({
      name: s.name,
      type: daily ? 'bar' : 'line',
      showSymbol: false,
      smooth: false,
      data: daily ? toDaily(s.points) : s.points,
    })),
  }, { replaceMerge: ['series'] })
}

function resize() { chart && chart.resize() }

onMounted(() => {
  chart = echarts.init(el.value, 'dark')
  render()
  window.addEventListener('resize', resize)
})
onBeforeUnmount(() => {
  window.removeEventListener('resize', resize)
  chart && chart.dispose()
})
watch(() => [props.series, props.mode], render, { deep: true })
</script>

<template>
  <div ref="el" class="chart"></div>
</template>
