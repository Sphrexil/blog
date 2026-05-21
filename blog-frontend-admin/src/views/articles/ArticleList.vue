<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useArticlesStore } from '@/stores/articles'
import { useDialog, useMessage } from 'naive-ui'

const router = useRouter()
const store = useArticlesStore()
const dialog = useDialog()
const message = useMessage()

const pageSizes = [10, 20, 50]

const filteredList = computed(() => {
  return store.list
})

onMounted(() => {
  store.fetchArticles()
})

function handlePageChange(page: number) {
  store.fetchArticles({ page, limit: store.limit, status: store.statusFilter, keyword: store.keywordFilter })
}

function handleSizeChange(size: number) {
  store.limit = size
  store.fetchArticles({ page: 1, limit: size, status: store.statusFilter, keyword: store.keywordFilter })
}

function handleSearch() {
  store.page = 1
  store.fetchArticles()
}

function handleReset() {
  store.statusFilter = undefined
  store.keywordFilter = undefined
  store.page = 1
  store.fetchArticles()
}

function handleEdit(id: number) {
  router.push(`/articles/${id}/edit`)
}

async function handleDelete(id: number) {
  dialog.warning({
    title: '确认删除',
    content: '删除文章后将无法恢复，关联的评论和点赞数据也将一并清除。',
    positiveText: '删除',
    negativeText: '取消',
    onPositiveClick: async () => {
      const res = await store.deleteArticle(id)
      if (res.code !== 200) message.error(res.message)
    },
  })
}

async function handleBatchDelete() {
  const ids = store.list.filter(a => a.selected).map(a => a.id)
  if (!ids.length) { message.warning('请先选择文章'); return }
  dialog.warning({
    title: '批量删除',
    content: `确定删除选中的 ${ids.length} 篇文章吗？此操作不可撤销。`,
    positiveText: '删除',
    negativeText: '取消',
    onPositiveClick: async () => {
      const res = await store.batchDelete(ids)
      if (res.code !== 200) message.error(res.message)
    },
  })
}

function statusTag(status: string) {
  const map: Record<string, { text: string; type: string }> = {
    published: { text: '已发布', type: 'success' },
    draft: { text: '草稿', type: 'warning' }
  }
  const t = map[status] || map.draft
  return t
}

// toggle selection on each row
function toggleSelect(id: number) {
  const a = store.list.find(x => x.id === id)
  if (a) a.selected = !a.selected
}
</script>

<template>
  <div class="article-list-page">
    <div class="page-header">
      <h1 class="page-title">文章管理</h1>
      <div class="header-actions">
        <button class="action-btn primary" @click="$router.push('/articles/new')">+ 新建文章</button>
      </div>
    </div>

    <div class="filter-bar">
      <div class="filter-left">
        <select v-model="store.statusFilter" class="filter-select">
          <option :value="undefined">全部状态</option>
          <option value="published">已发布</option>
          <option value="draft">草稿</option>
        </select>
        <input v-model="store.keywordFilter" placeholder="搜索标题或摘要" class="filter-input" />
        <button class="filter-btn" @click="handleSearch">搜索</button>
        <button class="filter-btn ghost" @click="handleReset">重置</button>
      </div>
    </div>

    <div v-if="store.loading" class="loading-container">
      <div class="loading-spinner">加载中...</div>
    </div>

    <div v-else class="table-wrapper">
      <table class="data-table">
        <thead>
          <tr>
            <th style="width:40px">
              <input type="checkbox" @change="e => store.list.forEach(a => a.selected = (e.target as HTMLInputElement).checked)" />
            </th>
            <th>标题</th>
            <th>分类</th>
            <th>状态</th>
            <th>阅读</th>
            <th>点赞</th>
            <th>创建时间</th>
            <th>操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="article in filteredList" :key="article.id">
            <td><input type="checkbox" :checked="article.selected" @change="toggleSelect(article.id)" /></td>
            <td class="title-cell">
              <span class="article-title" @click="$router.push(`/articles/${article.id}/edit`)">{{ article.title }}</span>
              <span class="article-slug">{{ article.slug }}</span>
            </td>
            <td>{{ article.category }}</td>
            <td><span class="status-tag" :class="`status-${article.status}`">{{ statusTag(article.status).text }}</span></td>
            <td>{{ article.view_count }}</td>
            <td>{{ article.like_count }}</td>
            <td>{{ article.created_at.slice(0, 10) }}</td>
            <td class="action-cell">
              <button class="table-btn edit" @click="handleEdit(article.id)">编辑</button>
              <button class="table-btn delete" @click="handleDelete(article.id)">删除</button>
            </td>
          </tr>
        </tbody>
      </table>

      <div v-if="!store.list.length" class="empty-state">暂无文章，点击「新建文章」开始创作</div>

      <div class="pagination" v-if="store.total > 0">
        <div class="pagination-info">共 {{ store.total }} 篇文章</div>
        <div class="pagination-controls">
          <select v-model="store.limit" @change="handleSizeChange($event.target.value)">
            <option v-for="s in pageSizes" :key="s" :value="s">{{ s }} 条/页</option>
          </select>
          <button class="page-btn" :disabled="store.page <= 1" @click="handlePageChange(store.page - 1)">上一页</button>
          <span class="page-current">第 {{ store.page }} 页</span>
          <button class="page-btn" :disabled="store.list.length < store.limit" @click="handlePageChange(store.page + 1)">下一页</button>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.article-list-page { max-width: 1200px; margin: 0 auto; }
