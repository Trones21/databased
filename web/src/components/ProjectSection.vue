<script setup>
import RowCountChart from './RowCountChart.vue'
import SummaryTable from './SummaryTable.vue'

// group: { project, sources, series }
// summaryRows: SummaryRow[] for this project
// view: 'cumulative' | 'daily'
defineProps({
  group: { type: Object, required: true },
  summaryRows: { type: Array, default: () => [] },
  view: { type: String, default: 'cumulative' },
})
</script>

<template>
  <section class="project">
    <h2>{{ group.project }}</h2>
    <div class="sources">{{ group.sources.join(' · ') }}</div>
    <RowCountChart :series="group.series" :mode="view" />
    <SummaryTable :rows="summaryRows" />
  </section>
</template>
