<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { NButton, NInput, NModal, NSelect, NSpin, NSwitch, useDialog, useMessage } from 'naive-ui'
import { deleteScene, getSceneList, saveScene, setSceneVisible, type SceneRecord } from '@/api/panel/scene'
import { getListWithGroups } from '@/api/panel/itemIcon'

interface SceneGroup {
  id?: number
  title?: string
  groupType?: string
  items?: Panel.ItemInfo[]
}

interface PickedItem {
  id: number
  title: string
  url: string
  groupId: number
  groupTitle: string
}

const ms = useMessage()
const dialog = useDialog()

const loading = ref(false)
const saving = ref(false)
const scenes = ref<SceneRecord[]>([])
const groups = ref<SceneGroup[]>([])
const sceneVisible = ref(true)
const visibleSaving = ref(false)

const modalShow = ref(false)
const editingId = ref<number>(0)
const formTitle = ref('')
const formDesc = ref('')
const pickerGroupId = ref<number | null>(null)
const pickerKeyword = ref('')
const selectedIds = ref<number[]>([])

const allItems = computed<PickedItem[]>(() => {
  const out: PickedItem[] = []
  for (const g of groups.value) {
    for (const it of g.items || []) {
      if (it?.id) {
        out.push({
          id: Number(it.id),
          title: String(it.title || ''),
          url: String(it.url || ''),
          groupId: Number(g.id || 0),
          groupTitle: String(g.title || ''),
        })
      }
    }
  }
  return out
})

const groupOptions = computed(() =>
  groups.value
    .filter(g => g.id)
    .map(g => ({ label: `${g.title || ''}（${(g.items || []).length}）`, value: Number(g.id) })),
)

const pickerItems = computed(() => {
  const kw = pickerKeyword.value.trim().toLowerCase()
  return allItems.value.filter((it) => {
    if (pickerGroupId.value && it.groupId !== pickerGroupId.value)
      return false
    if (kw && !`${it.title} ${it.url}`.toLowerCase().includes(kw))
      return false
    return true
  })
})

const selectedSet = computed(() => new Set(selectedIds.value))
const selectedItems = computed(() => {
  const map = new Map(allItems.value.map(it => [it.id, it]))
  return selectedIds.value.map(id => map.get(id)).filter(Boolean) as PickedItem[]
})

async function onVisibleChange(v: boolean) {
  visibleSaving.value = true
  try {
    const res = await setSceneVisible(v)
    if (res.code === 0) {
      sceneVisible.value = v
      ms.success(v ? '已在首页显示场景卡片' : '已隐藏首页场景卡片（场景数据保留）')
    }
    else {
      ms.error(res.msg || '设置失败')
    }
  }
  catch {
    ms.error('设置失败')
  }
  finally {
    visibleSaving.value = false
  }
}

async function refresh() {
  loading.value = true
  try {
    const [sceneRes, groupRes] = await Promise.all([
      getSceneList(),
      getListWithGroups<Common.ListResponse<SceneGroup[]>>('website'),
    ])
    if (sceneRes.code === 0 && sceneRes.data) {
      scenes.value = sceneRes.data.list || []
      sceneVisible.value = sceneRes.data.visible !== false
    }
    if (groupRes.code === 0 && groupRes.data?.list)
      groups.value = groupRes.data.list
  }
  catch {
    ms.error('加载场景失败')
  }
  finally {
    loading.value = false
  }
}

function openCreate() {
  editingId.value = 0
  formTitle.value = ''
  formDesc.value = ''
  pickerGroupId.value = null
  pickerKeyword.value = ''
  selectedIds.value = []
  modalShow.value = true
}

function openEdit(scene: SceneRecord) {
  editingId.value = scene.id
  formTitle.value = scene.title
  formDesc.value = scene.description || ''
  pickerGroupId.value = null
  pickerKeyword.value = ''
  selectedIds.value = scene.items.map(it => Number(it.id))
  modalShow.value = true
}

