<script setup>
import { ref, onMounted } from 'vue'
import { authEnabled, initAuth, getToken, openSignIn, mountUserButton, currentEmail } from './auth/session'
import {
  fetchRowCounts, fetchSummary, groupByProject,
  fetchComparisons, createComparison, deleteComparison,
} from './api/client'
import ProjectSection from './components/ProjectSection.vue'
import CompareTab from './components/CompareTab.vue'

const RANGES = ['24h', '7d', '30d', 'all']
const VIEWS = [
  { key: 'cumulative', label: 'cumulative' },
  { key: 'daily', label: 'new / day' },
]
const TABS = [
  { key: 'databases', label: 'By database' },
  { key: 'compare', label: 'Compare' },
]

const tab = ref('databases')
const range = ref('30d')
const view = ref('cumulative')
const rows = ref([])
const groups = ref([])
const summary = ref([])
const comparisons = ref([])
const loading = ref(true)
const error = ref('')
const signedIn = ref(false)
const userButton = ref(null)

async function load() {
  loading.value = true
  error.value = ''
  try {
    const token = await getToken()
    const [rowData, sum, cmps] = await Promise.all([
      fetchRowCounts(range.value, token),
      fetchSummary(token),
      fetchComparisons(token),
    ])
    rows.value = rowData
    groups.value = groupByProject(rowData)
    summary.value = sum
    comparisons.value = cmps
  } catch (e) {
    error.value = e.message
  } finally {
    loading.value = false
  }
}

function setRange(r) {
  range.value = r
  load()
}

async function refreshComparisons() {
  comparisons.value = await fetchComparisons(await getToken())
}

async function onCreateComparison(payload) {
  try {
    await createComparison(payload, await getToken())
    await refreshComparisons()
  } catch (e) {
    error.value = e.message
  }
}

async function onDeleteComparison(id) {
  try {
    await deleteComparison(id, await getToken())
    await refreshComparisons()
  } catch (e) {
    error.value = e.message
  }
}

function summaryFor(project) {
  return summary.value.filter((r) => r.project_name === project)
}

onMounted(async () => {
  const { signedIn: s } = await initAuth()
  signedIn.value = s
  if (authEnabled && s && userButton.value) mountUserButton(userButton.value)
  if (!authEnabled || s) load()
  else loading.value = false
})
</script>

<template>
  <div class="container">
    <header class="topbar">
      <div class="brand">Databased <small>the database<strong>s</strong> perspective</small></div>
      <div style="display:flex; align-items:center; gap:12px;">
        <div class="ranges">
          <button
            v-for="v in VIEWS"
            :key="v.key"
            :class="{ active: v.key === view }"
            @click="view = v.key"
          >{{ v.label }}</button>
        </div>
        <div class="ranges">
          <button
            v-for="r in RANGES"
            :key="r"
            :class="{ active: r === range }"
            @click="setRange(r)"
          >{{ r }}</button>
        </div>
        <span v-if="authEnabled && signedIn" class="muted">{{ currentEmail() }}</span>
        <div ref="userButton"></div>
      </div>
    </header>

    <div v-if="authEnabled && !signedIn" class="state">
      <p>This dashboard is private.</p>
      <button class="ranges" @click="openSignIn">Sign in</button>
    </div>

    <template v-else>
      <nav class="tabs">
        <button
          v-for="t in TABS"
          :key="t.key"
          :class="{ active: t.key === tab }"
          @click="tab = t.key"
        >{{ t.label }}</button>
      </nav>

      <div v-if="loading" class="state">Loading…</div>
      <div v-else-if="error" class="state">Error: {{ error }}</div>

      <template v-else-if="tab === 'databases'">
        <div v-if="groups.length === 0" class="state">
          No data yet. Run the collector to populate snapshots.
        </div>
        <ProjectSection
          v-for="g in groups"
          :key="g.project"
          :group="g"
          :summary-rows="summaryFor(g.project)"
          :view="view"
        />
      </template>

      <CompareTab
        v-else
        :rows="rows"
        :saved="comparisons"
        :view="view"
        @create="onCreateComparison"
        @delete="onDeleteComparison"
      />
    </template>
  </div>
</template>
