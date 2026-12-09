<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { NDropdown } from 'naive-ui'
import { getMusicList, type MusicItem } from '@/api/panel/music'
import { useAuthStore } from '@/store'
import { t } from '@/locales'

const authStore = useAuthStore()

const audioRef = ref<HTMLAudioElement | null>(null)
const list = ref<MusicItem[]>([])
const currentIndex = ref(-1)
const playing = ref(false)
const loading = ref(false)
const currentTime = ref(0)
const duration = ref(0)
const muted = ref(false)
const volume = ref(1)
const listOpen = ref(false)
const STORE_KEY = 'sp-music-state'

const hasList = computed(() => list.value.length > 0)
const current = computed<MusicItem | null>(() => (currentIndex.value >= 0 ? list.value[currentIndex.value] || null : null))
const displayTitle = computed(() => {
  if (!current.value)
    return t('musicPlayer.noTrack')
  return current.value.name.replace(/\.(mp3|m4a|aac|wav|ogg|flac|opus)$/i, '')
})

const playlistOptions = computed(() => {
  if (!hasList.value)
    return [{ label: t('musicPlayer.empty'), key: '__empty', disabled: true }]
  return list.value.map((item, idx) => ({
    label: `${idx + 1}. ${item.name.replace(/\.(mp3|m4a|aac|wav|ogg|flac|opus)$/i, '')}`,
    key: item.name,
  }))
})

const progressPercent = computed(() => {
  if (!duration.value)
    return 0
  return Math.min(100, (currentTime.value / duration.value) * 100)
})

function formatTime(sec: number) {
  if (!Number.isFinite(sec) || sec <= 0)
    return '00:00'
  const m = Math.floor(sec / 60)
  const s = Math.floor(sec % 60)
  return `${String(m).padStart(2, '0')}:${String(s).padStart(2, '0')}`
}

function persist() {
  try {
    localStorage.setItem(STORE_KEY, JSON.stringify({
      name: current.value?.name || '',
      position: currentTime.value || 0,
      volume: volume.value,
      muted: muted.value,
    }))
  }
  catch {
    // 忽略存储异常
  }
}

function readPersisted() {
  try {
    const raw = localStorage.getItem(STORE_KEY)
    return raw ? JSON.parse(raw) as { name?: string, position?: number, volume?: number, muted?: boolean } : null
  }
  catch {
    return null
  }
}

async function loadList(restore = true) {
  if (!authStore.token)
    return
  loading.value = true
  try {
    const res = await getMusicList()
    list.value = res.data?.list || []
    if (restore && hasList.value) {
      const saved = readPersisted()
      if (saved?.volume !== undefined)
        volume.value = saved.volume
      if (saved?.muted !== undefined)
        muted.value = saved.muted
      const idx = saved?.name ? list.value.findIndex(i => i.name === saved.name) : -1
      currentIndex.value = idx >= 0 ? idx : 0
      // 等音频元素就绪后再定位
      const pos = Number(saved?.position) || 0
      if (pos > 0 && idx >= 0) {
        setTimeout(() => {
          if (audioRef.value && Number.isFinite(pos))
            audioRef.value.currentTime = pos
        }, 300)
      }
    }
  }
  catch {
    list.value = []
  }
  finally {
    loading.value = false
  }
}

function syncVolume() {
  if (!audioRef.value)
    return
  audioRef.value.volume = volume.value
  audioRef.value.muted = muted.value
}

function play() {
  const el = audioRef.value
  if (!el)
    return
  syncVolume()
  el.play().then(() => {
    playing.value = true
  }).catch(() => {
    playing.value = false
  })
}

function pause() {
  audioRef.value?.pause()
  playing.value = false
  persist()
}

function toggle() {
  if (playing.value)
    pause()
  else
    play()
}

function playIndex(idx: number) {
  if (idx < 0 || idx >= list.value.length)
    return
  currentIndex.value = idx
  currentTime.value = 0
  duration.value = 0
  playing.value = false
  // src 变化后由 watch 触发 play
  setTimeout(() => play(), 120)
}

function next() {
  if (!hasList.value)
    return
  playIndex((currentIndex.value + 1) % list.value.length)
}

function prev() {
  if (!hasList.value)
    return
  playIndex((currentIndex.value - 1 + list.value.length) % list.value.length)
}

function onEnded() {
  next()
}

function onTimeUpdate() {
  if (!audioRef.value)
    return
  currentTime.value = audioRef.value.currentTime
}

function onLoadedMetadata() {
  if (!audioRef.value)
    return
  duration.value = audioRef.value.duration
}

function seekByEvent(e: MouseEvent) {
  const el = audioRef.value
  const target = e.currentTarget as HTMLElement | null
  if (!el || !target || !duration.value)
    return
  const rect = target.getBoundingClientRect()
  const ratio = Math.min(1, Math.max(0, (e.clientX - rect.left) / rect.width))
  el.currentTime = ratio * duration.value
  currentTime.value = el.currentTime
}

function toggleMute() {
  muted.value = !muted.value
  syncVolume()
  persist()
}

function onSelect(key: string) {
  if (key === '__empty')
    return
  const idx = list.value.findIndex(i => i.name === key)
  if (idx >= 0)
    playIndex(idx)
  listOpen.value = false
}

watch(current, (val) => {
  const el = audioRef.value
  if (!el || !val)
    return
  el.src = val.url
  el.load()
})

let saveTimer: number | undefined
onMounted(() => {
  if (!authStore.token)
    return
  loadList(true)
  saveTimer = window.setInterval(() => {
    if (playing.value)
      persist()
  }, 5000)
})

onBeforeUnmount(() => {
  if (saveTimer)
    window.clearInterval(saveTimer)
  persist()
})
</script>