function togglePick(id: number) {
  const idx = selectedIds.value.indexOf(id)
  if (idx >= 0)
    selectedIds.value.splice(idx, 1)
  else
    selectedIds.value.push(id)
}

function pickAllVisible() {
  for (const it of pickerItems.value) {
    if (!selectedSet.value.has(it.id))
      selectedIds.value.push(it.id)
  }
}

function clearPicked() {
  selectedIds.value = []
}

function removePicked(id: number) {
  const idx = selectedIds.value.indexOf(id)
  if (idx >= 0)
    selectedIds.value.splice(idx, 1)
}

async function submit() {
  const title = formTitle.value.trim()
  if (!title) {
    ms.warning('请填写场景名称')
    return
  }
  if (!selectedIds.value.length) {
    ms.warning('请至少选择一个站点')
    return
  }
  saving.value = true
  try {
    const res = await saveScene({
      id: editingId.value || undefined,
      title,
      description: formDesc.value.trim(),
      icon: 'lucide:plug-zap',
      itemIds: [...selectedIds.value],
    })
    if (res.code === 0) {
      ms.success(editingId.value ? '场景已更新' : '场景已创建')
      modalShow.value = false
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

function confirmDelete(scene: SceneRecord) {
  dialog.warning({
    title: '删除场景',
    content: `确认删除场景「${scene.title}」？只删除场景分组，不会删除其中的站点。`,
    positiveText: '删除',
    negativeText: '取消',
    onPositiveClick: async () => {
      try {
        const res = await deleteScene(scene.id)
        if (res.code === 0) {
          ms.success('场景已删除')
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
  <div class="sp-scene-manage">
    <div class="sp-sc-head">
      <div>
        <p class="sp-sc-title">
          一键场景
        </p>
        <p class="sp-sc-sub">
          把常用的一组站点编成一个“场景”（如 运维巡检、开播、发稿），在首页一键批量打开。
        </p>
      </div>
      <NButton size="small" type="primary" @click="openCreate">
        新建场景
      </NButton>
    </div>

    <div class="sp-sc-visible">
      <span class="sp-sc-visible-label">在首页显示「一键场景」卡片</span>
      <NSwitch :value="sceneVisible" size="small" :loading="visibleSaving" @update:value="onVisibleChange" />
    </div>

    <div v-if="loading && !scenes.length" class="sp-sc-loading">
      <NSpin size="small" />
    </div>

    <div v-else-if="scenes.length" class="sp-sc-list">
      <div v-for="scene in scenes" :key="scene.id" class="sp-sc-card">
        <div class="sp-sc-card-head">
          <div class="sp-sc-card-title-wrap">
            <span class="sp-sc-card-title">{{ scene.title }}</span>
            <span class="sp-sc-card-count">{{ scene.items.length }} 个站点</span>
          </div>
          <div class="sp-sc-card-actions">
            <NButton size="tiny" secondary @click="openEdit(scene)">
              编辑
            </NButton>
            <NButton size="tiny" secondary type="error" @click="confirmDelete(scene)">
              删除
            </NButton>
          </div>
        </div>
        <p v-if="scene.description" class="sp-sc-card-desc">
          {{ scene.description }}
        </p>
        <div class="sp-sc-chips">
          <span v-for="it in scene.items" :key="it.id" class="sp-sc-chip" :title="it.url">{{ it.title }}</span>
          <span v-if="!scene.items.length" class="sp-sc-empty-chip">暂无站点</span>
        </div>
      </div>
    </div>
    <p v-else class="sp-sc-empty">
      还没有场景，点击右上角「新建场景」创建第一个。
    </p>

    <NModal
      v-model:show="modalShow"
      preset="card"
      :title="editingId ? '编辑场景' : '新建场景'"
      :mask-closable="false"
      style="width: min(820px, 94vw);"
    >
      <div class="sp-sc-form">
        <div class="sp-sc-field">
          <label class="sp-sc-label">场景名称</label>
          <NInput v-model:value="formTitle" maxlength="40" show-count placeholder="例如：运维巡检 / 开播准备" />
        </div>
        <div class="sp-sc-field">
          <label class="sp-sc-label">说明（可选）</label>
          <NInput v-model:value="formDesc" maxlength="120" placeholder="这个场景用来做什么" />
        </div>

        <div class="sp-sc-picker">
          <div class="sp-sc-picker-head">
            <div class="sp-sc-picker-filters">
              <NSelect
                v-model:value="pickerGroupId"
                :options="groupOptions"
                clearable
                size="small"
                placeholder="全部分组"
                style="width: 180px;"
              />
              <NInput v-model:value="pickerKeyword" size="small" clearable placeholder="搜索站点名称/链接" style="width: 200px;" />
            </div>
            <div class="sp-sc-picker-btns">
              <NButton size="tiny" secondary @click="pickAllVisible">
                全选当前
              </NButton>
              <NButton size="tiny" secondary :disabled="!selectedIds.length" @click="clearPicked">
                清空
              </NButton>
            </div>
          </div>

          <div class="sp-sc-picker-body">
            <div class="sp-sc-picker-list">
              <label v-for="it in pickerItems" :key="it.id" class="sp-sc-pick-row">
                <input type="checkbox" :checked="selectedSet.has(it.id)" @change="togglePick(it.id)">
                <span class="sp-sc-pick-title">{{ it.title }}</span>
                <span class="sp-sc-pick-group">{{ it.groupTitle }}</span>
              </label>
              <p v-if="!pickerItems.length" class="sp-sc-empty">
                没有匹配的站点
              </p>
            </div>
            <div class="sp-sc-picked">
              <div class="sp-sc-picked-title">
                已选（{{ selectedItems.length }}）
              </div>
              <div class="sp-sc-picked-list">
                <div v-for="it in selectedItems" :key="it.id" class="sp-sc-picked-row">
                  <span class="sp-sc-pick-title">{{ it.title }}</span>
                  <button type="button" class="sp-sc-picked-remove" title="移除" @click="removePicked(it.id)">
                    ×
                  </button>
                </div>
                <p v-if="!selectedItems.length" class="sp-sc-empty">
                  尚未选择站点
                </p>
              </div>
            </div>
          </div>
        </div>
      </div>
      <template #footer>
        <div class="sp-sc-footer">
          <NButton size="small" :disabled="saving" @click="modalShow = false">
            取消
          </NButton>
          <NButton size="small" type="primary" :loading="saving" @click="submit">
            保存场景
          </NButton>
        </div>
      </template>
    </NModal>
  </div>
</template>

<style scoped>
.sp-scene-manage {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.sp-sc-head {
  display: flex;
  justify-content: space-between;
  gap: 12px;
  align-items: flex-start;
  flex-wrap: wrap;
}
.sp-sc-title {
  margin: 0;
  font-size: 14px;
  font-weight: 500;
  color: var(--sp-ink, #1f2937);
}
.sp-sc-sub {
  margin: 4px 0 0;
  font-size: 12px;
  color: var(--sp-ink-muted, #6b7280);
}
.sp-sc-visible {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding: 8px 12px;
  border: 1px solid var(--sp-border, rgba(128, 128, 128, 0.25));
  border-radius: 10px;
}
.sp-sc-visible-label {
  font-size: 12.5px;
  color: var(--sp-ink, #1f2937);
}
.sp-sc-loading {
  display: flex;
  justify-content: center;
  padding: 28px 0;
}
.sp-sc-list {
  display: flex;
  flex-direction: column;
  gap: 10px;
}
.sp-sc-card {
  border: 1px solid var(--sp-border, rgba(128, 128, 128, 0.25));
  border-radius: 10px;
  padding: 10px 12px;
}
.sp-sc-card-head {
  display: flex;
  justify-content: space-between;
  gap: 8px;
  align-items: center;
}
.sp-sc-card-title-wrap {
  display: flex;
  align-items: baseline;
  gap: 8px;
  min-width: 0;
}
.sp-sc-card-title {
  font-size: 13.5px;
  font-weight: 600;
  color: var(--sp-ink, #1f2937);
}
.sp-sc-card-count {
  font-size: 11.5px;
  color: var(--sp-ink-muted, #6b7280);
  white-space: nowrap;
}
.sp-sc-card-actions {
  display: flex;
  gap: 6px;
  flex-shrink: 0;
}
.sp-sc-card-desc {
  margin: 4px 0 0;
  font-size: 12px;
  color: var(--sp-ink-muted, #6b7280);
}
.sp-sc-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 5px;
  margin-top: 8px;
}
.sp-sc-chip {
  font-size: 11.5px;
  padding: 2px 8px;
  border-radius: 999px;
  background: rgba(128, 128, 128, 0.12);
  color: var(--sp-ink, #1f2937);
  max-width: 160px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.sp-sc-empty-chip {
  font-size: 11.5px;
  color: var(--sp-ink-muted, #6b7280);
}
.sp-sc-empty {
  margin: 0;
  padding: 6px 2px;
  font-size: 12.5px;
  color: var(--sp-ink-muted, #6b7280);
}
.sp-sc-form {
  display: flex;
  flex-direction: column;
  gap: 10px;
}
.sp-sc-field {
  display: flex;
  flex-direction: column;
  gap: 4px;
}
.sp-sc-label {
  font-size: 12px;
  color: var(--sp-ink-muted, #6b7280);
}
.sp-sc-picker {
  border: 1px solid var(--sp-border, rgba(128, 128, 128, 0.25));
  border-radius: 10px;
  padding: 10px;
}
.sp-sc-picker-head {
  display: flex;
  justify-content: space-between;
  gap: 8px;
  flex-wrap: wrap;
  align-items: center;
  margin-bottom: 8px;
}
.sp-sc-picker-filters {
  display: flex;
  gap: 6px;
  flex-wrap: wrap;
}
.sp-sc-picker-btns {
  display: flex;
  gap: 6px;
}
.sp-sc-picker-body {
  display: grid;
  grid-template-columns: minmax(0, 1.2fr) minmax(0, 1fr);
  gap: 10px;
}
.sp-sc-picker-list,
.sp-sc-picked-list {
  height: 260px;
  overflow-y: auto;
  border: 1px solid rgba(128, 128, 128, 0.18);
  border-radius: 8px;
  padding: 4px 6px;
  display: flex;
  flex-direction: column;
}
.sp-sc-picked-title {
  font-size: 12px;
  color: var(--sp-ink-muted, #6b7280);
  margin-bottom: 4px;
}
.sp-sc-pick-row,
.sp-sc-picked-row {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 4px 2px;
  font-size: 12.5px;
  color: var(--sp-ink, #1f2937);
}
.sp-sc-pick-row {
  cursor: pointer;
}
.sp-sc-pick-row input {
  accent-color: var(--sp-accent, #0f766e);
  flex-shrink: 0;
}
.sp-sc-pick-title {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.sp-sc-pick-group {
  flex-shrink: 0;
  max-width: 90px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: 11px;
  color: var(--sp-ink-muted, #6b7280);
}
.sp-sc-picked-remove {
  border: none;
  background: transparent;
  color: var(--sp-ink-muted, #6b7280);
  cursor: pointer;
  font-size: 14px;
  line-height: 1;
  padding: 0 4px;
}
.sp-sc-picked-remove:hover {
  color: #dc2626;
}
.sp-sc-footer {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
}
@media (max-width: 640px) {
  .sp-sc-picker-body {
    grid-template-columns: 1fr;
  }
}
</style>
