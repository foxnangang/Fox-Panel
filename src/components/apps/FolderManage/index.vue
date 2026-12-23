<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { NButton, NInput, NModal, NSelect, NSpin, useDialog, useMessage } from 'naive-ui'
import { deleteFolder, moveItemsToFolder, saveFolder } from '@/api/panel/folder'
import { getListWithGroups } from '@/api/panel/itemIcon'

interface FolderGroupRaw {
  id?: number
  title?: string
  groupType?: string
  items?: Panel.ItemInfo[]
  folders?: Panel.ItemIconFolder[]
}

interface FolderWithItems {
  id: number
  title: string
  items: Panel.ItemInfo[]
}

const ms = useMessage()
const dialog = useDialog()

const loading = ref(false)
const saving = ref(false)
const moving = ref(false)
const groups = ref<FolderGroupRaw[]>([])
const selectedGroupId = ref<number | null>(null)

const editModalShow = ref(false)
const editingId = ref(0)
const formTitle = ref('')

const pickerShow = ref(false)
const pickerFolderId = ref(0)
const pickerKeyword = ref('')
const pickerSelectedIds = ref<number[]>([])

const groupOptions = computed(() =>
  groups.value
    .filter(g => g.id)
    .map(g => {
      const folderCount = (g.folders || []).length
      const total = (g.items || []).length
      return { label: `${g.title || ''}（${total}${folderCount ? ` · ${folderCount} 个文件夹` : ''}）`, value: Number(g.id) }
    }),
)

const currentGroup = computed(() =>
  groups.value.find(g => Number(g.id) === Number(selectedGroupId.value)) || null,
)

const folders = computed<FolderWithItems[]>(() => {
  const g = currentGroup.value
  if (!g)
    return []
  const items = g.items || []
  return (g.folders || []).map((f) => {
    const fid = Number(f.id || 0)
    return {
      id: fid,
      title: String(f.title || ''),
      items: items.filter(it => Number(it.folderId || 0) === fid),
    }
  })
})

const pickerFolder = computed(() =>
  folders.value.find(f => f.id === pickerFolderId.value) || null,
)

const pickerCandidates = computed(() => {
  const g = currentGroup.value
  if (!g)
    return []
  const kw = pickerKeyword.value.trim().toLowerCase()
  return (g.items || []).filter((it) => {
    if (Number(it.folderId || 0) === pickerFolderId.value)
      return false
    if (kw && !`${it.title || ''} ${it.url || ''}`.toLowerCase().includes(kw))
      return false
    return true
  })
})

function isPicked(id?: number) {
  return Boolean(id && pickerSelectedIds.value.includes(Number(id)))
}

function togglePick(id?: number) {
  if (!id)
    return
  const n = Number(id)
  const arr = pickerSelectedIds.value
  const idx = arr.indexOf(n)
  if (idx >= 0)
    arr.splice(idx, 1)
  else
    arr.push(n)
}

async function refresh() {
  loading.value = true
  try {
    const res = await getListWithGroups<{ list: FolderGroupRaw[], count: number }>('website')
    if (res.code === 0 && res.data?.list) {
      groups.value = res.data.list
      if (!selectedGroupId.value || !groups.value.some(g => Number(g.id) === Number(selectedGroupId.value)))
        selectedGroupId.value = groups.value[0]?.id ? Number(groups.value[0].id) : null
    }
    else {
      ms.error(res.msg || '加载失败')
    }
  }
  catch {
    ms.error('加载分组与文件夹失败')
  }
  finally {
    loading.value = false
  }
}

function openCreate() {
  if (!selectedGroupId.value) {
    ms.warning('请先选择分组')
    return
  }
  editingId.value = 0
  formTitle.value = ''
  editModalShow.value = true
}

function openRename(folder: FolderWithItems) {
  editingId.value = folder.id
  formTitle.value = folder.title
  editModalShow.value = true
}

