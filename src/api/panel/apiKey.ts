import { post } from '@/utils/request'

export interface ApiKeyItem {
  id: number
  name: string
  keyPrefix: string
  scopes: string
  enabled: boolean
  lastUsedAt: number
  createTime: string
}

export function getApiKeyList() {
  return post<{ list: ApiKeyItem[], count: number }>({ url: '/panel/apiKey/list', data: {} })
}

export function createApiKey(name: string, scopes: string[]) {
  return post<{ id: number, name: string, key: string, keyPrefix: string, scopes: string[] }>({
    url: '/panel/apiKey/create',
    data: { name, scopes },
  })
}

export function deleteApiKey(id: number) {
  return post<null>({ url: '/panel/apiKey/delete', data: { id } })
}

export function toggleApiKey(id: number, enabled: boolean) {
  return post<null>({ url: '/panel/apiKey/toggle', data: { id, enabled } })
}
