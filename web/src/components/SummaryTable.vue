<script setup>
// rows: SummaryRow[] for a single project (already filtered).
defineProps({ rows: { type: Array, required: true } })

const nf = new Intl.NumberFormat('en')

function fmt(n) {
  return n === null || n === undefined ? '—' : nf.format(n)
}
function delta(n) {
  if (n === null || n === undefined) return { text: '—', cls: 'muted' }
  const sign = n > 0 ? '+' : ''
  return { text: `${sign}${nf.format(n)}`, cls: n > 0 ? 'delta-up' : n < 0 ? 'delta-down' : 'muted' }
}
</script>

<template>
  <table>
    <thead>
      <tr>
        <th>Table</th>
        <th>Latest</th>
        <th>24h</th>
        <th>7d</th>
        <th>30d</th>
      </tr>
    </thead>
    <tbody>
      <tr v-for="r in rows" :key="`${r.source_name}.${r.schema_name}.${r.table_name}`">
        <td>{{ r.source_name }}.{{ r.schema_name }}.{{ r.table_name }}</td>
        <td>{{ fmt(r.latest_row_count) }}</td>
        <td :class="delta(r.delta_24h).cls">{{ delta(r.delta_24h).text }}</td>
        <td :class="delta(r.delta_7d).cls">{{ delta(r.delta_7d).text }}</td>
        <td :class="delta(r.delta_30d).cls">{{ delta(r.delta_30d).text }}</td>
      </tr>
    </tbody>
  </table>
</template>
