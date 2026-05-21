<script setup lang="ts">
import { useAuthStore } from '@/stores/auth'
import { useRoute, useRouter } from 'vue-router'

const authStore = useAuthStore()
const router = useRouter()
const route = useRoute()

const menuItems = [
  { label: '首页', icon: '🏠', path: '/', name: 'Home' },
  { label: '文章管理', icon: '📝', path: '/articles', name: 'ArticleList' },
  { label: '评论管理', icon: '💬', path: '/comments', name: 'CommentList' },
  { label: '分类管理', icon: '🏷️', path: '/categories', name: 'CategoryList' },
  { label: '媒体库', icon: '🖼️', path: '/media', name: 'MediaLibrary' },
  { label: '用户管理', icon: '👤', path: '/users', name: 'UserList' },
  { label: '站点设置', icon: '⚙️', path: '/settings', name: 'SiteSettings' }
]

function isActive(path: string) {
  if (path === '/') return route.path === '/' || route.path === ''
  return route.path.startsWith(path)
}

function handleLogout() {
  authStore.logout()
  router.push('/login')
}
</script>

<template>
  <div class="admin-layout">
    <aside class="admin-sidebar">
      <div class="sidebar-logo">✦ 星光后台</div>
      <nav class="sidebar-nav">
        <div
          v-for="item in menuItems"
          :key="item.name"
          class="sidebar-item"
          :class="{ active: isActive(item.path) }"
          @click="item.path !== '#' && router.push(item.path)"
        >
          <span class="sidebar-icon">{{ item.icon }}</span>
          <span class="sidebar-label">{{ item.label }}</span>
        </div>
      </nav>
    </aside>
    <div class="admin-main">
      <header class="admin-header">
        <div class="header-left">
          <span class="header-title">{{ menuItems.find(i => isActive(i.path))?.label || '首页' }}</span>
        </div>
        <div class="header-right">
          <span class="header-user">{{ authStore.user?.username }}</span>
          <button class="header-logout" @click="handleLogout">退出</button>
        </div>
      </header>
      <main class="admin-content">
        <RouterView />
      </main>
    </div>
  </div>
</template>

<style scoped>
.admin-layout {
  display: flex;
  height: 100vh;
  background: #0c1018;
  color: #dde4f0;
}
.admin-sidebar {
  width: 200px;
  background: #111826;
  border-right: 1px solid rgba(99,140,255,0.1);
  display: flex;
  flex-direction: column;
  flex-shrink: 0;
}
.sidebar-logo {
  padding: 20px 16px;
  font-weight: 700;
  color: #638cff;
  font-size: 14px;
  letter-spacing: 0.04em;
  border-bottom: 1px solid rgba(99,140,255,0.08);
}
.sidebar-nav {
  flex: 1;
  padding: 8px 0;
  overflow-y: auto;
}
.sidebar-item {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 10px 16px;
  font-size: 13px;
  color: #8892b0;
  cursor: pointer;
  transition: all 0.15s;
  border-left: 3px solid transparent;
}
.sidebar-item:hover {
  color: #dde4f0;
  background: rgba(99,140,255,0.05);
}
.sidebar-item.active {
  color: #638cff;
  background: rgba(99,140,255,0.08);
  border-left-color: #638cff;
}
.sidebar-icon {
  font-size: 15px;
  width: 24px;
  text-align: center;
}
.sidebar-label {
  white-space: nowrap;
}
.admin-main {
  flex: 1;
  display: flex;
  flex-direction: column;
  min-width: 0;
}
.admin-header {
  height: 56px;
  background: #161e2e;
  border-bottom: 1px solid rgba(99,140,255,0.1);
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 24px;
}
.header-left {
  display: flex;
  align-items: center;
  gap: 12px;
}
.header-title {
  font-size: 15px;
  font-weight: 600;
}
.header-right {
  display: flex;
  align-items: center;
  gap: 12px;
}
.header-user {
  font-size: 13px;
  color: #8892b0;
}
.header-logout {
  font-size: 12px;
  color: #f87171;
  background: none;
  border: 1px solid rgba(248,113,113,0.2);
  border-radius: 6px;
  padding: 4px 12px;
  cursor: pointer;
  transition: all 0.15s;
}
.header-logout:hover {
  background: rgba(248,113,113,0.1);
}
.admin-content {
  flex: 1;
  overflow-y: auto;
  padding: 20px 24px;
  background: #0c1018;
}
</style>