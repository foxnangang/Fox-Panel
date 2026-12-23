import request from '@/utils/request/axios'
import { post, type Response } from '@/utils/request'
import { useAppStore, useAuthStore } from '@/store'
import { resolveEffectiveLanguage } from '@/store/modules/app/helper'

export interface BackupConfig {
  enabled: boolean
  scheduleHour: number
  keep: number
  remoteUrl: string
  remoteToken: string
}

export interface BackupStatus {
  running: boolean
  lastAt: number
  lastFile: string
  lastSize: number
  lastErr: string
  lastRemote: string
}

export interface BackupFile {
  name: string
  size: number
  modTime: number
}

export interface BackupJobData {
  config: BackupConfig
  hasRemoteToken: boolean
  status: BackupStatus
  files: BackupFile[]
  dir: string
}

export function getBackupJob() {
  return post<BackupJobData>({ url: '/panel/backupJob/get', data: {} })
}

export function setBackupJobConfig(data: BackupConfig & { clearToken?: boolean }) {
  return post<{ config: BackupConfig }>({ url: '/panel/backupJob/setConfig', data })
}

export function runBackupJob() {
  return post<{ file: string, size: number, remote?: string, remoteErr?: string, finishedAt: number }>({
    url: '/panel/backupJob/run',
    data: {},
  })
}

export function deleteBackupFile(name: string) {
  return post<null>({ url: '/panel/backupJob/delete', data: { name } })
}

export async function downloadBackupFile(name: string) {
  const authStore = useAuthStore()
  const appStore = useAppStore()
  const res = await request.post<Response<Blob>>('/panel/backupJob/download', { name }, {
    responseType: 'blob',
    headers: {
      token: authStore.token || '',
      lang: resolveEffectiveLanguage(appStore.language),
    },
  })
  return res.data
}
