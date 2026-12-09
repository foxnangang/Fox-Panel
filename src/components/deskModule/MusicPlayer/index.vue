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
const currentTime = ref(0)
const duration = ref(0)
const volume = ref(1)
const muted = ref(false)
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
  if (audioRef.value)
    currentTime.value = audioRef.value.currentTime
}

function onLoadedMetadata() {
  if (audioRef.value)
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
      class="sp-music-cover"
      :aria-label="playing ? t('musicPlayer.pause') : t('musicPlayer.play')"
      :disabled="!hasList"
      @click="toggle"
    >
      <svg v-if="!playing" viewBox="0 0 24 24" fill="currentColor" aria-hidden="true"><path d="M8 5.2v13.6L19 12z" /></svg>
      <svg v-else viewBox="0 0 24 24" fill="currentColor" aria-hidden="true"><rect x="7" y="5" width="3.4" height="14" rx="1" /><rect x="13.6" y="5" width="3.4" height="14" rx="1" /></svg>
    </button>

    <NDropdown
      trigger="click"
      placement="bottom-end"
      :options="playlistOptions"
      :show="listOpen"
      @select="onSelect"
      @clickoutside="listOpen = false"
    >
      <button type="button" class="sp-music-meta" @click="listOpen = !listOpen">
        <span class="sp-music-title">{{ displayTitle }}</span>
        <span class="sp-music-status">
          {{ playing ? t('musicPlayer.playingStatus') : t('musicPlayer.pausedStatus') }}
          <span class="sp-music-time">{{ formatTime(currentTime) }}</span>
        </span>
      </button>
    </NDropdown>

    <button type="button" class="sp-music-skip" :aria-label="t('musicPlayer.prev')" :disabled="!hasList" @click="prev">
      <svg viewBox="0 0 24 24" fill="currentColor" aria-hidden="true"><path d="M7 5h2.2v14H7zM18.6 5v14L9.6 12z" /></svg>
    </button>
    <button type="button" class="sp-music-skip" :aria-label="t('musicPlayer.next')" :disabled="!hasList" @click="next">
      <svg viewBox="0 0 24 24" fill="currentColor" aria-hidden="true"><path d="M14.8 5H17v14h-2.2zM5.4 5v14L14.4 12z" /></svg>
    </button>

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
  gap: 3px;
  width: calc(var(--sp-topbar-h, 42px) * 5.5 + var(--sp-topbar-inset, 5px) * 2);
  height: var(--sp-topbar-h, 42px);
  padding: var(--sp-topbar-inset, 5px);
  border-radius: var(--sp-ui-radius, 999px);
  border: none;
  background-color: var(--sp-search-surface-bg);
  backdrop-filter: var(--sp-search-surface-blur);
  box-shadow: var(--sp-control-rest-shadow, none);
  color: var(--sp-search-surface-ink, currentColor);
  box-sizing: border-box;
  user-select: none;
  transition: background-color var(--sp-dur-fast, 160ms) var(--sp-ease, ease);
}

.sp-music:hover {
  background-color: var(--sp-search-surface-bg-hover, var(--sp-search-surface-bg));
}

.sp-music-cover {
  width: 34px;
  height: 34px;
  flex: 0 0 auto;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border: 1px solid currentColor;
  border-radius: 50%;
  background: transparent;
  color: inherit;
  opacity: 0.72;
  cursor: pointer;
  padding: 0;
}

.sp-music-cover:hover {
  opacity: 1;
}

.sp-music-cover:disabled {
  opacity: 0.3;
  cursor: default;
}

.sp-music-cover svg {
  width: 15px;
  height: 15px;
}

.sp-music-meta {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  justify-content: center;
  gap: 1px;
  flex: 1;
  min-width: 0;
  padding: 0 2px;
  border: 0;
  background: transparent;
  color: inherit;
  cursor: pointer;
  text-align: left;
}

.sp-music-title {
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
  opacity: 0.7;
}

.sp-music-time {
  font-family: var(--font-mono, monospace);
  font-size: 10.5px;
}

.sp-music-skip {
  width: 22px;
  height: 22px;
  flex: 0 0 auto;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border: 0;
  border-radius: 50%;
  background: transparent;
  color: inherit;
  opacity: 0.7;
  cursor: pointer;
  padding: 0;
}

.sp-music-skip:hover {
  opacity: 1;
}

.sp-music-skip:disabled {
  opacity: 0.28;
  cursor: default;
}

.sp-music-skip svg {
  width: 12px;
  height: 12px;
}

.sp-music-progress {
  position: absolute;
  left: 12px;
  right: 12px;
  bottom: 2px;
  height: 1.5px;
  border-radius: 999px;
  background: currentColor;
  opacity: 0.12;
  cursor: pointer;
}

.sp-music-progress-fill {
  height: 100%;
  border-radius: 999px;
  background: currentColor;
  opacity: 0.75;
}

.sp-music:hover .sp-music-progress {
  opacity: 0.2;
}
</style>