<template>
  <div v-if="authStore.token" class="sp-music" :class="{ 'is-playing': playing }">
    <audio
      ref="audioRef"
      preload="metadata"
      @play="playing = true"
      @pause="playing = false"
      @ended="onEnded"
      @timeupdate="onTimeUpdate"
      @loadedmetadata="onLoadedMetadata"
    />
    <button
      type="button"
      class="sp-music-btn"
      :aria-label="t('musicPlayer.prev')"
      :disabled="!hasList"
      @click="prev"
    >
      <svg viewBox="0 0 16 16" fill="currentColor" aria-hidden="true"><path d="M4 3h1.6v10H4zM12 3v10L6.2 8z" /></svg>
    </button>
    <button
      type="button"
      class="sp-music-play"
      :aria-label="playing ? t('musicPlayer.pause') : t('musicPlayer.play')"
      :disabled="!hasList"
      @click="toggle"
    >
      <svg v-if="!playing" viewBox="0 0 16 16" fill="currentColor" aria-hidden="true"><path d="M5 3l8 5-8 5z" /></svg>
      <svg v-else viewBox="0 0 16 16" fill="currentColor" aria-hidden="true"><path d="M4 3h3v10H4zM9 3h3v10H9z" /></svg>
    </button>
    <button
      type="button"
      class="sp-music-btn"
      :aria-label="t('musicPlayer.next')"
      :disabled="!hasList"
      @click="next"
    >
      <svg viewBox="0 0 16 16" fill="currentColor" aria-hidden="true"><path d="M10.4 3H12v10h-1.6zM4 3v10l5.8-5z" /></svg>
    </button>

    <div class="sp-music-meta">
      <span class="sp-music-title-text" :title="displayTitle">{{ displayTitle }}</span>
      <span class="sp-music-status">
        {{ playing ? t('musicPlayer.playingStatus') : t('musicPlayer.pausedStatus') }}
        <span class="sp-music-time">{{ formatTime(currentTime) }}</span>
      </span>
    </div>

    <button
      type="button"
      class="sp-music-btn"
      :aria-label="muted ? t('musicPlayer.unmute') : t('musicPlayer.mute')"
      @click="toggleMute"
    >
      <svg v-if="!muted" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M2 6h2.6L8 3.2v9.6L4.6 10H2z" /><path d="M11 5.6a3.6 3.6 0 0 1 0 4.8" /></svg>
      <svg v-else viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M2 6h2.6L8 3.2v9.6L4.6 10H2z" /><path d="m11 6 3 4M14 6l-3 4" /></svg>
    </button>

    <NDropdown
      trigger="click"
      placement="bottom-end"
      :options="playlistOptions"
      :show="listOpen"
      @select="onSelect"
      @clickoutside="listOpen = false"
    >
      <button type="button" class="sp-music-btn" :aria-label="t('musicPlayer.playlist')" @click="listOpen = !listOpen">
        <svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linecap="round" aria-hidden="true"><path d="M2.5 4h11M2.5 8h11M2.5 12h7" /></svg>
      </button>
    </NDropdown>

    <div class="sp-music-progress" role="presentation" @click="seekByEvent">
      <div class="sp-music-progress-fill" :style="{ width: `${progressPercent}%` }" />
    </div>
  </div>
</template>

<style scoped>
.sp-music {
  position: relative;
  display: flex;
  align-items: center;
  gap: 4px;
  width: 300px;
  height: 40px;
  padding: 0 8px;
  border-radius: 999px;
  background: rgba(17, 24, 39, 0.42);
  border: 0.5px solid rgba(255, 255, 255, 0.2);
  backdrop-filter: var(--sp-search-surface-blur, blur(12px));
  color: var(--sp-search-surface-ink, #fff);
  user-select: none;
}

.sp-music-btn {
  width: 24px;
  height: 24px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border: 0;
  border-radius: 50%;
  background: transparent;
  color: inherit;
  opacity: 0.72;
  cursor: pointer;
  padding: 0;
}

.sp-music-btn:hover {
  opacity: 1;
}

.sp-music-btn:disabled {
  opacity: 0.3;
  cursor: default;
}

.sp-music-btn svg {
  width: 12px;
  height: 12px;
}

.sp-music-play {
  width: 30px;
  height: 30px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border: 1px solid rgba(255, 255, 255, 0.42);
  border-radius: 50%;
  background: rgba(255, 255, 255, 0.14);
  color: inherit;
  cursor: pointer;
  padding: 0;
  flex: 0 0 auto;
}

.sp-music-play:hover {
  background: rgba(255, 255, 255, 0.32);
}

.sp-music-play svg {
  width: 12px;
  height: 12px;
}

.sp-music-meta {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  justify-content: center;
  gap: 1px;
  flex: 1;
  min-width: 0;
  padding: 0 4px;
}

.sp-music-title-text {
  max-width: 100%;
  overflow: hidden;
  white-space: nowrap;
  text-overflow: ellipsis;
  font-size: 12.5px;
  line-height: 1.25;
}

.sp-music-status {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  font-size: 10.5px;
  line-height: 1.2;
  opacity: 0.72;
}

.sp-music-time {
  font-family: var(--font-mono, monospace);
  font-size: 10.5px;
}

.sp-music-progress {
  position: absolute;
  left: 10px;
  right: 10px;
  bottom: 3px;
  height: 2px;
  border-radius: 999px;
  background: rgba(255, 255, 255, 0.18);
  cursor: pointer;
  opacity: 0;
  transition: opacity 160ms ease;
}

.sp-music:hover .sp-music-progress,
.sp-music.is-playing .sp-music-progress {
  opacity: 1;
}

.sp-music-progress-fill {
  height: 100%;
  border-radius: 999px;
  background: currentColor;
  opacity: 0.85;
}
</style>
