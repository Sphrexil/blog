import { defineStore } from 'pinia'
import { ref } from 'vue'
import { dashboardApi } from '@/api/client'
import type { DashboardStats } from '@/types'

export const useDashboardStore = defineStore('dashboard', () => {
  const stats = ref<DashboardStats | null>(null)
  const trendData = ref<any[]>([])
  const loading = ref(false)

  async function fetchOverview() {
    loading.value = true
    const res = await dashboardApi.overview()
    loading.value = false
    if (res.code === 200) stats.value = res.data
    return res
  }

  async function fetchTrend(days = 7) {
    const res = await dashboardApi.trend(days)
    if (res.code === 200) trendData.value = res.data
    return res
  }

  return { stats, trendData, loading, fetchOverview, fetchTrend }
})