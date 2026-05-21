import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { articleApi } from '@/api/client'
import type { Article, PaginationQuery } from '@/types'

export const useArticlesStore = defineStore('articles', () => {
  const list = ref<Article[]>([])
  const total = ref(0)
  const page = ref(1)
  const limit = ref(10)
  const statusFilter = ref<string | undefined>(undefined)
  const keywordFilter = ref<string | undefined>(undefined)
  const loading = ref(false)

  const pagination = computed(() => ({ page: page.value, limit: limit.value }))

   async function fetchArticles(params?: PaginationQuery) {
    loading.value = true
    const res = await articleApi.list(params ?? { page: page.value, limit: limit.value, status: statusFilter.value, keyword: keywordFilter.value })
    loading.value = false
    if (res.code === 200) {
      // Real backend returns { list, total, page, limit } in res.data
      list.value = res.data.list
      total.value = res.data.total
      if (params) {
        page.value = params.page ?? page.value
        limit.value = params.limit ?? limit.value
        statusFilter.value = params.status
        keywordFilter.value = params.keyword
      }
    }
    return res
  }

  async function deleteArticle(id: number) {
    const res = await articleApi.delete(id)
    if (res.code === 200) {
      list.value = list.value.filter(a => a.id !== id)
    }
    return res
  }

  async function batchDelete(ids: number[]) {
    const res = await articleApi.batchDelete(ids)
    if (res.code === 200) {
      list.value = list.value.filter(a => !ids.includes(a.id))
    }
    return res
  }

  return { list, total, page, limit, statusFilter, keywordFilter, loading, pagination, fetchArticles, deleteArticle, batchDelete }
})