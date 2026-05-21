<script setup lang="ts">
import { computed } from 'vue'
import { useCommentsStore } from '@/stores/comments'
import { useDialog, useMessage } from 'naive-ui'

const store = useCommentsStore()
const message = useMessage()
const dialog = useDialog()
const statusOptions = [
  { value: undefined, label: '全部状态' },
  { value: 'pending', label: '待审核' },
  { value: 'approved', label: '已通过' },
  { value: 'rejected', label: '已拒绝' },
]

const activeStatus = computed(() => statusOptions.find(s => s.value === store.statusFilter) || statusOptions[0])

function handleStatusChange(val: string | undefined) {
  store.statusFilter = val
  store.fetchComments()
}

async function handleApprove(id: number) {
  const res = await store.approve(id)
  if (res.code !== 200) message.error(res.message)
}

async function handleDelete(id: number) {
  dialog.warning({
    title: '确认删除',
    content: '删除评论后将无法恢复。',
    positiveText: '删除',
    negativeText: '取消',
    onPositiveClick: async () => {
      const res = await store.remove(id)
      if (res.code !== 200) message.error(res.message)
    },
  })
}

function formatDate(dateStr: string) {
  const d = new Date(dateStr)
  return `${d.getFullYear()}-${String(d.getMonth()+1).padStart(2,'0')}-${String(d.getDate()).padStart(2,'0')} ${String(d.getHours()).padStart(2,'0')}:${String(d.getMinutes()).padStart(2,'0')}`
}
</script>

<template>
  <div class="comment-list-page">
    <div class="page-header">
      <h1 class="page-title">评论管理</h1>
      <div class="header-meta">
        <span class="pending-badge" v-if="store.pendingCount > 0">
          {{ store.pendingCount }} 条待审核
        </span>
      </div>
    </div>

    <div class="filter-bar">
      <div class="filter-left">
        <select :value="store.statusFilter" @change="handleStatusChange(($event.target as HTMLSelectElement).value || undefined)" class="filter-select">
          <option v-for="opt in statusOptions" :key="String(opt.value)" :value="String(opt.value)">{{ opt.label }}</option>
        </select>
      </div>
    </div>

    <div v-if="store.loading" class="loading-container">
      <div class="loading-spinner">加载中...</div>
    </div>

    <div v-else class="table-wrapper">
      <table class="data-table">
        <thead>
          <tr>
            <th>ID</th>
            <th>文章</th>
            <th>评论者</th>
            <th>内容</th>
            <th>状态</th>
            <th>时间</th>
            <th>操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="c in store.list" :key="c.id">
            <td>{{ c.id }}</td>
            <td class="article-ref">
              <span class="article-id">文章 #{{ c.article_id }}</span>
            </td>
            <td>
              <div class="commenter-info">
                <div class="commenter-avatar" :style="{ background: c.avatar_color }">{{ c.nickname[0] }}</div>
                <span class="commenter-name">{{ c.nickname }}</span>
                <span v-if="c.user_id" class="badge-user">用户</span>
                <span v-else class="badge-guest">游客</span>
              </div>
            </td>
            <td class="comment-content">{{ c.content }}</td>
            <td><span class="status-tag" :class="`status-${c.status}`">{{ { approved: '已通过', pending: '待审核', rejected: '已拒绝' }[c.status] }}</span></td>
            <td class="comment-date">{{ formatDate(c.created_at) }}</td>
            <td class="action-cell">
              <button v-if="c.status === 'pending'" class="table-btn approve" @click="handleApprove(c.id)">通过</button>
              <button class="table-btn delete" @click="handleDelete(c.id)">删除</button>
            </td>
          </tr>
        </tbody>
      </table>

      <div v-if="!store.list.length" class="empty-state">暂无评论</div>
    </div>
  </div>
</template>

<style scoped>
.comment-list-page { max-width: 1200px; margin: 0 auto; }
.page-header { display: flex; align-items: center; justify-content: space-between; margin-bottom: 20px; }
.page-title { font-size: 22px; font-weight: 600; color: #e2e8f0; }
.pending-badge { font-size: 12px; padding: 4px 10px; background: rgba(251,191,36,0.12); color: #fbbf24; border-radius: 6px; }

.table-wrapper { background: #161e2e; border: 1px solid rgba(99,140,255,0.08); border-radius: 10px; overflow: hidden; }
.data-table { width: 100%; border-collapse: collapse; font-size: 13px; }
.data-table th { text-align: left; padding: 12px 16px; font-size: 11px; letter-spacing: 0.08em; text-transform: uppercase; color: #6b7a99; border-bottom: 1px solid rgba(99,140,255,0.1); font-weight: 400; }
.data-table td { padding: 12px 16px; border-bottom: 1px solid rgba(255,255,255,0.03); color: #8892b0; vertical-align: middle; }
.data-table tr:hover td { background: rgba(255,255,255,0.015); }

.commenter-info { display: flex; align-items: center; gap: 8px; }
.commenter-avatar { width: 28px; height: 28px; border-radius: 50%; display: flex; align-items: center; justify-content: center; font-size: 11px; font-weight: 700; color: #fff; flex-shrink: 0; }
.commenter-name { font-weight: 500; color: #dde4f0; font-size: 12px; }
.badge-user, .badge-guest { font-size: 10px; padding: 1px 6px; border-radius: 4px; font-family: 'JetBrains Mono', monospace; }
.badge-user { background: rgba(99,140,255,0.12); color: #638cff; }
.badge-guest { background: rgba(251,191,36,0.12); color: #fbbf24; }
.comment-content { max-width: 260px; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; font-size: 12px; }
.comment-date { font-size: 11px; color: #4a5568; white-space: nowrap; }
.status-tag { font-size: 11px; padding: 2px 8px; border-radius: 4px; font-family: 'JetBrains Mono', monospace; }
.status-approved { background: rgba(52,211,153,0.12); color: #34d399; }
.status-pending { background: rgba(251,191,36,0.12); color: #fbbf24; }
.status-rejected { background: rgba(248,113,113,0.12); color: #f87171; }

.action-cell { display: flex; gap: 6px; }
.table-btn { padding: 4px 10px; font-size: 11px; border: 1px solid transparent; border-radius: 4px; cursor: pointer; transition: all 0.15s; }
.table-btn.approve { color: #34d399; background: rgba(52,211,153,0.08); }
.table-btn.approve:hover { background: rgba(52,211,153,0.2); }
.table-btn.delete { color: #f87171; background: rgba(248,113,113,0.08); }
.table-btn.delete:hover { background: rgba(248,113,113,0.2); }
</style>