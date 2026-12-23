<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { NButton, NInput, NInputNumber, NSpin, NSwitch, useDialog, useMessage } from 'naive-ui'
import {
  deleteBackupFile,
  downloadBackupFile,
  getBackupJob,
  runBackupJob,
  setBackupJobConfig,
  type BackupFile,
  type BackupJobData,
} from '@/api/panel/backupJob'

const ms = useMessage()
const dialog = useDialog()

const loading = ref(false)
const saving = ref(false)
const running = ref(false)
const downloading = ref('')
const data = ref<BackupJobData | null>(null)

const enabled = ref(false)
const scheduleHour = ref(3)
const keep = ref(7)
const remoteUrl = ref('')
const remoteToken = ref('')
const clearToken = ref(false)

const files = computed<BackupFile[]>(() => data.value?.files || [])
const status = computed(() => data.value?.status)
const hasRemoteToken = computed(() => Boolean(data.value?.hasRemoteToken))

function fmtSize(bytes: number) {
  if (bytes < 1024)
    return `${bytes} B`
  if (bytes < 1024 * 1024)
    return `${(bytes / 1024).toFixed(1)} KB`
  return `${(bytes / 1024 / 1024).toFixed(1)} MB`
}

function fmtTime(msTs: number) {
  if (!msTs)
    return '—'
  const d = new Date(msTs)
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`
}

function syncForm() {
  const cfg = data.value?.config
  if (!cfg)
    return
  enabled.value = cfg.enabled
  scheduleHour.value = cfg.scheduleHour
  keep.value = cfg.keep
  remoteUrl.value = cfg.remoteUrl || ''
  remoteToken.value = ''
  clearToken.value = false
}

async function refresh() {
  loading.value = true
  try {
    const res = await getBackupJob()
    if (res.code === 0 && res.data) {
      data.value = res.data
      syncForm()
    }
    else {
      ms.error(res.msg || '加载失败')
    }
  }
  catch {
    ms.error('加载自动备份配置失败')
  }
  finally {
    loading.value = false
  }
}

async function save() {
  saving.value = true
  try {
    const res = await setBackupJobConfig({
      enabled: enabled.value,
      scheduleHour: scheduleHour.value,
      keep: keep.value,
      remoteUrl: remoteUrl.value.trim(),
      remoteToken: remoteToken.value.trim(),
      clearToken: clearToken.value,
    })
    if (res.code === 0) {
      ms.success('自动备份配置已保存')
      await refresh()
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
    const res = await runBackupJob()
    if (res.code === 0 && res.data) {
      if (res.data.remoteErr)
        ms.warning(`本地备份完成（${res.data.file}），但远端同步失败：${res.data.remoteErr}`)
      else if (res.data.remote)
        ms.success(`备份完成并已同步到远端：${res.data.file}`)
      else
        ms.success(`备份完成：${res.data.file}`)
      await refresh()
    }
    else {
      ms.error(res.msg || '备份失败')
    }
  }
  catch {
    ms.error('备份失败')
  }
  finally {
    running.value = false
  }
}

async function download(file: BackupFile) {
  if (downloading.value)
    return
  downloading.value = file.name
  try {
    const blob = await downloadBackupFile(file.name)
    if (!(blob instanceof Blob) || blob.type.includes('json')) {
      ms.error('下载失败')
      return
    }
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = file.name
    document.body.appendChild(a)
    a.click()
    a.remove()
    URL.revokeObjectURL(url)
  }
  catch {
    ms.error('下载失败')
  }
  finally {
    downloading.value = ''
  }
}

function confirmDelete(file: BackupFile) {
  dialog.warning({
    title: '删除备份',
    content: `确认删除备份文件「${file.name}」？`,
    positiveText: '删除',
    negativeText: '取消',
    onPositiveClick: async () => {
      try {
        const res = await deleteBackupFile(file.name)
        if (res.code === 0) {
          ms.success('已删除')
          await refresh()
        }
        else {
          ms.error(res.msg || '删除失败')
        }
      }
      catch {
        ms.error('删除失败')
      }
    },
  })
}

onMounted(refresh)
</script>

<template>
  <div class="sp-backup">
    <div class="sp-bk-head">
      <div>
        <p class="sp-bk-title">
          自动备份与远端同步
        </p>
        <p class="sp-bk-sub">
          每天定时把全部站点、图标、样式导出为备份 ZIP 保存在服务器本地（保留最近 N 份）；也可推送到另一台 Fox-Panel（如家里 NAS）。
        </p>
      </div>
      <div class="sp-bk-actions">
        <NButton size="small" secondary :disabled="loading" @click="refresh">
          刷新
        </NButton>
        <NButton size="small" type="primary" :loading="running" @click="runNow">
          立即备份
        </NButton>
      </div>
    </div>

    <div v-if="loading && !data" class="sp-bk-loading">
      <NSpin size="small" />
    </div>

    <template v-else>
      <div class="sp-bk-config">
        <div class="sp-bk-row">
          <span class="sp-bk-label">启用每日自动备份</span>
          <NSwitch v-model:value="enabled" size="small" />
        </div>
        <div class="sp-bk-row">
          <span class="sp-bk-label">每天执行时间（0-23 点）</span>
          <NInputNumber v-model:value="scheduleHour" size="small" :min="0" :max="23" style="width: 110px;" />
        </div>
        <div class="sp-bk-row">
          <span class="sp-bk-label">本地保留份数</span>
          <NInputNumber v-model:value="keep" size="small" :min="1" :max="60" style="width: 110px;" />
        </div>
        <div class="sp-bk-row">
          <span class="sp-bk-label">远端面板地址（可选）</span>
          <NInput v-model:value="remoteUrl" size="small" placeholder="例如：https://hd.foxnan.com:1666" style="max-width: 320px;" />
        </div>
        <div class="sp-bk-row">
          <span class="sp-bk-label">远端 API Key（需 backup 权限）</span>
          <NInput
            v-model:value="remoteToken"
            size="small"
            type="password"
            show-password-on="click"
            :placeholder="hasRemoteToken ? '已保存（留空保持不变）' : '粘贴远端面板创建的 API Key'"
            style="max-width: 320px;"
          />
        </div>
        <div v-if="hasRemoteToken" class="sp-bk-row">
          <span class="sp-bk-label">清除已保存的远端 Key</span>
          <NSwitch v-model:value="clearToken" size="small" />
        </div>
        <div class="sp-bk-row sp-bk-row-btn">
          <span class="sp-bk-hint">远端同步为“覆盖导入”，会用本机数据替换远端对应账号的数据。</span>
          <NButton size="small" type="primary" :loading="saving" @click="save">
            保存配置
          </NButton>
        </div>
      </div>

      <div class="sp-bk-status">
        <span>备份目录：<code>{{ data?.dir }}</code></span>
        <span v-if="status?.lastAt">上次备份：{{ fmtTime(status.lastAt) }}（{{ status.lastFile || '—' }}）</span>
        <span v-else>尚未执行过自动备份</span>
        <span v-if="status?.lastErr" class="sp-bk-err">{{ status.lastErr }}</span>
        <span v-else-if="status?.lastRemote" class="sp-bk-ok">远端同步成功：{{ status.lastRemote }}</span>
      </div>

      <section class="sp-bk-block">
        <h3 class="sp-bk-h3">
          本地备份文件（{{ files.length }}）
        </h3>
        <div v-if="files.length" class="sp-bk-list">
          <div v-for="file in files" :key="file.name" class="sp-bk-file-row">
            <span class="sp-bk-file-name" :title="file.name">{{ file.name }}</span>
            <span class="sp-bk-file-meta">{{ fmtSize(file.size) }}</span>
            <span class="sp-bk-file-meta">{{ fmtTime(file.modTime) }}</span>
            <div class="sp-bk-file-actions">
              <NButton size="tiny" secondary :loading="downloading === file.name" @click="download(file)">
                下载
              </NButton>
              <NButton size="tiny" secondary type="error" @click="confirmDelete(file)">
                删除
              </NButton>
            </div>
          </div>
        </div>
        <p v-else class="sp-bk-empty">
          还没有自动备份文件，点击「立即备份」生成第一份。
        </p>
      </section>
    </template>
  </div>
</template>

<style scoped>
.sp-backup {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.sp-bk-head {
  display: flex;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
  align-items: flex-start;
}
.sp-bk-title {
  margin: 0;
  font-size: 14px;
  font-weight: 500;
  color: var(--sp-ink, #1f2937);
}
.sp-bk-sub {
  margin: 4px 0 0;
  font-size: 12px;
  line-height: 1.6;
  color: var(--sp-ink-muted, #6b7280);
}
.sp-bk-actions {
  display: flex;
  gap: 8px;
}
.sp-bk-loading {
  display: flex;
  justify-content: center;
  padding: 28px 0;
}
.sp-bk-config {
  border: 1px solid var(--sp-border, rgba(128, 128, 128, 0.25));
  border-radius: 10px;
  padding: 10px 12px;
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.sp-bk-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  flex-wrap: wrap;
}
.sp-bk-row-btn {
  justify-content: space-between;
}
.sp-bk-label {
  font-size: 12.5px;
  color: var(--sp-ink, #1f2937);
}
.sp-bk-hint {
  font-size: 11.5px;
  color: var(--sp-ink-muted, #6b7280);
  flex: 1;
  min-width: 200px;
}
.sp-bk-status {
  display: flex;
  flex-wrap: wrap;
  gap: 6px 14px;
  font-size: 12px;
  color: var(--sp-ink-muted, #6b7280);
  line-height: 1.6;
}
.sp-bk-status code {
  font-size: 11.5px;
  padding: 1px 5px;
  border-radius: 4px;
  background: rgba(128, 128, 128, 0.14);
}
.sp-bk-err {
  color: #dc2626;
}
.sp-bk-ok {
  color: #16a34a;
}
.sp-bk-block {
  border: 1px solid var(--sp-border, rgba(128, 128, 128, 0.25));
  border-radius: 10px;
  padding: 10px 12px;
}
.sp-bk-h3 {
  margin: 0 0 8px;
  font-size: 13px;
  font-weight: 600;
  color: var(--sp-ink, #1f2937);
}
.sp-bk-list {
  display: flex;
  flex-direction: column;
  max-height: 300px;
  overflow-y: auto;
}
.sp-bk-file-row {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 6px 2px;
  font-size: 12.5px;
  border-bottom: 1px dashed rgba(128, 128, 128, 0.18);
}
.sp-bk-file-name {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: var(--sp-ink, #1f2937);
}
.sp-bk-file-meta {
  flex-shrink: 0;
  font-size: 11.5px;
  color: var(--sp-ink-muted, #6b7280);
  font-variant-numeric: tabular-nums;
}
.sp-bk-file-actions {
  display: flex;
  gap: 6px;
  flex-shrink: 0;
}
.sp-bk-empty {
  margin: 4px 0;
  font-size: 12.5px;
  color: var(--sp-ink-muted, #6b7280);
}
@media (max-width: 640px) {
  .sp-bk-file-row {
    flex-wrap: wrap;
  }
  .sp-bk-file-name {
    flex-basis: 100%;
  }
}
</style>
