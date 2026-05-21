import { defineStore } from 'pinia'
import { ref } from 'vue'
import { settingsApi } from '@/api/client'
import type { SiteSettings } from '@/types'

export const useSettingsStore = defineStore('settings', () => {
  const settings = ref<SiteSettings>({
    site_name: '',
    site_desc: '',
    danmaku_enabled: false,
    kanban_enabled: false,
    comment_review: false
  })
  const loading = ref(false)

  async function fetchSettings() {
    loading.value = true
    const res = await settingsApi.get()
    loading.value = false
    if (res.code === 200) settings.value = res.data
    return res
  }

  async function update(payload: Partial<SiteSettings>) {
    const res = await settingsApi.update(payload)
    if (res.code === 200) Object.assign(settings.value, payload)
    return res
  }

  return { settings, loading, fetchSettings, update }
})