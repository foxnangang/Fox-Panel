import request from '@/utils/request/axios'
import { post, type Response } from '@/utils/request'
import { useAppStore, useAuthStore } from '@/store'
import { resolveEffectiveLanguage } from '@/store/modules/app/helper'

export interface MusicItem {
  name: string
  size: number
  modTime: number
  url: string
}

export interface MusicListResult {
  list: MusicItem[]
  dir: string
}

function buildAuthHeaders(): Record<string, string> {
  const authStore = useAuthStore()
  const appStore = useAppStore()
  return {
    token: authStore.token || '',
    lang: resolveEffectiveLanguage(appStore.language),
  }
}

export function getMusicList() {
  return post<MusicListResult>({
    url: '/panel/music/list',
    data: {},
  })
}

export function deleteMusic(names: string[]) {
  return post<{ deleted: string[], failed: string[] }>({
    url: '/panel/music/delete',
    data: { names },
  })
}

export async function uploadMusic(
  files: File[],
  onProgress?: (percent: number) => void,
): Promise<Response<{ saved: string[], errFiles: string[] }>> {
  const formData = new FormData()
  files.forEach((f) => {
    formData.append('files[]', f)
  })
  const res = await request.post<Response<{ saved: string[], errFiles: string[] }>>('/panel/music/upload', formData, {
    headers: buildAuthHeaders(),
    onUploadProgress: (e) => {
      if (!onProgress || !e.total)
        return
      onProgress(Math.min(100, Math.round((e.loaded / e.total) * 100)))
    },
  })
  return res.data
}
