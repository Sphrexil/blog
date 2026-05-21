<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { useUsersStore } from '@/stores/users'
import { useDialog, useMessage } from 'naive-ui'

const message = useMessage()
const dialog = useDialog()
const store = useUsersStore()

const showRoleDialog = ref(false)
const editingUser = ref<{ id: number; username: string; is_admin: boolean } | null>(null)

function openRoleDialog(user: { id: number; username: string; is_admin: boolean }) {
  editingUser.value = { ...user }
  showRoleDialog.value = true
}

async function toggleAdmin(id: number, current: boolean) {
  const res = await store.updateRole(id, !current)
  if (res.code !== 200) message.error(res.message || '操作失败')
}

async function handleDeleteUser(id: number) {
  dialog.warning({
    title: '确认删除',
    content: '删除用户后将无法恢复，此操作不可撤销。',
    positiveText: '删除',
    negativeText: '取消',
    onPositiveClick: async () => {
      const res = await store.deleteUser(id)
      if (res.code === 200) message.success('已删除')
      else message.error(res.message || '删除失败')
    },
  })
}

function formatDate(dateStr: string) {
  const d = new Date(dateStr)
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
}

onMounted(() => { store.fetchList() })
</script>

<template>
  <div class="users-page">
    <div class="page-header">
      <h1 class="page-title">用户管理</h1>
    </div>

    <div v-if="store.loading" class="loading-container">
      <div class="loading-spinner">加载中...</div>
    </div>

    <div v-else class="table-wrapper">
      <table class="data-table">
        <thead>
          <tr>
            <th>ID</th>
            <th>用户名</th>
            <th>邮箱</th>
            <th>角色</th>
            <th>注册时间</th>
            <th>操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="u in store.list" :key="u.id">
            <td>{{ u.id }}</td>
            <td class="user-cell">
              <span class="user-avatar" :style="{ background: u.avatar_url || '#638cff' }">
                {{ u.username[0].toUpperCase() }}
              </span>
              <span class="user-name">{{ u.username }}</span>
            </td>
            <td class="email-cell">{{ u.email }}</td>
            <td>
              <span class="role-tag" :class="{ admin: u.is_admin }">
                {{ u.is_admin ? '管理员' : '用户' }}
              </span>
            </td>
            <td>{{ formatDate(u.created_at) }}</td>
            <td class="action-cell">
              <button class="table-btn edit" @click="toggleAdmin(u.id, u.is_admin)">
                {{ u.is_admin ? '降为普通用户' : '升为管理员' }}
              </button>
              <button v-if="u.id !== 1" class="table-btn delete" @click="handleDeleteUser(u.id)">删除</button>
            </td>
          </tr>
        </tbody>
      </table>
      <div v-if="!store.list.length" class="empty-state">暂无用户</div>
    </div>
  </div>
</template>

<style scoped>
.users-page { max-width: 960px; margin: 0 auto; }
.page-header { margin-bottom: 20px; }
.page-title { font-size: 22px; font-weight: 600; color: #e2e8f0; }
.table-wrapper { background: #161e2e; border: 1px solid rgba(99,140,255,0.08); border-radius: 10px; overflow: hidden; }
.data-table { width: 100%; border-collapse: collapse; font-size: 13px; }
.data-table th { text-align: left; padding: 12px 16px; font-size: 11px; letter-spacing: 0.08em; text-transform: uppercase; color: #6b7a99; border-bottom: 1px solid rgba(99,140,255,0.1); font-weight: 400; }
.data-table td { padding: 12px 16px; border-bottom: 1px solid rgba(255,255,255,0.03); color: #8892b0; }
.data-table tr:hover td { background: rgba(255,255,255,0.015); }
.user-cell { display: flex; align-items: center; gap: 10px; color: #dde4f0; font-weight: 500; }
.user-avatar { width: 30px; height: 30px; border-radius: 50%; display: flex; align-items: center; justify-content: center; font-size: 13px; font-weight: 700; color: #fff; flex-shrink: 0; }
.user-name { font-weight: 500; }
.email-cell { font-family: 'JetBrains Mono', monospace; font-size: 12px; color: #6b7a99; }
.role-tag { font-size: 11px; padding: 2px 8px; border-radius: 4px; font-family: 'JetBrains Mono', monospace; }
.role-tag.admin { background: rgba(99,140,255,0.15); color: #638cff; }
.role-tag:not(.admin) { background: rgba(136,136,136,0.1); color: #6b7a99; }
.action-cell { display: flex; gap: 6px; }
.table-btn { padding: 4px 10px; font-size: 11px; border: 1px solid transparent; border-radius: 4px; cursor: pointer; transition: background 0.15s; background: transparent; color: #8892b0; }
.table-btn.edit { color: #638cff; background: rgba(99,140,255,0.08); }
.table-btn.edit:hover { background: rgba(99,140,255,0.2); }
.table-btn.delete { color: #f87171; background: rgba(248,113,113,0.08); }
.table-btn.delete:hover { background: rgba(248,113,113,0.2); }
.empty-state { text-align: center; padding: 40px; color: #4a5568; }
.loading-container { text-align: center; padding: 60px; color: #6b7a99; }
.loading-spinner { color: #638cff; }
</style>
