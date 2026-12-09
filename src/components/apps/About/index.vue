<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { NButton, NModal, useMessage } from 'naive-ui'
import { useI18n } from 'vue-i18n'
import type { UpdateCheckResult } from '@/api/system/about'
import { applyUpdate, checkUpdate, get as getAboutInfo } from '@/api/system/about'
import { useAppStore, useAuthStore } from '@/store'
import { PANEL_SLOGAN_MAX_LENGTH, sanitizeSloganText } from '@/utils/slogan'
import srcGithub from '@/assets/about_image/github.png'
import srcTelegram from '@/assets/about_image/telegram.svg'
import srcMarket from '@/assets/about_image/market.svg'
import srcOpenWrt from '@/assets/about_image/openwrt.svg'
import srcLinux from '@/assets/about_image/linux-color.svg'
import srcLinuxLight from '@/assets/about_image/linux-color-light.svg'
import srcDocker from '@/assets/about_image/docker.svg'

interface ParsedNoteLine {
  kind: 'quote' | 'item' | 'subitem' | 'text'
  lead?: string
  body: string
}

const { t } = useI18n()
const ms = useMessage()
const appStore = useAppStore()
const authStore = useAuthStore()
const effectivePanelSlogan = computed(() =>
  sanitizeSloganText(appStore.panelSlogan, PANEL_SLOGAN_MAX_LENGTH) || t('apps.about.slogan'),
)

const versionName = ref('1.0.2')
const runtimeEnv = ref('')
const osRelease = ref('')
const archLabel = ref('')
const canSelfUpdate = ref(false)

const checkingUpdate = ref(false)
const updateModalShow = ref(false)
const updateInfo = ref<UpdateCheckResult | null>(null)
const updating = ref(false)
const updateStage = ref<'idle' | 'downloading' | 'restarting'>('idle')

let pollTimer: ReturnType<typeof setTimeout> | null = null

const isAdmin = computed(() => Number(authStore.userInfo?.role) === 1)

const thisDeviceVersion = computed(() =>
  [osRelease.value.trim(), archLabel.value.trim()].filter(Boolean).join(' · '),
)

const canExecuteSelfUpdate = computed(() =>
  Boolean(updateInfo.value?.canSelfUpdate && isAdmin.value),
)

const platformCards = computed(() => {
  const cur = runtimeEnv.value.trim().toLowerCase()
  return [
    {
      key: 'openwrt',
      name: 'OpenWrt',
      icon: srcOpenWrt,
      iconDark: srcOpenWrt,
      requirement: 'OpenWrt 21+ · x64 / arm64',
      active: cur === 'openwrt',
    },
    {
      key: 'linux',
      name: 'Linux',
      icon: srcLinux,
      iconDark: srcLinuxLight,
      requirement: 'Ubuntu / Debian · x64 / arm64',
      active: cur === 'linux',
    },
    {
      key: 'docker',
      name: 'Docker',
      icon: srcDocker,
      iconDark: srcDocker,
      requirement: 'Linux · x64 / arm64',
      active: cur === 'docker',
    },
  ]
})

