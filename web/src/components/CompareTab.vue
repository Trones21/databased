<script setup>
import { ref, computed, watch } from 'vue'
import RowCountChart from './RowCountChart.vue'
import { tableCatalog, suggestedComparisons, comparisonSeries } from '../api/client'

// rows:  flat row-count rows for the current range
// saved: saved comparison views from the API [{id, name, members}]
// view:  'cumulative' | 'daily'
const props = defineProps({
  rows: { type: Array, default: () => [] },
  saved: { type: Array, default: () => [] },
  view: { type: String, default: 'cumulative' },
})
const emit = defineEmits(['create', 'delete'])

function keyOf(m) {
  return `${m.source_name} ${m.database_name} ${m.schema_name} ${m.table_name}`
}

const catalog = computed(() => tableCatalog(props.rows).map((m) => ({ ...m, key: keyOf(m) })))
const catalogByKey = computed(() => new Map(catalog.value.map((m) => [m.key, m])))
const suggestions = computed(() => suggestedComparisons(props.rows))

// Auto-detected first, then saved (saved carry a numeric id; auto carry "auto:*").
const comparisons = computed(() => [
  ...suggestions.value,
  ...props.saved.map((c) => ({ ...c, auto: false })),
])

const selectedId = ref(null)
const selected = computed(
  () => comparisons.value.find((c) => String(c.id) === String(selectedId.value)) || null,
)

watch(
  comparisons,
  (list) => {
    if (!list.some((c) => String(c.id) === String(selectedId.value))) {
      selectedId.value = list.length ? list[0].id : null
    }
  },
  { immediate: true },
)

const series = computed(() =>
  selected.value ? comparisonSeries(props.rows, selected.value.members) : [],
)

// --- builder ---
const building = ref(false)
const draftName = ref('')
const mode = ref('search') // 'search' | 'browse'
const selectedKeys = ref([]) // ordered catalog keys of chosen members

const chosenMembers = computed(() =>
  selectedKeys.value.map((k) => catalogByKey.value.get(k)).filter(Boolean),
)
const canSave = computed(() => draftName.value.trim() && chosenMembers.value.length >= 2)
const isSelected = (k) => selectedKeys.value.includes(k)

function openBuilder() {
  draftName.value = ''
  selectedKeys.value = []
  searchText.value = ''
  browseSource.value = ''
  building.value = true
}
function toggleKey(k) {
  const i = selectedKeys.value.indexOf(k)
  if (i === -1) selectedKeys.value.push(k)
  else selectedKeys.value.splice(i, 1)
}
function removeKey(k) {
  const i = selectedKeys.value.indexOf(k)
  if (i !== -1) selectedKeys.value.splice(i, 1)
}

// search mode
const searchText = ref('')
const searchResults = computed(() => {
  const q = searchText.value.trim().toLowerCase()
  if (!q) return catalog.value
  return catalog.value.filter(
    (m) =>
      m.table_name.toLowerCase().includes(q) ||
      m.database_name.toLowerCase().includes(q) ||
      m.label.toLowerCase().includes(q),
  )
})

// browse mode: database -> (schema, defaults to public) -> table
const sourcesPerProject = computed(() => {
  const m = new Map()
  for (const c of catalog.value) {
    if (!m.has(c.project_name)) m.set(c.project_name, new Set())
    m.get(c.project_name).add(c.source_name)
  }
  return m
})
const databases = computed(() => {
  const m = new Map()
  for (const c of catalog.value) {
    if (m.has(c.source_name)) continue
    const multi = (sourcesPerProject.value.get(c.project_name)?.size || 1) > 1
    m.set(c.source_name, {
      source_name: c.source_name,
      label: multi ? `${c.project_name} · ${c.source_name}` : c.project_name,
    })
  }
  return [...m.values()].sort((a, b) => a.label.localeCompare(b.label))
})
const browseSource = ref('')
const browseSchema = ref('')
const browseSchemas = computed(() =>
  browseSource.value
    ? [...new Set(catalog.value.filter((c) => c.source_name === browseSource.value).map((c) => c.schema_name))].sort()
    : [],
)
watch(browseSource, () => {
  const s = browseSchemas.value
  browseSchema.value = s.includes('public') ? 'public' : s[0] || ''
})
const browseTables = computed(() =>
  browseSource.value && browseSchema.value
    ? catalog.value
        .filter((c) => c.source_name === browseSource.value && c.schema_name === browseSchema.value)
        .sort((a, b) => a.table_name.localeCompare(b.table_name))
    : [],
)
// Add on select, then reset the dropdown so you can keep adding from the same db.
function addBrowseTable(e) {
  const k = e.target.value
  if (k && !isSelected(k)) selectedKeys.value.push(k)
  e.target.value = ''
}

