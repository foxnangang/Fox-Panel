import { post } from '@/utils/request'

export interface ProbeConfig {
  enabled: boolean
  intervalMinutes: number
  timeoutMs: number
}

export interface ProbeStatus {
  running: boolean
  startedAt: number
  finishedAt: number
  online: number
  offline: number
  total: number
  durationMs: number
}

export interface ProbeData {
  config: ProbeConfig
  status: ProbeStatus
  counts: { online: number, offline: number, unknown: number }
}

export interface ProbeOfflineItem {
  id: number
  title: string
  url: string
  groupTitle: string
  probeLatencyMs: number
  probeCheckedAt: number
}

export function getProbe() {
  return post<ProbeData>({ url: '/panel/probe/get', data: {} })
}

export function setProbeConfig(config: ProbeConfig) {
  return post<{ config: ProbeConfig }>({ url: '/panel/probe/set', data: config })
}

export function runProbe() {
  return post<{ started: boolean, status: ProbeStatus }>({ url: '/panel/probe/run', data: {} })
}

export function getProbeOffline() {
  return post<{ list: ProbeOfflineItem[], count: number }>({ url: '/panel/probe/offline', data: { limit: 100 } })
}
