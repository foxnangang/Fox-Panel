<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { NButton, NProgress, useMessage } from 'naive-ui'
import { deleteMusic, getMusicList, uploadMusic, type MusicItem } from '@/api/panel/music'
import { useAuthStore } from '@/store'
import { t } from '@/locales'

const ms = useMessage()
const authStore = useAuthStore()

const list = ref<MusicItem[]>([])
const dir = ref('')
const loading = ref(false)
const uploading = ref(false)
const progress = ref(0)
const fileInput = ref<HTMLInputElement | null>(null)

const totalSize = computed(() => list.value.reduce((n, i) => n + i.size, 0))

function formatSize(bytes: number) {
  if (bytes < 1024)
    return `${bytes} B`
  if (bytes < 1024 * 1024)
    return `${(bytes / 1024).toFixed(1)} KB`
  return `${(bytes / 1024 / 1024).toFixed(1)} MB`
}

async function refresh() {
  if (!authStore.token)
    return
  loading.value = true
  try {
    const res = await getMusicList()
    list.value = res.data?.list || []
    dir.value = res.data?.dir || ''
  }
  catch {
    list.value = []
  }
  finally {
    loading.value = false
  }
}

function pickFiles() {
  fileInput.value?.click()
}

async function onFilesPicked(e: Event) {
  const input = e.target as HTMLInputElement
  const files = Array.from(input.files || [])
  input.value = ''
  if (!files.length)
    return
  const audioFiles = files.filter(f => /\.(mp3|m4a|aac|wav|ogg|flac|opus)$/i.test(f.name))
  if (!audioFiles.length) {
    ms.error(t('apps.musicManager.onlyAudio'))
    return
  }
  uploading.value = true
  progress.value = 0
  try {
    const res = await uploadMusic(audioFiles, p => (progress.value = p))
    const saved = res.data?.saved?.length || 0
    const errFiles = res.data?.errFiles || []
    if (saved)
      ms.success(t('apps.musicManager.uploadSuccess', { n: saved }))
    if (errFiles.length)
      ms.warning(t('apps.musicManager.uploadSkipped', { n: errFiles.length, files: errFiles.join('、') }))
    await refresh()
  }
  catch {
    ms.error(t('apps.musicManager.uploadFailed'))
  }
  finally {
    uploading.value = false
    progress.value = 0
  }
}

async function remove(item: MusicItem) {
  try {
    await deleteMusic([item.name])
    ms.success(t('apps.musicManager.deleted'))
    await refresh()
  }
  catch {
    ms.error(t('apps.musicManager.deleteFailed'))
  }
}

onMounted(refresh)
</script>

<template>
  <div class="sp-music-manager">
    <div class="sp-mm-head">
      <div>
        <p class="sp-mm-title">
          {{ t('apps.musicManager.title') }}
        </p>
        <p class="sp-mm-sub">
          {{ t('apps.musicManager.subtitle', { n: list.length, size: formatSize(totalSize) }) }}
        </p>
      </div>
      <div class="sp-mm-actions">
        <NButton size="small" secondary :disabled="loading" @click="refresh">
          {{ t('apps.musicManager.refresh') }}
        </NButton>
        <NButton size="small" type="primary" :loading="uploading" @click="pickFiles">
          {{ t('apps.musicManager.upload') }}
        </NButton>
        <input
          ref="fileInput"
          type="file"
          accept=".mp3,.m4a,.aac,.wav,.ogg,.flac,.opus,audio/*"
          multiple
          hidden
          @change="onFilesPicked"
        >
      </div>
    </div>

    <NProgress
      v-if="uploading"
      type="line"
      :percentage="progress"
      :height="4"
      :show-indicator="false"
      class="sp-mm-progress"
    />

    <p class="sp-mm-hint">
      {{ t('apps.musicManager.hint') }}
      <span v-if="dir" class="sp-mm-dir">{{ dir }}</span>
    </p>

    <div v-if="list.length" class="sp-mm-list">
      <div v-for="item in list" :key="item.name" class="sp-mm-row">
        <span class="sp-mm-index">
          <svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.3" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
            <path d="M6 12.5V4l7-1.5v8.5" />
            <circle cx="4.2" cy="12.6" r="1.9" />
            <circle cx="11.2" cy="11.2" r="1.9" />
          </svg>
        </span>
        <span class="sp-mm-name" :title="item.name">{{ item.name }}</span>
        <span class="sp-mm-size">{{ formatSize(item.size) }}</span>
        <NButton size="tiny" quaternary type="error" @click="remove(item)">
          {{ t('apps.musicManager.delete') }}
        </NButton>
      </div>
    </div>
    <p v-else-if="!loading" class="sp-mm-empty">
      {{ t('apps.musicManager.empty') }}
    </p>
  </div>
</template>

<style scoped>
.sp-music-manager {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.sp-mm-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
}

.sp-mm-title {
  margin: 0;
  font-size: 14px;
  font-weight: 500;
  color: var(--sp-ink, #1f2937);
}

.sp-mm-sub {
  margin: 4px 0 0;
  font-size: 12px;
  color: var(--sp-ink-muted, #6b7280);
}

.sp-mm-actions {
  display: flex;
  align-items: center;
  gap: 8px;
}

.sp-mm-progress {
  width: 100%;
}

.sp-mm-hint {
  margin: 0;
  font-size: 11.5px;
  line-height: 1.7;
  color: var(--sp-ink-muted, #6b7280);
}

.sp-mm-dir {
  font-family: var(--font-mono, monospace);
  opacity: 0.8;
}

.sp-mm-list {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.sp-mm-row {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 7px 10px;
  border-radius: var(--border-radius-md, 8px);
  background: var(--sp-surface-subtle, rgba(0, 0, 0, 0.035));
}

.sp-mm-index {
  display: inline-flex;
  color: var(--sp-ink-muted, #6b7280);
  flex: 0 0 auto;
}

.sp-mm-index svg {
  width: 13px;
  height: 13px;
}

.sp-mm-name {
  flex: 1;
  min-width: 0;
  font-size: 12.5px;
  overflow: hidden;
  white-space: nowrap;
  text-overflow: ellipsis;
}

.sp-mm-size {
  font-size: 11.5px;
  color: var(--sp-ink-muted, #6b7280);
  font-family: var(--font-mono, monospace);
  flex: 0 0 auto;
}

.sp-mm-empty {
  margin: 0;
  padding: 24px 0;
  text-align: center;
  font-size: 12.5px;
  color: var(--sp-ink-muted, #6b7280);
}
</style>