function stripInlineMarkdown(raw: string): string {
  return raw
    .replace(/`([^`]+)`/g, '$1')
    .replace(/\[([^\]]+)\]\([^)]+\)/g, '$1')
    .replace(/\*\*([^*]+)\*\*/g, '$1')
    .trim()
}

const parsedReleaseLines = computed<ParsedNoteLine[]>(() => {
  const raw = (updateInfo.value?.releaseNotes || '').replace(/\r\n/g, '\n').trim()
  if (!raw)
    return []
  const out: ParsedNoteLine[] = []
  for (const line of raw.split('\n')) {
    const trimmed = line.trim()
    if (!trimmed)
      continue
    // 跳过与版本标题重复的 "## vX.XX"
    if (/^#{1,3}\s+v?\d/i.test(trimmed))
      continue
    if (trimmed.startsWith('>')) {
      const body = stripInlineMarkdown(trimmed.replace(/^>\s*/, ''))
      if (body)
        out.push({ kind: 'quote', body })
      continue
    }
    const subMatch = line.match(/^\s{2,}[-*]\s+(.*)$/)
    if (subMatch) {
      const body = stripInlineMarkdown(subMatch[1])
      if (body)
        out.push({ kind: 'subitem', body })
      continue
    }
    const itemMatch = trimmed.match(/^[-*]\s+(.*)$/)
    if (itemMatch) {
      const content = itemMatch[1].trim()
      const boldLead = content.match(/^\*\*([^*]+)\*\*[：:]?\s*(.*)$/)
      if (boldLead) {
        out.push({
          kind: 'item',
          lead: boldLead[1].trim(),
          body: stripInlineMarkdown(boldLead[2] || ''),
        })
      }
      else {
        const body = stripInlineMarkdown(content)
        if (body)
          out.push({ kind: 'item', body })
      }
      continue
    }
    const body = stripInlineMarkdown(trimmed.replace(/^#+\s*/, ''))
    if (body)
      out.push({ kind: 'text', body })
  }
  return out
})

const formattedAssetSize = computed(() => {
  const sz = updateInfo.value?.assetSize || 0
  if (sz <= 0)
    return ''
  return `${(sz / (1024 * 1024)).toFixed(1)} MB`
})

function clearPollTimer() {
  if (pollTimer !== null) {
    clearTimeout(pollTimer)
    pollTimer = null
  }
}

async function handleCheckUpdate() {
  if (checkingUpdate.value)
    return
  checkingUpdate.value = true
  try {
    const res = await checkUpdate()
    if (res.code !== 0 || !res.data) {
      ms.error(res.msg || t('apps.about.checkUpdateFailed'))
      return
    }
    const data = res.data
    if (data.currentVersion)
      versionName.value = data.currentVersion.trim()
    if (!data.hasUpdate) {
      ms.success(t('apps.about.alreadyLatest', { version: data.currentVersion || versionName.value }))
      return
    }
    updateInfo.value = data
    updateStage.value = 'idle'
    updating.value = false
    updateModalShow.value = true
  }
  catch (err: any) {
    ms.error(err?.message || t('apps.about.checkUpdateFailed'))
  }
  finally {
    checkingUpdate.value = false
  }
}

function startReconnectPoll(targetVersion: string) {
  clearPollTimer()
  let attempts = 0
  let sawDisconnect = false
  const maxAttempts = 25

  const tick = async () => {
    attempts += 1
    try {
      const res = await getAboutInfo()
      if (res.code === 0 && res.data) {
        const curVer = (res.data.versionName || '').trim()
        if (curVer === targetVersion || (sawDisconnect && curVer)) {
          ms.success(t('apps.about.updateSuccessReload', { version: curVer || targetVersion }))
          pollTimer = setTimeout(() => {
            window.location.reload()
          }, 700)
          return
        }
      }
    }
    catch {
      sawDisconnect = true
    }

    if (attempts >= maxAttempts) {
      updating.value = false
      updateStage.value = 'idle'
      ms.warning(t('apps.about.updateReconnectHint'))
      return
    }
    pollTimer = setTimeout(tick, 1200)
  }

  pollTimer = setTimeout(tick, 1500)
}

async function handleApplyUpdate() {
  if (updating.value || !canExecuteSelfUpdate.value)
    return
  updating.value = true
  updateStage.value = 'downloading'
  try {
    const res = await applyUpdate()
    if (res.code !== 0 || !res.data?.restarting) {
      updating.value = false
      updateStage.value = 'idle'
      ms.error(res.msg || t('apps.about.updateFailed'))
      return
    }
    updateStage.value = 'restarting'
    startReconnectPoll((res.data.targetVersion || updateInfo.value?.latestVersion || '').trim())
  }
  catch (err: any) {
    updating.value = false
    updateStage.value = 'idle'
    ms.error(err?.message || t('apps.about.updateFailed'))
  }
}

function handleCancelUpdate() {
  if (updating.value)
    return
  updateModalShow.value = false
}

function handleOpenReleasePage() {
  const url = updateInfo.value?.releaseUrl || '#'
  window.open(url, '_blank', 'noopener,noreferrer')
}

onMounted(async () => {
  try {
    const res = await getAboutInfo()
    if (res.code === 0 && res.data) {
      if (res.data.versionName)
        versionName.value = res.data.versionName.trim()
      if (res.data.runtimeEnv)
        runtimeEnv.value = res.data.runtimeEnv.trim().toLowerCase()
      if (res.data.osRelease)
        osRelease.value = res.data.osRelease.trim()
      if (res.data.archLabel || res.data.goArch)
        archLabel.value = (res.data.archLabel || res.data.goArch || '').trim()
      canSelfUpdate.value = Boolean(res.data.canSelfUpdate)
      appStore.setSlogans({
        panelSlogan: typeof res.data.panelSlogan === 'string' ? res.data.panelSlogan : undefined,
        extensionSlogan: typeof res.data.extensionSlogan === 'string' ? res.data.extensionSlogan : undefined,
      })
    }
  }
  catch {
    // 静默兜底：保留静态版本号与平台卡片展示
  }
})

onUnmounted(() => {
  clearPollTimer()
})
</script>

<template>
  <div class="sp-about-wrap">
    <div class="sp-about-hero">
      <div class="sp-about-logo-frame">
        <svg viewBox="0 0 512 512" width="68" height="68" fill="none" role="img" aria-label="Fox-Panel" class="sp-about-logo-img">
          <defs>
            <linearGradient id="fox-about-teal" x1="120" y1="90" x2="400" y2="430" gradientUnits="userSpaceOnUse">
              <stop offset="0%" stop-color="#14B8A6" />
              <stop offset="52%" stop-color="#0F766E" />
              <stop offset="100%" stop-color="#115E59" />
            </linearGradient>
          </defs>
          <rect x="16" y="16" width="480" height="480" rx="112" fill="url(#fox-about-teal)" />
          <path d="M256 402L150 262L138 118L198 166C236 152 276 152 314 166L374 118L362 262L256 402Z" fill="#FFFFFF" fill-opacity="0.96" />
        </svg>
      </div>
      <h2 class="sp-about-name">
        Fox-Panel
      </h2>
      <p class="sp-about-slogan">
        {{ effectivePanelSlogan }}
      </p>
      <div class="flex items-center gap-2 mt-1.5">
        <span class="sp-version-pill font-mono-tabular">v{{ versionName }}</span>
        <span class="sp-about-author">{{ $t('apps.about.author') }}</span>
      </div>
    </div>

    <div class="sp-platform-grid" role="list" :aria-label="$t('apps.about.runtimeEditions')">
      <div
        v-for="card in platformCards"
        :key="card.key"
        role="listitem"
        class="sp-platform-card"
        :class="{ 'is-active': card.active }"
        :title="card.active && thisDeviceVersion ? `${card.name} ${$t('apps.about.thisDeviceLabel')}${thisDeviceVersion}` : `${card.name} · ${card.requirement}`"
      >
        <img
          :src="card.icon"
          :alt="card.name"
          class="sp-platform-icon sp-platform-icon-light"
        >
        <img
          :src="card.iconDark"
          :alt="card.name"
          class="sp-platform-icon sp-platform-icon-dark"
        >
        <div class="sp-platform-body">
          <div class="sp-platform-head">
            <span class="sp-platform-name">{{ card.name }}</span>
            <span v-if="card.active && thisDeviceVersion" class="sp-platform-local">
              {{ $t('apps.about.thisDeviceLabel') }}<span class="sp-platform-local-val">{{ thisDeviceVersion }}</span>
            </span>
          </div>
          <div class="sp-platform-req">
            {{ card.requirement }}
          </div>
        </div>
      </div>
    </div>

    <div class="sp-about-divider" />

    <div class="sp-about-links">
      <a href="https://github.com/foxnangang/Fox-Panel" target="_blank" rel="noopener noreferrer" class="sp-community-chip">
        <svg class="w-4 h-4" viewBox="0 0 16 16" fill="currentColor" aria-hidden="true">
          <path d="M8 0C3.58 0 0 3.58 0 8c0 3.54 2.29 6.53 5.47 7.59.4.07.55-.17.55-.38 0-.19-.01-.82-.01-1.49-2.01.37-2.53-.49-2.69-.94-.09-.23-.48-.94-.82-1.13-.28-.15-.68-.52-.01-.53.63-.01 1.08.58 1.23.82.72 1.21 1.87.87 2.33.66.07-.52.28-.87.51-1.07-1.78-.2-3.64-.89-3.64-3.95 0-.87.31-1.59.82-2.15-.08-.2-.36-1.02.08-2.12 0 0 .67-.21 2.2.82.64-.18 1.32-.27 2-.27s1.36.09 2 .27c1.53-1.04 2.2-.82 2.2-.82.44 1.1.16 1.92.08 2.12.51.56.82 1.27.82 2.15 0 3.07-1.87 3.75-3.65 3.95.29.25.54.73.54 1.48 0 1.07-.01 1.93-.01 2.2 0 .21.15.46.55.38A8.01 8.01 0 0 0 16 8c0-4.42-3.58-8-8-8Z" />
        </svg>
        <span>{{ $t('apps.about.communityGithub') }}</span>
      </a>
      <a href="https://hot.foxnan.com/" target="_blank" rel="noopener noreferrer" class="sp-community-chip">
        <svg class="w-4 h-4" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.3" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
          <rect x="1.6" y="3.2" width="9.6" height="9.6" rx="1.6" />
          <path d="M11.2 5.6h1.6a1.6 1.6 0 0 1 1.6 1.6v4.2a1.6 1.6 0 0 1-1.6 1.6" />
          <path d="M4 6.2h4.6M4 8.6h4.6M4 11h3" />
        </svg>
        <span>{{ $t('apps.about.aiNews') }}</span>
      </a>
      <a href="https://v.foxnan.com/" target="_blank" rel="noopener noreferrer" class="sp-community-chip">
        <svg class="w-4 h-4" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.3" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
          <circle cx="8" cy="8" r="5.6" />
          <circle cx="8" cy="8" r="2" />
          <path d="M8 0.9v2.1M8 13v2.1M0.9 8h2.1M13 8h2.1" />
        </svg>
        <span>{{ $t('apps.about.aiLeads') }}</span>
      </a>
    </div>

    <div class="sp-about-cta-row">
      <a href="https://dy.foxnan.com/" target="_blank" rel="noopener noreferrer" class="sp-ai-btn is-primary">
        {{ $t('apps.about.toolKit') }}
      </a>
      <a href="https://dy.foxnan.com/down/" target="_blank" rel="noopener noreferrer" class="sp-ai-btn is-primary">
        {{ $t('apps.about.toolDouyin') }}
      </a>
      <a href="https://wx.foxnan.com/" target="_blank" rel="noopener noreferrer" class="sp-ai-btn is-primary">
        {{ $t('apps.about.toolWechat') }}
      </a>
    </div>

    <div class="sp-about-credit">
      <span class="sp-about-link">{{ $t('apps.about.creditLine') }}</span>
      <span class="mx-2 opacity-40">·</span>
      <a
        href="https://www.foxnan.com/"
        target="_blank"
        rel="noopener noreferrer"
        class="sp-about-link"
      >
        {{ $t('apps.about.authorBlog') }}
      </a>
    </div>

    <NModal
      v-model:show="updateModalShow"
      preset="card"
      transform-origin="center"
      size="small"
      class="sp-modal-card sp-update-modal"
      :title="$t('apps.about.updateModalTitle')"
      :mask-closable="!updating"
      :close-on-esc="!updating"
      :closable="!updating"
      style="width: 460px; max-width: calc(100vw - 32px);"
    >
      <div v-if="updateInfo" class="sp-update-dialog-body">
        <div class="sp-update-ver-row">
          <div class="sp-update-ver-pair">
            <span class="sp-update-ver-tag is-current font-mono-tabular">v{{ updateInfo.currentVersion }}</span>
            <span class="sp-update-ver-arrow" aria-hidden="true">→</span>
            <span class="sp-update-ver-tag is-next font-mono-tabular">v{{ updateInfo.latestVersion }}</span>
          </div>
          <span v-if="formattedAssetSize" class="sp-update-size font-mono-tabular">{{ formattedAssetSize }}</span>
        </div>

        <div class="sp-update-notes-label">
          {{ $t('apps.about.updateNotesTitle') }}
        </div>
        <div class="sp-update-notes-box">
          <template v-if="parsedReleaseLines.length > 0">
            <div
              v-for="(item, idx) in parsedReleaseLines"
              :key="idx"
              class="sp-update-note-line"
              :class="`is-${item.kind}`"
            >
              <span v-if="item.kind === 'item'" class="sp-update-note-dot" aria-hidden="true" />
              <span v-else-if="item.kind === 'subitem'" class="sp-update-note-dash" aria-hidden="true">–</span>
              <span class="sp-update-note-text">
                <strong v-if="item.lead" class="sp-update-note-lead">{{ item.lead }}{{ item.body ? '：' : '' }}</strong>{{ item.body }}
              </span>
            </div>
          </template>
          <div v-else class="sp-update-note-empty">
            {{ $t('apps.about.noReleaseNotes') }}
          </div>
        </div>

        <div v-if="updateStage !== 'idle'" class="sp-update-status-tip">
          {{ updateStage === 'restarting' ? $t('apps.about.restartingAfterUpdate') : $t('apps.about.updatingHint') }}
        </div>
        <div v-else-if="!canExecuteSelfUpdate" class="sp-update-env-tip">
          {{ $t('apps.about.dockerUpdateHint') }}
        </div>
      </div>

      <template #footer>
        <div class="sp-update-actions">
          <NButton
            v-if="canExecuteSelfUpdate"
            type="primary"
            size="small"
            :loading="updating"
            :disabled="updating"
            @click="handleApplyUpdate"
          >
            {{ updating ? $t('apps.about.updatingNow') : $t('apps.about.updateNow') }}
          </NButton>
          <NButton
            v-else
            type="primary"
            size="small"
            @click="handleOpenReleasePage"
          >
            {{ $t('apps.about.viewReleasePage') }}
          </NButton>
          <NButton
            size="small"
            secondary
            :disabled="updating"
            @click="handleCancelUpdate"
          >
            {{ $t('common.cancel') }}
          </NButton>
        </div>
      </template>
    </NModal>
  </div>
</template>

<style scoped>
.sp-about-wrap {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 16px 0;
  text-align: center;
}

.sp-about-hero {
  display: flex;
  flex-direction: column;
  align-items: center;
}

.sp-about-logo-frame {
  width: 68px;
  height: 68px;
  display: flex;
  align-items: center;
  justify-content: center;
  margin-bottom: 12px;
}

.sp-about-logo-img {
  width: 68px;
  height: 68px;
  display: block;
  object-fit: contain;
}

.sp-about-name {
  margin: 0;
  font-size: 22px;
  font-weight: 600;
  letter-spacing: -0.02em;
  color: var(--sp-ink);
}

.sp-about-slogan {
  margin: 4px 0 2px;
  font-size: 12.5px;
  font-weight: 500;
  line-height: 1.4;
  letter-spacing: 0.02em;
  color: var(--sp-ink-secondary);
}

.sp-version-pill {
  padding: 3px 11px;
  border-radius: var(--sp-ui-radius-pill);
  background-color: var(--sp-accent-tint);
  color: var(--sp-accent);
  font-size: 12px;
  font-weight: 600;
  text-decoration: none;
}

.sp-about-check-btn {
  border: none;
  background: transparent;
  padding: 2px 6px;
  border-radius: var(--sp-ui-radius-xs);
  color: var(--sp-ink-secondary);
  cursor: pointer;
  line-height: 1.4;
  transition: color var(--sp-dur-fast) var(--sp-ease), background-color var(--sp-dur-fast) var(--sp-ease);
}

.sp-about-check-btn:hover:not(:disabled) {
  color: var(--sp-accent);
  background-color: var(--sp-subtle);
}

.sp-about-check-btn:disabled {
  opacity: 0.6;
  cursor: wait;
}

.sp-platform-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 8px;
  width: 100%;
  margin-top: 14px;
}

.sp-platform-card {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 9px 10px;
  border-radius: var(--sp-ui-radius-sm);
  border: 1px solid var(--sp-border);
  background-color: var(--sp-subtle);
  text-align: left;
  min-width: 0;
  user-select: none;
  transition:
    border-color var(--sp-dur-fast) var(--sp-ease),
    background-color var(--sp-dur-fast) var(--sp-ease),
    box-shadow var(--sp-dur-fast) var(--sp-ease);
}

.sp-platform-card.is-active {
  background-color: var(--sp-surface);
  border-color: color-mix(in srgb, var(--sp-ink) 28%, transparent);
  box-shadow: 0 1px 3px rgba(15, 23, 42, 0.06);
}

.sp-platform-icon {
  width: 26px;
  height: 26px;
  flex-shrink: 0;
  object-fit: contain;
  display: block;
  transition: filter var(--sp-dur-fast) var(--sp-ease), opacity var(--sp-dur-fast) var(--sp-ease);
}

.sp-platform-icon-dark {
  display: none;
}

:global(html.dark) .sp-platform-icon-light {
  display: none;
}

:global(html.dark) .sp-platform-icon-dark {
  display: block;
}

.sp-platform-card:not(.is-active) .sp-platform-icon {
  filter: grayscale(1);
  opacity: 0.55;
}

.sp-platform-card.is-active .sp-platform-icon {
  filter: none;
  opacity: 1;
}

.sp-platform-body {
  display: flex;
  flex-direction: column;
  min-width: 0;
  flex: 1;
  gap: 2px;
}

.sp-platform-head {
  display: flex;
  align-items: baseline;
  gap: 4px;
  min-width: 0;
  white-space: nowrap;
  overflow: hidden;
}

.sp-platform-name {
  font-size: 12.5px;
  font-weight: 600;
  line-height: 1.3;
  color: var(--sp-ink);
  flex-shrink: 0;
}

.sp-platform-local {
  font-size: 10.5px;
  line-height: 1.3;
  letter-spacing: -0.01em;
  color: var(--sp-ink-muted);
  font-variant-numeric: tabular-nums;
  overflow: hidden;
  text-overflow: ellipsis;
}

.sp-platform-local-val {
  color: var(--sp-ink);
  font-weight: 400;
}

.sp-platform-req {
  font-size: 10.5px;
  line-height: 1.35;
  letter-spacing: -0.01em;
  color: var(--sp-ink-muted);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

@media (max-width: 640px) {
  .sp-platform-grid {
    grid-template-columns: 1fr;
  }
}

.sp-about-divider {
  width: 100%;
  height: 1px;
  background-color: var(--sp-border);
  margin: 16px 0;
}

.sp-about-links {
  display: flex;
  flex-wrap: wrap;
  justify-content: center;
  gap: 8px;
}

.sp-community-chip {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  min-height: 34px;
  padding: 0 14px;
  border-radius: var(--sp-ui-radius-sm);
  border: 1px solid var(--sp-border);
  background-color: var(--sp-subtle);
  color: var(--sp-ink);
  font-size: 13px;
  text-decoration: none;
  transition: border-color var(--sp-dur-fast) var(--sp-ease),
              color var(--sp-dur-fast) var(--sp-ease);
}

.sp-community-chip:hover {
  border-color: var(--sp-accent);
  color: var(--sp-accent);
}

.sp-about-cta-row {
  margin-top: 16px;
  display: flex;
  flex-wrap: wrap;
  justify-content: center;
  gap: 12px;
}

.sp-ai-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-height: 38px;
  padding: 0 18px;
  border-radius: var(--sp-ui-radius-sm);
  border: 1px solid var(--sp-border);
  font-size: 13px;
  font-weight: 500;
  text-decoration: none;
  transition: background-color var(--sp-dur-fast) var(--sp-ease),
              border-color var(--sp-dur-fast) var(--sp-ease),
              color var(--sp-dur-fast) var(--sp-ease);
}

.sp-ai-btn.is-primary {
  background-color: var(--sp-accent-tint);
  border-color: var(--sp-accent-ring);
  color: var(--sp-accent);
}

.sp-ai-btn.is-primary:hover {
  border-color: var(--sp-accent);
}

.sp-about-author {
  font-size: 12px;
  color: var(--sp-ink-muted);
}

.sp-about-credit {
  margin-top: 20px;
  font-size: 12px;
  color: var(--sp-ink-muted);
}

.sp-about-link {
  color: var(--sp-ink-secondary);
  text-decoration: none;
}

.sp-about-link:hover {
  color: var(--sp-accent);
}

.sp-update-dialog-body {
  display: flex;
  flex-direction: column;
  gap: 12px;
  text-align: left;
}

.sp-update-ver-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding: 10px 12px;
  border-radius: var(--sp-ui-radius-sm);
  border: 1px solid var(--sp-border);
  background-color: var(--sp-subtle);
}

.sp-update-ver-pair {
  display: flex;
  align-items: center;
  gap: 8px;
}

.sp-update-ver-tag {
  display: inline-flex;
  align-items: center;
  padding: 2px 10px;
  border-radius: var(--sp-ui-radius-pill);
  font-size: 12.5px;
  font-weight: 600;
  line-height: 1.4;
}

.sp-update-ver-tag.is-current {
  background-color: var(--sp-surface);
  border: 1px solid var(--sp-border);
  color: var(--sp-ink-secondary);
}

.sp-update-ver-tag.is-next {
  background-color: var(--sp-accent-tint);
  border: 1px solid var(--sp-accent-ring);
  color: var(--sp-accent);
}

.sp-update-ver-arrow {
  color: var(--sp-ink-muted);
  font-size: 13px;
  font-weight: 500;
}

.sp-update-size {
  font-size: 11.5px;
  color: var(--sp-ink-muted);
}

.sp-update-notes-label {
  font-size: 12.5px;
  font-weight: 600;
  color: var(--sp-ink);
}

.sp-update-notes-box {
  max-height: 240px;
  overflow-y: auto;
  padding: 10px 12px;
  border-radius: var(--sp-ui-radius-sm);
  border: 1px solid var(--sp-border);
  background-color: var(--sp-subtle);
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.sp-update-note-line {
  display: flex;
  align-items: flex-start;
  gap: 7px;
  font-size: 12.5px;
  line-height: 1.55;
  color: var(--sp-ink-secondary);
}

.sp-update-note-line.is-quote {
  color: var(--sp-ink-muted);
  font-size: 12px;
  padding-bottom: 4px;
  border-bottom: 1px dashed var(--sp-border);
}

.sp-update-note-line.is-subitem {
  padding-left: 12px;
  font-size: 12px;
}

.sp-update-note-dot {
  width: 5px;
  height: 5px;
  border-radius: 50%;
  background-color: var(--sp-accent);
  margin-top: 7px;
  flex-shrink: 0;
}

.sp-update-note-dash {
  color: var(--sp-ink-muted);
  flex-shrink: 0;
}

.sp-update-note-text {
  min-width: 0;
  word-break: break-word;
}

.sp-update-note-lead {
  color: var(--sp-ink);
  font-weight: 600;
}

.sp-update-note-empty {
  font-size: 12.5px;
  color: var(--sp-ink-muted);
}

.sp-update-status-tip {
  padding: 8px 10px;
  border-radius: var(--sp-ui-radius-xs);
  background-color: var(--sp-accent-tint);
  color: var(--sp-accent);
  font-size: 12px;
  line-height: 1.45;
}

.sp-update-env-tip {
  font-size: 12px;
  line-height: 1.45;
  color: var(--sp-ink-muted);
}

.sp-update-actions {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
}
</style>
