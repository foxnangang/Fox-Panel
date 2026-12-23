<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { NButton, NCheckbox, NCheckboxGroup, NInput, NModal, NSpin, NSwitch, useDialog, useMessage } from 'naive-ui'
import { createApiKey, deleteApiKey, getApiKeyList, toggleApiKey, type ApiKeyItem } from '@/api/panel/apiKey'
import { copyToClipboard } from '@/utils/cmn'

const ms = useMessage()
const dialog = useDialog()

const loading = ref(false)
const creating = ref(false)
const keys = ref<ApiKeyItem[]>([])
const createShow = ref(false)
const formName = ref('')
const formScopes = ref<string[]>(['read', 'write'])

const createdShow = ref(false)
const createdKey = ref('')
const createdName = ref('')

const baseUrl = computed(() => `${window.location.origin}/api/open`)

const scopeOptions = [
  { value: 'read', label: '只读（read）：查看分组、站点、统计、场景' },
  { value: 'write', label: '写入（write）：新增、修改、删除站点' },
  { value: 'backup', label: '备份（backup）：导出/导入完整备份 ZIP' },
]

function scopeTags(scopes: string) {
  return scopes.split(',').map(s => s.trim()).filter(Boolean)
}

function fmtTime(msTs: number) {
  if (!msTs)
    return '从未使用'
  const d = new Date(msTs)
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`
}

async function refresh() {
  loading.value = true
  try {
    const res = await getApiKeyList()
    if (res.code === 0 && res.data?.list)
      keys.value = res.data.list
  }
  catch {
    ms.error('加载 API Key 失败')
  }
  finally {
    loading.value = false
  }
}

function openCreate() {
  formName.value = ''
  formScopes.value = ['read', 'write']
  createShow.value = true
}

async function submitCreate() {
  if (!formName.value.trim()) {
    ms.warning('请填写 Key 名称')
    return
  }
  if (!formScopes.value.length) {
    ms.warning('至少选择一个权限')
    return
  }
  creating.value = true
  try {
    const res = await createApiKey(formName.value.trim(), formScopes.value)
    if (res.code === 0 && res.data?.key) {
      createdKey.value = res.data.key
      createdName.value = res.data.name
      createShow.value = false
      createdShow.value = true
      await refresh()
    }
    else {
      ms.error(res.msg || '创建失败')
    }
  }
  catch {
    ms.error('创建失败')
  }
  finally {
    creating.value = false
  }
}

async function copyText(text: string) {
  const ok = await copyToClipboard(text)
  if (ok)
    ms.success('已复制')
  else
    ms.error('复制失败，请手动复制')
}

async function onToggle(item: ApiKeyItem, val: boolean) {
  try {
    const res = await toggleApiKey(item.id, val)
    if (res.code === 0) {
      ms.success(val ? '已启用' : '已停用')
      await refresh()
    }
    else {
      ms.error(res.msg || '操作失败')
    }
  }
  catch {
    ms.error('操作失败')
  }
}

function confirmDelete(item: ApiKeyItem) {
  dialog.warning({
    title: '删除 API Key',
    content: `确认删除「${item.name}」？使用该 Key 的脚本或 AI 将立即无法访问。`,
    positiveText: '删除',
    negativeText: '取消',
    onPositiveClick: async () => {
      try {
        const res = await deleteApiKey(item.id)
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
  <div class="sp-apikey">
    <div class="sp-ak-head">
      <div>
        <p class="sp-ak-title">
          个人 API Key
        </p>
        <p class="sp-ak-sub">
          用于脚本、WorkBuddy 或 AI 智能体访问面板开放接口；接口地址：<code>{{ baseUrl }}</code>
        </p>
      </div>
      <NButton size="small" type="primary" @click="openCreate">
        创建 API Key
      </NButton>
    </div>

    <div class="sp-ak-tip">
      <span>鉴权方式：请求头 <code>Authorization: Bearer fpk_...</code>；能力清单见 <code>{{ baseUrl }}/manifest</code>；Key 明文只在创建时显示一次。</span>
    </div>

    <div v-if="loading && !keys.length" class="sp-ak-loading">
      <NSpin size="small" />
    </div>

    <div v-else-if="keys.length" class="sp-ak-list">
      <div v-for="item in keys" :key="item.id" class="sp-ak-row">
        <div class="sp-ak-main">
          <div class="sp-ak-name-line">
            <span class="sp-ak-name">{{ item.name }}</span>
            <span class="sp-ak-prefix">{{ item.keyPrefix }}…</span>
            <span v-for="sc in scopeTags(item.scopes)" :key="sc" class="sp-ak-scope">{{ sc }}</span>
          </div>
          <div class="sp-ak-meta">
            最近使用：{{ fmtTime(item.lastUsedAt) }} · 创建于 {{ fmtTime(Date.parse(item.createTime)) }}
          </div>
        </div>
        <div class="sp-ak-actions">
          <NSwitch :value="item.enabled" size="small" @update:value="(v: boolean) => onToggle(item, v)" />
          <NButton size="tiny" secondary type="error" @click="confirmDelete(item)">
            删除
          </NButton>
        </div>
      </div>
    </div>
    <p v-else class="sp-ak-empty">
      还没有 API Key。创建一个后，AI 就可以帮你把站点加进导航、查询统计或导出备份。
    </p>

    <NModal
      v-model:show="createShow"
      preset="card"
      title="创建 API Key"
      :mask-closable="false"
      style="width: min(520px, 94vw);"
    >
      <div class="sp-ak-form">
        <div class="sp-ak-field">
          <label class="sp-ak-label">名称</label>
          <NInput v-model:value="formName" maxlength="40" placeholder="例如：WorkBuddy 助手 / 自动化脚本" />
        </div>
        <div class="sp-ak-field">
          <label class="sp-ak-label">权限范围</label>
          <NCheckboxGroup v-model:value="formScopes">
            <div class="sp-ak-scope-list">
              <NCheckbox v-for="opt in scopeOptions" :key="opt.value" :value="opt.value" :label="opt.label" />
            </div>
          </NCheckboxGroup>
        </div>
      </div>
      <template #footer>
        <div class="sp-ak-footer">
          <NButton size="small" :disabled="creating" @click="createShow = false">
            取消
          </NButton>
          <NButton size="small" type="primary" :loading="creating" @click="submitCreate">
            创建
          </NButton>
        </div>
      </template>
    </NModal>

    <NModal
      :show="createdShow"
      preset="card"
      title="API Key 已创建"
      :mask-closable="false"
      style="width: min(560px, 94vw);"
      @update:show="(v: boolean) => { if (!v) createdShow = false }"
    >
      <div class="sp-ak-created">
        <p class="sp-ak-created-warn">
          请立即复制保存「{{ createdName }}」的密钥，关闭后无法再次查看。
        </p>
        <div class="sp-ak-created-key">
          <code>{{ createdKey }}</code>
        </div>
        <div class="sp-ak-created-actions">
          <NButton size="small" type="primary" @click="copyText(createdKey)">
            复制 Key
          </NButton>
          <NButton
            size="small"
            secondary
            @click="copyText(`Fox-Panel 开放接口地址：${baseUrl}\n鉴权：请求头 Authorization: Bearer ${createdKey}\n能力清单：${baseUrl}/manifest（先读取它了解接口与用法）`)"
          >
            复制接入说明
          </NButton>
        </div>
      </div>
      <template #footer>
        <div class="sp-ak-footer">
          <NButton size="small" @click="createdShow = false">
            我已保存
          </NButton>
        </div>
      </template>
    </NModal>
  </div>
</template>

<style scoped>
.sp-apikey {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.sp-ak-head {
  display: flex;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
  align-items: flex-start;
}
.sp-ak-title {
  margin: 0;
  font-size: 14px;
  font-weight: 500;
  color: var(--sp-ink, #1f2937);
}
.sp-ak-sub {
  margin: 4px 0 0;
  font-size: 12px;
  color: var(--sp-ink-muted, #6b7280);
  line-height: 1.6;
}
.sp-ak-sub code,
.sp-ak-tip code {
  font-size: 11.5px;
  padding: 1px 5px;
  border-radius: 4px;
  background: rgba(128, 128, 128, 0.14);
}
.sp-ak-tip {
  border: 1px dashed var(--sp-border, rgba(128, 128, 128, 0.3));
  border-radius: 8px;
  padding: 8px 10px;
  font-size: 12px;
  line-height: 1.6;
  color: var(--sp-ink-muted, #6b7280);
}
.sp-ak-loading {
  display: flex;
  justify-content: center;
  padding: 24px 0;
}
.sp-ak-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.sp-ak-row {
  display: flex;
  justify-content: space-between;
  gap: 10px;
  align-items: center;
  border: 1px solid var(--sp-border, rgba(128, 128, 128, 0.25));
  border-radius: 10px;
  padding: 8px 12px;
}
.sp-ak-main {
  min-width: 0;
}
.sp-ak-name-line {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 6px;
}
.sp-ak-name {
  font-size: 13px;
  font-weight: 600;
  color: var(--sp-ink, #1f2937);
}
.sp-ak-prefix {
  font-size: 11.5px;
  color: var(--sp-ink-muted, #6b7280);
  font-family: monospace;
}
.sp-ak-scope {
  font-size: 10.5px;
  padding: 1px 6px;
  border-radius: 999px;
  background: rgba(15, 118, 110, 0.14);
  color: #0f766e;
}
.sp-ak-meta {
  margin-top: 3px;
  font-size: 11.5px;
  color: var(--sp-ink-muted, #6b7280);
}
.sp-ak-actions {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-shrink: 0;
}
.sp-ak-empty {
  margin: 0;
  font-size: 12.5px;
  color: var(--sp-ink-muted, #6b7280);
}
.sp-ak-form {
  display: flex;
  flex-direction: column;
  gap: 10px;
}
.sp-ak-field {
  display: flex;
  flex-direction: column;
  gap: 4px;
}
.sp-ak-label {
  font-size: 12px;
  color: var(--sp-ink-muted, #6b7280);
}
.sp-ak-scope-list {
  display: flex;
  flex-direction: column;
  gap: 6px;
}
.sp-ak-footer {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
}
.sp-ak-created {
  display: flex;
  flex-direction: column;
  gap: 10px;
}
.sp-ak-created-warn {
  margin: 0;
  font-size: 12.5px;
  color: #b45309;
}
.sp-ak-created-key {
  padding: 10px 12px;
  border-radius: 8px;
  background: rgba(128, 128, 128, 0.12);
  word-break: break-all;
  font-family: monospace;
  font-size: 13px;
  color: var(--sp-ink, #1f2937);
}
.sp-ak-created-actions {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
}
</style>
