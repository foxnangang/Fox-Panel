<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { NButton, NSelect, NSpin, useDialog, useMessage } from 'naive-ui'
import { getStatsOverview, type StatsOverviewData } from '@/api/panel/stats'
import { deletes } from '@/api/panel/itemIcon'

const ms = useMessage()
const dialog = useDialog()

const loading = ref(false)
const data = ref<StatsOverviewData | null>(null)
const staleDays = ref(90)
const selectedStaleIds = ref<number[]>([])
const deleting = ref(false)

const staleOptions = [
  { label: '30 天未访问', value: 30 },
  { label: '60 天未访问', value: 60 },
  { label: '90 天未访问', value: 90 },
  { label: '180 天未访问', value: 180 },
]

const maxDaily = computed(() => {
  const list = data.value?.daily || []
  return Math.max(1, ...list.map(d => d.count))
})

const summary = computed(() => data.value?.summary || { totalItems: 0, visitedItems: 0, totalClicks: 0, groups: 0, staleCount: 0 })
const staleItems = computed(() => data.value?.staleItems || [])
const selectedCount = computed(() => selectedStaleIds.value.length)
const allStaleSelected = computed(() => staleItems.value.length > 0 && selectedCount.value === staleItems.value.length)

function fmtTime(msTs: number) {
  if (!msTs)
    return '从未'
  const d = new Date(msTs)
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`
}

function fmtDay(day: string) {
  return day.slice(5)
}

async function refresh() {
  loading.value = true
  try {
    const res = await getStatsOverview(staleDays.value)
    if (res.code === 0 && res.data)
      data.value = res.data
    else
      ms.error(res.msg || '加载失败')
  }
  catch {
    ms.error('加载统计失败')
  }
  finally {
    loading.value = false
  }
}

function toggleStale(id: number) {
  const idx = selectedStaleIds.value.indexOf(id)
  if (idx >= 0)
    selectedStaleIds.value.splice(idx, 1)
  else
    selectedStaleIds.value.push(id)
}

function toggleAllStale() {
  if (allStaleSelected.value)
    selectedStaleIds.value = []
  else
    selectedStaleIds.value = staleItems.value.map(i => i.id)
}

function handleRemoveStale() {
  if (!selectedCount.value || deleting.value)
    return
  const ids = [...selectedStaleIds.value]
  dialog.warning({
    title: '清理冷门站点',
    content: `确认删除所选的 ${ids.length} 个冷门站点？删除后不可恢复（可先在「导出与导入」中备份）。`,
    positiveText: '确认删除',
    negativeText: '取消',
    onPositiveClick: async () => {
      deleting.value = true
      try {
        const res = await deletes<null>(ids)
        if (res.code === 0) {
          ms.success(`已删除 ${ids.length} 个站点`)
          selectedStaleIds.value = []
          await refresh()
        }
        else {
          ms.error(res.msg || '删除失败')
        }
      }
      catch {
        ms.error('删除失败')
      }
      finally {
        deleting.value = false
      }
    },
  })
}

onMounted(refresh)
</script>

<template>
  <div class="sp-stats">
    <div class="sp-st-head">
      <div>
        <p class="sp-st-title">
          访问统计
        </p>
        <p class="sp-st-sub">
          查看各站点点击排行、分组分布与长期未访问的冷门站点，并可一键清理。
        </p>
      </div>
      <div class="sp-st-actions">
        <NSelect v-model:value="staleDays" :options="staleOptions" size="small" style="width: 132px;" @update:value="refresh" />
        <NButton size="small" secondary :disabled="loading" @click="refresh">
          刷新
        </NButton>
      </div>
    </div>

    <div v-if="loading && !data" class="sp-st-loading">
      <NSpin size="small" />
    </div>

    <template v-else>
      <div class="sp-st-cards">
        <div class="sp-st-card">
          <span class="sp-st-card-num">{{ summary.totalItems }}</span>
          <span class="sp-st-card-label">站点总数</span>
        </div>
        <div class="sp-st-card">
          <span class="sp-st-card-num">{{ summary.totalClicks }}</span>
          <span class="sp-st-card-label">累计访问</span>
        </div>
        <div class="sp-st-card">
          <span class="sp-st-card-num">{{ summary.visitedItems }}</span>
          <span class="sp-st-card-label">有访问站点</span>
        </div>
        <div class="sp-st-card">
          <span class="sp-st-card-num">{{ summary.staleCount }}</span>
          <span class="sp-st-card-label">{{ staleDays }} 天冷门站点</span>
        </div>
      </div>

      <section class="sp-st-block">
        <h3 class="sp-st-h3">
          近 14 天访问趋势
        </h3>
        <div class="sp-st-daily">
          <div v-for="d in (data?.daily || [])" :key="d.date" class="sp-st-bar-col" :title="`${d.date}：${d.count} 次`">
            <span class="sp-st-bar-num">{{ d.count || '' }}</span>
            <div class="sp-st-bar-track">
              <div class="sp-st-bar-fill" :style="{ height: `${Math.round((d.count / maxDaily) * 100)}%` }" />
            </div>
            <span class="sp-st-bar-day">{{ fmtDay(d.date) }}</span>
          </div>
        </div>
      </section>

      <div class="sp-st-grid">
        <section class="sp-st-block">
          <h3 class="sp-st-h3">
            访问排行 Top {{ data?.topItems.length || 0 }}
          </h3>
          <div v-if="data?.topItems.length" class="sp-st-list">
            <div v-for="(it, idx) in data.topItems" :key="it.id" class="sp-st-row">
              <span class="sp-st-rank">{{ idx + 1 }}</span>
              <span class="sp-st-name" :title="`${it.title} · ${it.url}`">{{ it.title }}</span>
              <span class="sp-st-group">{{ it.groupTitle }}</span>
              <span class="sp-st-count">{{ it.clickCount }}</span>
              <span class="sp-st-time">{{ fmtTime(it.lastClickAt) }}</span>
            </div>
          </div>
          <p v-else class="sp-st-empty">
            还没有访问记录，点击站点后会自动统计。
          </p>
        </section>

        <section class="sp-st-block">
          <h3 class="sp-st-h3">
            分组分布
          </h3>
          <div v-if="data?.groupStats.length" class="sp-st-list">
            <div v-for="g in data.groupStats" :key="g.id" class="sp-st-row">
              <span class="sp-st-name">{{ g.title }}</span>
              <span class="sp-st-group">{{ g.itemCount }} 个站点</span>
              <span class="sp-st-count">{{ g.clicks }} 次</span>
            </div>
          </div>
          <p v-else class="sp-st-empty">
            暂无分组
          </p>
        </section>
      </div>

      <section class="sp-st-block">
        <div class="sp-st-stale-head">
          <h3 class="sp-st-h3">
            {{ staleDays }} 天未访问的冷门站点（{{ staleItems.length }}）
          </h3>
          <div class="sp-st-stale-actions">
            <NButton size="tiny" secondary :disabled="!staleItems.length" @click="toggleAllStale">
              {{ allStaleSelected ? '取消全选' : '全选' }}
            </NButton>
            <NButton
              size="tiny"
              type="error"
              secondary
              :disabled="!selectedCount"
              :loading="deleting"
              @click="handleRemoveStale"
            >
              删除所选（{{ selectedCount }}）
            </NButton>
          </div>
        </div>
        <div v-if="staleItems.length" class="sp-st-stale-list">
          <label v-for="it in staleItems" :key="it.id" class="sp-st-stale-row">
            <input type="checkbox" :checked="selectedStaleIds.includes(it.id)" @change="toggleStale(it.id)">
            <span class="sp-st-name" :title="it.url">{{ it.title }}</span>
            <span class="sp-st-group">{{ it.groupTitle }}</span>
            <span class="sp-st-time">
              {{ it.clickCount > 0 ? `上次访问 ${fmtTime(it.lastClickAt)}` : `从未访问 · 添加于 ${it.createdAt}` }}
            </span>
          </label>
        </div>
        <p v-else class="sp-st-empty">
          没有符合条件的冷门站点。
        </p>
      </section>
    </template>
  </div>
</template>

<style scoped>
.sp-stats {
  display: flex;
  flex-direction: column;
  gap: 14px;
}
.sp-st-head {
  display: flex;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
  align-items: flex-start;
}
.sp-st-title {
  margin: 0;
  font-size: 14px;
  font-weight: 500;
  color: var(--sp-ink, #1f2937);
}
.sp-st-sub {
  margin: 4px 0 0;
  font-size: 12px;
  color: var(--sp-ink-muted, #6b7280);
}
.sp-st-actions {
  display: flex;
  gap: 8px;
  align-items: center;
}
.sp-st-loading {
  display: flex;
  justify-content: center;
  padding: 32px 0;
}
.sp-st-cards {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 10px;
}
.sp-st-card {
  display: flex;
  flex-direction: column;
  gap: 4px;
  padding: 12px 14px;
  border-radius: 10px;
  border: 1px solid var(--sp-border, rgba(128, 128, 128, 0.25));
}
.sp-st-card-num {
  font-size: 20px;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
  color: var(--sp-ink, #1f2937);
}
.sp-st-card-label {
  font-size: 12px;
  color: var(--sp-ink-muted, #6b7280);
}
.sp-st-block {
  border: 1px solid var(--sp-border, rgba(128, 128, 128, 0.25));
  border-radius: 10px;
  padding: 12px 14px;
  min-width: 0;
}
.sp-st-h3 {
  margin: 0 0 10px;
  font-size: 13px;
  font-weight: 600;
  color: var(--sp-ink, #1f2937);
}
.sp-st-daily {
  display: grid;
  grid-template-columns: repeat(14, minmax(0, 1fr));
  gap: 6px;
  align-items: end;
  height: 120px;
}
.sp-st-bar-col {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 4px;
  height: 100%;
  min-width: 0;
}
.sp-st-bar-num {
  font-size: 10px;
  color: var(--sp-ink-muted, #6b7280);
  height: 12px;
}
.sp-st-bar-track {
  flex: 1;
  width: 100%;
  display: flex;
  align-items: flex-end;
  background: rgba(128, 128, 128, 0.12);
  border-radius: 4px;
  overflow: hidden;
}
.sp-st-bar-fill {
  width: 100%;
  background: var(--sp-accent, #0f766e);
  border-radius: 4px 4px 0 0;
  min-height: 0;
  transition: height 0.2s ease;
}
.sp-st-bar-day {
  font-size: 10px;
  color: var(--sp-ink-muted, #6b7280);
  white-space: nowrap;
}
.sp-st-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
}
.sp-st-list {
  display: flex;
  flex-direction: column;
  gap: 4px;
  max-height: 280px;
  overflow-y: auto;
}
.sp-st-row {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 5px 4px;
  font-size: 12.5px;
  color: var(--sp-ink, #1f2937);
  border-bottom: 1px dashed rgba(128, 128, 128, 0.18);
}
.sp-st-row:last-child {
  border-bottom: none;
}
.sp-st-rank {
  width: 20px;
  flex-shrink: 0;
  font-size: 11px;
  color: var(--sp-ink-muted, #6b7280);
  text-align: center;
  font-variant-numeric: tabular-nums;
}
.sp-st-name {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.sp-st-group {
  flex-shrink: 0;
  max-width: 110px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: 11.5px;
  color: var(--sp-ink-muted, #6b7280);
}
.sp-st-count {
  flex-shrink: 0;
  min-width: 42px;
  text-align: right;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
}
.sp-st-time {
  flex-shrink: 0;
  font-size: 11.5px;
  color: var(--sp-ink-muted, #6b7280);
  font-variant-numeric: tabular-nums;
}
.sp-st-stale-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  flex-wrap: wrap;
}
.sp-st-stale-actions {
  display: flex;
  gap: 6px;
}
.sp-st-stale-list {
  display: flex;
  flex-direction: column;
  max-height: 320px;
  overflow-y: auto;
}
.sp-st-stale-row {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 6px 4px;
  font-size: 12.5px;
  border-bottom: 1px dashed rgba(128, 128, 128, 0.18);
  cursor: pointer;
  color: var(--sp-ink, #1f2937);
}
.sp-st-stale-row input {
  flex-shrink: 0;
  accent-color: var(--sp-accent, #0f766e);
}
.sp-st-empty {
  margin: 6px 0;
  font-size: 12.5px;
  color: var(--sp-ink-muted, #6b7280);
}
@media (max-width: 720px) {
  .sp-st-cards {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
  .sp-st-grid {
    grid-template-columns: 1fr;
  }
}
</style>