function save() {
  if (!canSave.value) return
  emit('create', {
    name: draftName.value.trim(),
    members: chosenMembers.value.map((m) => ({
      source_name: m.source_name,
      database_name: m.database_name,
      schema_name: m.schema_name,
      table_name: m.table_name,
    })),
  })
  building.value = false
}
</script>

<template>
  <div class="compare">
    <div class="chips">
      <button
        v-for="c in comparisons"
        :key="c.id"
        class="chip"
        :class="{ active: String(c.id) === String(selectedId) }"
        @click="selectedId = c.id"
      >
        {{ c.name }}
        <span v-if="c.auto" class="chip-tag">auto</span>
        <span
          v-else
          class="chip-x"
          title="Delete comparison"
          @click.stop="emit('delete', c.id)"
        >×</span>
      </button>
      <button class="chip chip-new" @click="openBuilder">+ New</button>
    </div>

    <div v-if="building" class="builder">
      <input v-model="draftName" class="builder-name" placeholder="Comparison name (e.g. Engagement events)" />
      <p class="muted builder-hint">
        Pick the specific tables to compare — they can have different names across databases.
      </p>

      <div class="ranges builder-mode">
        <button :class="{ active: mode === 'search' }" @click="mode = 'search'">Search</button>
        <button :class="{ active: mode === 'browse' }" @click="mode = 'browse'">Browse by database</button>
      </div>

      <!-- search mode: type-ahead + checkboxes -->
      <template v-if="mode === 'search'">
        <input v-model="searchText" class="builder-name" placeholder="Search tables (e.g. use)…" />
        <div class="builder-list">
          <label v-for="m in searchResults" :key="m.key" class="builder-check">
            <input type="checkbox" :checked="isSelected(m.key)" @change="toggleKey(m.key)" />
            {{ m.label }}
          </label>
          <span v-if="!searchResults.length" class="muted">No tables match “{{ searchText }}”.</span>
        </div>
      </template>

      <!-- browse mode: database -> schema -> table -->
      <template v-else>
        <div class="builder-row">
          <select v-model="browseSource">
            <option value="">Select a database…</option>
            <option v-for="d in databases" :key="d.source_name" :value="d.source_name">{{ d.label }}</option>
          </select>
          <select v-if="browseSchemas.length > 1" v-model="browseSchema">
            <option v-for="s in browseSchemas" :key="s" :value="s">{{ s }}</option>
          </select>
          <select :disabled="!browseSource" @change="addBrowseTable">
            <option value="">{{ browseSource ? 'Add a table…' : 'Select a database first' }}</option>
            <option v-for="t in browseTables" :key="t.key" :value="t.key">{{ t.table_name }}</option>
          </select>
        </div>
      </template>

      <div class="builder-selected">
        <span v-if="!chosenMembers.length" class="muted">No tables selected yet — pick at least two.</span>
        <button v-for="m in chosenMembers" :key="m.key" class="chip" @click="removeKey(m.key)">
          {{ m.label }} <span class="chip-x">×</span>
        </button>
      </div>

      <div class="builder-actions">
        <span style="flex:1"></span>
        <button class="chip" @click="building = false">Cancel</button>
        <button class="chip chip-save" :disabled="!canSave" @click="save">Save comparison</button>
      </div>
    </div>

    <div v-if="selected" class="project">
      <h2>{{ selected.name }}</h2>
      <div class="sources">{{ selected.members.map((m) => m.table_name).join(' · ') }}</div>
      <RowCountChart :series="series" :mode="view" />
    </div>
    <div v-else-if="!building" class="state">
      No comparisons yet. Click <strong>+ New</strong> to compare tables across databases.
    </div>
  </div>
</template>