async function submitEdit() {
  const title = formTitle.value.trim()
  if (!title) {
    ms.warning('请输入文件夹名称')
    return
  }
  if (saving.value)
    return
  saving.value = true
  try {
    const payload = editingId.value
      ? { id: editingId.value, title }
      : { groupId: Number(selectedGroupId.value || 0), title }
    const res = await saveFolder(payload)
    if (res.code === 0) {
      ms.success(editingId.value ? '已重命名' : '已新建文件夹')
      editModalShow.value = false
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

function confirmDelete(folder: FolderWithItems) {
  dialog.warning({
    title: '删除文件夹',
    content: `确认删除文件夹「${folder.title}」？里面的 ${folder.items.length} 个站点不会被删除，会回到分组里直接显示。`,
    positiveText: '删除',
    negativeText: '取消',
    onPositiveClick: async () => {
      try {
        const res = await deleteFolder(folder.id)
        if (res.code === 0) {
          ms.success('已删除文件夹，站点已移回分组')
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

function openPicker(folder: FolderWithItems) {
  pickerFolderId.value = folder.id
  pickerKeyword.value = ''
  pickerSelectedIds.value = []
  pickerShow.value = true
}

async function submitPicker() {
  if (moving.value || !pickerFolderId.value)
    return
  if (!pickerSelectedIds.value.length) {
    ms.warning('请先勾选要移入的站点')
    return
  }
  moving.value = true
  try {
    const res = await moveItemsToFolder([...pickerSelectedIds.value], pickerFolderId.value)
    if (res.code === 0) {
      ms.success(`已移入 ${pickerSelectedIds.value.length} 个站点`)
      pickerShow.value = false
      await refresh()
    }
    else {
      ms.error(res.msg || '移动失败')
    }
  }
  catch {
    ms.error('移动失败')
  }
  finally {
    moving.value = false
  }
}

async function removeFromFolder(item: Panel.ItemInfo, folder: FolderWithItems) {
  if (!item.id)
    return
  try {
    const res = await moveItemsToFolder([Number(item.id)], 0)
    if (res.code === 0) {
      ms.success(`「${item.title}」已移出到分组`)
      await refresh()
    }
    else {
      ms.error(res.msg || '移出失败')
    }
  }
  catch {
    ms.error('移出失败')
  }
}

onMounted(refresh)
</script>

<template>
  <div class="sp-fm">
    <div class="sp-fm-head">
      <div>
        <p class="sp-fm-title">
          分组文件夹
        </p>
        <p class="sp-fm-sub">
          在网站导航分组里建二级文件夹（只支持一层）：首页显示为拼图磁贴，点击弹层显示文件夹内站点。一个站点只属于一个文件夹。
        </p>
      </div>
      <div class="sp-fm-head-actions">
        <NButton size="small" secondary :disabled="loading" @click="refresh">
          刷新
        </NButton>
        <NButton size="small" type="primary" :disabled="!selectedGroupId" @click="openCreate">
          新建文件夹
        </NButton>
      </div>
    </div>

    <div class="sp-fm-group-row">
      <span class="sp-fm-label">选择分组</span>
      <NSelect
        v-model:value="selectedGroupId"
        size="small"
        :options="groupOptions"
        placeholder="选择要管理文件夹的分组"
        style="max-width: 320px;"
      />
    </div>

    <div v-if="loading && !groups.length" class="sp-fm-loading">
      <NSpin size="small" />
    </div>

    <template v-else>
      <div v-if="!folders.length" class="sp-fm-empty">
        这个分组还没有文件夹。点击右上角「新建文件夹」，或到首页多选站点后点「移入文件夹」。
      </div>

      <div v-for="folder in folders" :key="folder.id" class="sp-fm-card">
        <div class="sp-fm-card-head">
          <div class="sp-fm-card-title">
            <span class="sp-fm-folder-name">{{ folder.title }}</span>
            <span class="sp-fm-folder-count">{{ folder.items.length }} 个站点</span>
          </div>
          <div class="sp-fm-card-actions">
            <NButton size="tiny" secondary @click="openPicker(folder)">
              添加站点
            </NButton>
            <NButton size="tiny" secondary @click="openRename(folder)">
              重命名
            </NButton>
            <NButton size="tiny" secondary type="error" @click="confirmDelete(folder)">
              删除
            </NButton>
          </div>
        </div>

        <div v-if="folder.items.length" class="sp-fm-items">
          <span v-for="item in folder.items" :key="item.id" class="sp-fm-chip" :title="item.url">
            <span class="sp-fm-chip-title">{{ item.title }}</span>
            <button
              type="button"
              class="sp-fm-chip-remove"
              :aria-label="`移出 ${item.title}`"
              title="移出到分组"
              @click="removeFromFolder(item, folder)"
            >
              ×
            </button>
          </span>
        </div>
        <p v-else class="sp-fm-folder-empty">
          文件夹是空的，点「添加站点」把站点放进来。
        </p>
      </div>
    </template>

    <!-- 新建/重命名 -->
    <NModal
      :show="editModalShow"
      :mask-closable="false"
      preset="card"
      role="dialog"
      aria-modal="true"
      style="width: min(420px, 92vw);"
      :title="editingId ? '重命名文件夹' : '新建文件夹'"
      @update:show="(v: boolean) => { if (!v) editModalShow = false }"
    >
      <NInput
        v-model:value="formTitle"
        size="small"
        maxlength="60"
        show-count
        placeholder="例如：检测工具、影视站点、常用后台"
        @keyup.enter="submitEdit"
      />
      <template #footer>
        <div class="sp-fm-modal-actions">
          <NButton size="small" secondary :disabled="saving" @click="editModalShow = false">
            取消
          </NButton>
          <NButton size="small" type="primary" :loading="saving" @click="submitEdit">
            保存
          </NButton>
        </div>
      </template>
    </NModal>

    <!-- 添加站点到文件夹 -->
    <NModal
      :show="pickerShow"
      :mask-closable="false"
      preset="card"
      role="dialog"
      aria-modal="true"
      style="width: min(640px, 94vw);"
      :title="`添加站点到「${pickerFolder?.title || ''}」`"
      @update:show="(v: boolean) => { if (!v) pickerShow = false }"
    >
      <div class="sp-fm-picker">
        <NInput
          v-model:value="pickerKeyword"
          size="small"
          clearable
          placeholder="搜索站点名称或网址"
        />
        <div v-if="pickerCandidates.length" class="sp-fm-picker-list">
          <label v-for="it in pickerCandidates" :key="it.id" class="sp-fm-picker-row" :class="{ 'is-picked': isPicked(it.id) }">
            <input type="checkbox" :checked="isPicked(it.id)" @change="togglePick(it.id)">
            <span class="sp-fm-picker-title">{{ it.title }}</span>
            <span v-if="Number(it.folderId || 0)" class="sp-fm-picker-tag">已在其他文件夹</span>
            <span class="sp-fm-picker-url">{{ it.url }}</span>
          </label>
        </div>
        <p v-else class="sp-fm-picker-empty">
          没有可添加的站点（该分组站点都已在此文件夹中，或搜索无结果）。
        </p>
      </div>
      <template #footer>
        <div class="sp-fm-modal-actions">
          <span class="sp-fm-picker-count">已选 {{ pickerSelectedIds.length }} 个</span>
          <NButton size="small" secondary :disabled="moving" @click="pickerShow = false">
            取消
          </NButton>
          <NButton size="small" type="primary" :loading="moving" :disabled="!pickerSelectedIds.length" @click="submitPicker">
            移入文件夹
          </NButton>
        </div>
      </template>
    </NModal>
  </div>
</template>

<style scoped>
.sp-fm {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.sp-fm-head {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  gap: 12px;
  flex-wrap: wrap;
}
.sp-fm-title {
  margin: 0;
  font-size: 14px;
  font-weight: 500;
  color: var(--sp-ink, #1f2937);
}
.sp-fm-sub {
  margin: 4px 0 0;
  font-size: 12px;
  line-height: 1.6;
  color: var(--sp-ink-muted, #6b7280);
}
.sp-fm-head-actions {
  display: flex;
  gap: 8px;
}
.sp-fm-group-row {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
}
.sp-fm-label {
  font-size: 12.5px;
  color: var(--sp-ink, #1f2937);
}
.sp-fm-loading {
  display: flex;
  justify-content: center;
  padding: 28px 0;
}
.sp-fm-empty {
  font-size: 12.5px;
  color: var(--sp-ink-muted, #6b7280);
  border: 1px dashed var(--sp-border, rgba(128, 128, 128, 0.3));
  border-radius: 10px;
  padding: 14px 12px;
  line-height: 1.6;
}
.sp-fm-card {
  border: 1px solid var(--sp-border, rgba(128, 128, 128, 0.25));
  border-radius: 10px;
  padding: 10px 12px;
}
.sp-fm-card-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  flex-wrap: wrap;
}
.sp-fm-card-title {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
}
.sp-fm-folder-name {
  font-size: 13.5px;
  font-weight: 600;
  color: var(--sp-ink, #1f2937);
}
.sp-fm-folder-count {
  font-size: 11.5px;
  padding: 1px 8px;
  border-radius: 999px;
  background: rgba(128, 128, 128, 0.14);
  color: var(--sp-ink-muted, #6b7280);
}
.sp-fm-card-actions {
  display: flex;
  gap: 6px;
  flex-wrap: wrap;
}
.sp-fm-items {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  margin-top: 10px;
}
.sp-fm-chip {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 3px 4px 3px 9px;
  border-radius: 999px;
  border: 1px solid var(--sp-border, rgba(128, 128, 128, 0.26));
  background: rgba(128, 128, 128, 0.08);
  font-size: 12px;
  color: var(--sp-ink, #1f2937);
  max-width: 220px;
}
.sp-fm-chip-title {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.sp-fm-chip-remove {
  border: none;
  background: transparent;
  color: var(--sp-ink-muted, #6b7280);
  cursor: pointer;
  font-size: 14px;
  line-height: 1;
  padding: 0 4px;
  border-radius: 50%;
}
.sp-fm-chip-remove:hover {
  color: #dc2626;
  background: rgba(220, 38, 38, 0.12);
}
.sp-fm-folder-empty {
  margin: 8px 0 0;
  font-size: 12px;
  color: var(--sp-ink-muted, #6b7280);
}
.sp-fm-modal-actions {
  display: flex;
  justify-content: flex-end;
  align-items: center;
  gap: 8px;
}
.sp-fm-picker {
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.sp-fm-picker-list {
  display: flex;
  flex-direction: column;
  gap: 4px;
  max-height: 48vh;
  overflow-y: auto;
  padding: 2px;
}
.sp-fm-picker-row {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 6px 8px;
  border-radius: 8px;
  border: 1px solid transparent;
  cursor: pointer;
  font-size: 12.5px;
}
.sp-fm-picker-row:hover {
  background: rgba(128, 128, 128, 0.1);
}
.sp-fm-picker-row.is-picked {
  border-color: var(--sp-accent);
  background: rgba(128, 128, 128, 0.08);
}
.sp-fm-picker-title {
  font-weight: 500;
  color: var(--sp-ink, #1f2937);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  max-width: 42%;
}
.sp-fm-picker-tag {
  font-size: 11px;
  padding: 1px 6px;
  border-radius: 999px;
  background: rgba(245, 158, 11, 0.16);
  color: #b45309;
  flex-shrink: 0;
}
.sp-fm-picker-url {
  font-size: 11.5px;
  color: var(--sp-ink-muted, #6b7280);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  flex: 1;
  min-width: 0;
}
.sp-fm-picker-empty {
  margin: 6px 0;
  font-size: 12.5px;
  color: var(--sp-ink-muted, #6b7280);
}
.sp-fm-picker-count {
  margin-right: auto;
  font-size: 12px;
  color: var(--sp-ink-muted, #6b7280);
}
</style>
