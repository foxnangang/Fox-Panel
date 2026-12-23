<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { NButton, NInputNumber, NSpin, NSwitch, useMessage } from 'naive-ui'
import { getProbe, getProbeOffline, runProbe, setProbeConfig, type ProbeData, type ProbeOfflineItem } from '@/api/panel/probe'

const ms = useMessage()

const loading = ref(false)
const saving = ref(false)
const running = ref(false)
const data = ref<ProbeData | null>(null)
const offline = ref<ProbeOfflineItem[]>([])
let pollTimer: ReturnType<typeof setTimeout> | null = null

const enabled = ref(true)
const intervalMinutes = ref(15)
const timeoutMs = ref(5000)

const counts = computed(() => data.value?.counts || { online: 0, offline: 0, unknown: 0 })
const status = computed(() => data.value?.status)

function fmtTime(msTs: number) {
  if (!msTs)
    return '尚未探测'
  const d = new Date(msTs)
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}`
}

function syncForm() {
  const cfg = data.value?.config
  if (!cfg)
    return
  enabled.value = cfg.enabled
  intervalMinutes.value = cfg.intervalMinutes
  timeoutMs.value = cfg.timeoutMs
}

async function refresh() {
  loading.value = true
  try {
    const res = await getProbe()
    if (res.code === 0 && res.data) {
      data.value = res.data
      syncForm()
      const off = await getProbeOffline()
      if (off.code === 0 && off.data?.list)
        offline.value = off.data.list
    }
    else {
      ms.error(res.msg || '加载失败')
    }
  }
  catch {
    ms.error('加载探测状态失败')
  }
  finally {
    loading.value = false
  }
}

function schedulePoll() {
  if (pollTimer) {
    clearTimeout(pollTimer)
    pollTimer = null
  }
  if (data.value?.status?.running) {
    pollTimer = setTimeout(async () => {
      await refresh()
      schedulePoll()
    }, 3000)
  }
}

async function save() {
  saving.value = true
  try {
    const res = await setProbeConfig({
      enabled: enabled.value,
      intervalMinutes: intervalMinutes.value,
      timeoutMs: timeoutMs.value,
    })
    if (res.code === 0) {
      ms.success('探测配置已保存')
      await refresh()
      schedulePoll()
    }
    else {
      ms.error(res.msg || '保存失败')
    }
  }
  catch {
    ms.error('保存失败')
  }
  finally {
    saving.value = false
  }
}

async function runNow() {
  if (running.value)
    return
  running.value = true
  try {
    const res = await runProbe()
    if (res.code === 0) {
      if (res.data?.started)
        ms.success('已开始探测，请稍候刷新')
      else
        ms.info('探测正在进行中')
      await refresh()
      schedulePoll()
    }
    else {
      ms.error(res.msg || '触发失败')
    }
  }
  catch {
    ms.error('触发探测失败')
  }
  finally {
    running.value = false
  }
}

onMounted(async () => {
  await refresh()
  schedulePoll()
})

onUnmounted(() => {
  if (pollTimer)
    clearTimeout(pollTimer)
})
</script>

<template>
  <div class="sp-probe">
    <div class="sp-pb-head">
      <div>
        <p class="sp-pb-title">
          站点存活探测
        </p>
        <p class="sp-pb-sub">
          定时探测各站点是否可达并显示延迟；首页卡片右上角会显示绿/红状态点。
        </p>
      </div>
      <div class="sp-pb-actions">
        <NButton size="small" secondary :disabled="loading" @click="refresh">
          刷新
        </NButton>
        <NButton size="small" type="primary" :loading="running" @click="runNow">
          立即探测
        </NButton>
      </div>
    </div>

    <div class="sp-pb-config">
      <div class="sp-pb-row">
        <span class="sp-pb-label">启用定时探测</span>
        <NSwitch v-model:value="enabled" size="small" />
      </div>
      <div class="sp-pb-row">
        <span class="sp-pb-label">探测间隔（分钟）</span>
        <NInputNumber v-model:value="intervalMinutes" size="small" :min="1" :max="1440" :step="5" style="width: 130px;" />
      </div>
      <div class="sp-pb-row">
        <span class="sp-pb-label">超时（毫秒）</span>
        <NInputNumber v-model:value="timeoutMs" size="small" :min="1000" :max="15000" :step="1000" style="width: 130px;" />
      </div>
      <div class="sp-pb-row sp-pb-row-btn">
        <NButton size="small" type="primary" :loading="saving" @click="save">
          保存配置
        </NButton>
      </div>
    </div>

    <div class="sp-pb-cards">
      <div class="sp-pb-card">
        <span class="sp-pb-num is-online">{{ counts.online }}</span>
        <span class="sp-pb-card-label">在线</span>
      </div>
      <div class="sp-pb-card">
        <span class="sp-pb-num is-offline">{{ counts.offline }}</span>
        <span class="sp-pb-card-label">离线</span>
      </div>
      <div class="sp-pb-card">
        <span class="sp-pb-num">{{ counts.unknown }}</span>
        <span class="sp-pb-card-label">未探测</span>
      </div>
      <div class="sp-pb-card sp-pb-card-wide">
        <span class="sp-pb-status">
          <NSpin v-if="status?.running" size="small" />
          <template v-if="status?.running">
            正在探测...
          </template>
          <template v-else>
            最近完成：{{ fmtTime(status?.finishedAt || 0) }}
            <template v-if="status?.total">
              （{{ status.online }} 在线 / {{ status.offline }} 离线，用时 {{ status.durationMs }}ms）
            </template>
          </template>
        </span>
      </div>
    </div>

    <section class="sp-pb-block">
      <h3 class="sp-pb-h3">
        离线站点（{{ offline.length }}）
      </h3>
      <div v-if="offline.length" class="sp-pb-list">
        <div v-for="it in offline" :key="it.id" class="sp-pb-offline-row">
          <span class="sp-pb-name" :title="it.url">{{ it.title }}</span>
          <span class="sp-pb-group">{{ it.groupTitle }}</span>
          <span class="sp-pb-url" :title="it.url">{{ it.url }}</span>
          <span class="sp-pb-time">{{ fmtTime(it.probeCheckedAt) }}</span>
        </div>
      </div>
      <p v-else class="sp-pb-empty">
        暂无离线站点。
      </p>
    </section>
  </div>
</template>

<style scoped>
.sp-probe {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.sp-pb-head {
  display: flex;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
  align-items: flex-start;
}
.sp-pb-title {
  margin: 0;
  font-size: 14px;
  font-weight: 500;
  color: var(--sp-ink, #1f2937);
}
.sp-pb-sub {
  margin: 4px 0 0;
  font-size: 12px;
  color: var(--sp-ink-muted, #6b7280);
}
.sp-pb-actions {
  display: flex;
  gap: 8px;
}
.sp-pb-config {
  border: 1px solid var(--sp-border, rgba(128, 128, 128, 0.25));
  border-radius: 10px;
  padding: 10px 12px;
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.sp-pb-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
}
.sp-pb-row-btn {
  justify-content: flex-end;
}
.sp-pb-label {
  font-size: 12.5px;
  color: var(--sp-ink, #1f2937);
}
.sp-pb-cards {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 10px;
}
.sp-pb-card {
  display: flex;
  flex-direction: column;
  gap: 4px;
  padding: 10px 12px;
  border-radius: 10px;
  border: 1px solid var(--sp-border, rgba(128, 128, 128, 0.25));
}
.sp-pb-card-wide {
  grid-column: 1 / -1;
}
.sp-pb-num {
  font-size: 20px;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
  color: var(--sp-ink, #1f2937);
}
.sp-pb-num.is-online {
  color: #16a34a;
}
.sp-pb-num.is-offline {
  color: #dc2626;
}
.sp-pb-card-label {
  font-size: 12px;
  color: var(--sp-ink-muted, #6b7280);
}
.sp-pb-status {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 12.5px;
  color: var(--sp-ink-muted, #6b7280);
}
.sp-pb-block {
  border: 1px solid var(--sp-border, rgba(128, 128, 128, 0.25));
  border-radius: 10px;
  padding: 10px 12px;
}
.sp-pb-h3 {
  margin: 0 0 8px;
  font-size: 13px;
  font-weight: 600;
  color: var(--sp-ink, #1f2937);
}
.sp-pb-list {
  display: flex;
  flex-direction: column;
  max-height: 300px;
  overflow-y: auto;
}
.sp-pb-offline-row {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 5px 2px;
  font-size: 12.5px;
  border-bottom: 1px dashed rgba(128, 128, 128, 0.18);
}
.sp-pb-name {
  flex: 0 0 120px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: var(--sp-ink, #1f2937);
}
.sp-pb-group {
  flex: 0 0 90px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: var(--sp-ink-muted, #6b7280);
  font-size: 11.5px;
}
.sp-pb-url {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: var(--sp-ink-muted, #6b7280);
  font-size: 11.5px;
}
.sp-pb-time {
  flex-shrink: 0;
  color: var(--sp-ink-muted, #6b7280);
  font-size: 11.5px;
  font-variant-numeric: tabular-nums;
}
.sp-pb-empty {
  margin: 4px 0;
  font-size: 12.5px;
  color: var(--sp-ink-muted, #6b7280);
}
@media (max-width: 640px) {
  .sp-pb-offline-row {
    flex-wrap: wrap;
  }
  .sp-pb-url {
    flex-basis: 100%;
  }
}
</style>
