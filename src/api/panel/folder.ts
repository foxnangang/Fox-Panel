import { post } from '@/utils/request'

export interface FolderSavePayload {
  id?: number
  groupId?: number
  title: string
}

export function saveFolder(data: FolderSavePayload) {
  return post<{ id: number, title: string, groupId: number }>({
    url: '/panel/folder/save',
    data,
  })
}

export function deleteFolder(id: number) {
  return post<null>({
    url: '/panel/folder/delete',
    data: { id },
  })
}

export function moveItemsToFolder(ids: number[], folderId: number) {
  return post<{ moved: number, folderId: number }>({
    url: '/panel/folder/moveItems',
    data: { ids, folderId },
  })
}

export function sortFolders(groupId: number, ids: number[]) {
  return post<{ sorted: number }>({
    url: '/panel/folder/sort',
    data: { groupId, ids },
  })
}

export interface GroupEntryOrder {
  groupId: number
  entries: Array<{ type: 'folder' | 'item', id: number }>
}

export function sortGroupEntries(groups: GroupEntryOrder[]) {
  return post<{ groups: number }>({
    url: '/panel/group/sortEntries',
    data: { groups },
  })
}