.page-header { display: flex; align-items: center; justify-content: space-between; margin-bottom: 20px; }
.page-title { font-size: 22px; font-weight: 600; color: #e2e8f0; }
.header-actions { display: flex; gap: 10px; }
.action-btn { padding: 8px 20px; border: none; border-radius: 8px; font-size: 13px; font-weight: 500; cursor: pointer; transition: all 0.15s; }
.action-btn.primary { background: #638cff; color: #fff; }
.action-btn.primary:hover { background: #4a6de0; }

.filter-bar { margin-bottom: 16px; display: flex; justify-content: space-between; align-items: center; }
.filter-left { display: flex; gap: 10px; align-items: center; }
.filter-select, .filter-input {
  padding: 8px 12px; background: #0c1018; border: 1px solid rgba(99,140,255,0.15);
  border-radius: 6px; color: #dde4f0; font-size: 13px; outline: none;
}
.filter-input { width: 240px; }
.filter-select:focus, .filter-input:focus { border-color: #638cff; }
.filter-btn {
  padding: 8px 16px; background: rgba(99,140,255,0.1); border: 1px solid rgba(99,140,255,0.2);
  border-radius: 6px; color: #638cff; font-size: 13px; cursor: pointer; transition: all 0.15s;
}
.filter-btn:hover { background: rgba(99,140,255,0.2); }
.filter-btn.ghost { color: #6b7a99; border-color: rgba(99,140,255,0.08); }
.filter-btn.ghost:hover { color: #dde4f0; }

.table-wrapper { background: #161e2e; border: 1px solid rgba(99,140,255,0.08); border-radius: 10px; overflow: hidden; }
.data-table { width: 100%; border-collapse: collapse; font-size: 13px; }
.data-table th { text-align: left; padding: 12px 16px; font-size: 11px; letter-spacing: 0.08em; text-transform: uppercase; color: #6b7a99; border-bottom: 1px solid rgba(99,140,255,0.1); font-weight: 400; }
.data-table td { padding: 12px 16px; border-bottom: 1px solid rgba(255,255,255,0.03); color: #8892b0; }
.data-table td:first-child { color: #dde4f0; }
.data-table tr:hover td { background: rgba(255,255,255,0.015); }
.title-cell { min-width: 200px; }
.article-title { font-weight: 500; cursor: pointer; }
.article-title:hover { color: #638cff; }
.article-slug { display: block; font-size: 11px; color: #4a5568; margin-top: 2px; font-family: 'JetBrains Mono', monospace; }
.status-tag { font-size: 11px; padding: 2px 8px; border-radius: 4px; font-family: 'JetBrains Mono', monospace; }
.status-published { background: rgba(52,211,153,0.12); color: #34d399; }
.status-draft { background: rgba(251,191,36,0.12); color: #fbbf24; }

.action-cell { display: flex; gap: 6px; }
.table-btn { padding: 4px 10px; font-size: 12px; border: 1px solid transparent; border-radius: 4px; cursor: pointer; transition: all 0.15s; }
.table-btn.edit { color: #638cff; background: rgba(99,140,255,0.08); }
.table-btn.edit:hover { background: rgba(99,140,255,0.2); }
.table-btn.delete { color: #f87171; background: rgba(248,113,113,0.08); }
.table-btn.delete:hover { background: rgba(248,113,113,0.2); }

.empty-state { text-align: center; padding: 40px; color: #4a5568; }

.pagination { display: flex; justify-content: space-between; align-items: center; padding: 16px; border-top: 1px solid rgba(99,140,255,0.08); }
.pagination-info { font-size: 12px; color: #6b7a99; }
.pagination-controls { display: flex; align-items: center; gap: 8px; }
.pagination-controls select { padding: 4px 8px; background: #0c1018; border: 1px solid rgba(99,140,255,0.15); border-radius: 4px; color: #dde4f0; font-size: 12px; }
.page-btn { padding: 4px 12px; background: rgba(99,140,255,0.08); border: 1px solid rgba(99,140,255,0.15); border-radius: 4px; color: #8892b0; font-size: 12px; cursor: pointer; }
.page-btn:hover { background: rgba(99,140,255,0.2); color: #dde4f0; }
.page-btn:disabled { opacity: 0.3; cursor: not-allowed; }
.page-current { font-size: 12px; color: #6b7a99; }

.loading-container { text-align: center; padding: 60px; }
</style>