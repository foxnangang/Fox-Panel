import { post } from '@/utils/request'

export interface StatsTopItem {
  id: number
  title: string
  url: string
  groupTitle: string
  clickCount: number
  lastClickAt: number
}

export interface StatsGroupItem {
  id: number
  title: string
  groupType: string
  itemCount: number
  visitItems: number
  clicks: number
}

export interface StatsStaleItem {
  id: number
  title: string
  url: string
  groupTitle: string
  clickCount: number
  lastClickAt: number
  createdAt: string
}

export interface StatsDaily {
  date: string
  count: number
}

export interface StatsOverviewData {
  summary: {
    totalItems: number
    visitedItems: number
    totalClicks: number
    groups: number
    staleCount: number
  }
  daily: StatsDaily[]
  topItems: StatsTopItem[]
  groupStats: StatsGroupItem[]
  staleItems: StatsStaleItem[]
  staleDays: number
}

export function getStatsOverview(staleDays = 90) {
  return post<StatsOverviewData>({
    url: '/panel/stats/overview',
    data: { staleDays },
  })
}
