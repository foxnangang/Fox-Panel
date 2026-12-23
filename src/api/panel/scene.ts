import { post } from '@/utils/request'

export interface SceneItem {
  id: number
  title: string
  url: string
  lanUrl?: string
  icon?: any
  openMethod?: number
  description?: string
  itemIconGroupId?: number
}

export interface SceneRecord {
  id: number
  title: string
  icon: string
  description: string
  sort: number
  items: SceneItem[]
}

export function getSceneList() {
  return post<{ list: SceneRecord[], count: number, visible: boolean }>({
    url: '/panel/scene/list',
    data: {},
  })
}

export function saveScene(data: { id?: number, title: string, icon?: string, description?: string, itemIds: number[] }) {
  return post<null>({
    url: '/panel/scene/save',
    data,
  })
}

export function deleteScene(id: number) {
  return post<null>({
    url: '/panel/scene/delete',
    data: { id },
  })
}

export function setSceneVisible(visible: boolean) {
  return post<{ visible: boolean }>({
    url: '/panel/scene/setVisible',
    data: { visible },
  })
}
