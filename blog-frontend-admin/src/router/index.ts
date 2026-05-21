import { createRouter, createWebHashHistory } from 'vue-router'
import { useAuthStore } from '@/stores/auth'

const router = createRouter({
  history: createWebHashHistory('/admin'),
  routes: [
    {
      path: '/login',
      name: 'Login',
      component: () => import('@/views/Login.vue'),
      meta: { requiresAuth: false }
    },
    {
      path: '/',
      name: 'Dashboard',
      component: () => import('@/layouts/AdminLayout.vue'),
      meta: { requiresAuth: true },
      children: [
        { path: '', name: 'Home', component: () => import('@/views/dashboard/Dashboard.vue') },
        { path: 'articles', name: 'ArticleList', component: () => import('@/views/articles/ArticleList.vue') },
        { path: 'articles/new', name: 'ArticleCreate', component: () => import('@/views/articles/ArticleEdit.vue'), props: { isNew: true } },
        { path: 'articles/:id/edit', name: 'ArticleEdit', component: () => import('@/views/articles/ArticleEdit.vue'), props: true },
        { path: 'comments', name: 'CommentList', component: () => import('@/views/comments/CommentList.vue') },
        { path: 'categories', name: 'CategoryList', component: () => import('@/views/categories/Categories.vue') },
        { path: 'media', name: 'MediaLibrary', component: () => import('@/views/media/MediaLibrary.vue') },
        { path: 'users', name: 'UserList', component: () => import('@/views/users/Users.vue') },
        { path: 'settings', name: 'SiteSettings', component: () => import('@/views/settings/SiteSettings.vue') }
      ]
    }
  ]
})

router.beforeEach((to, from, next) => {
  const authStore = useAuthStore()
  if (to.meta.requiresAuth && !authStore.token) {
    next('/login')
  } else if (to.path === '/login' && authStore.token) {
    next('/')
  } else {
    next()
  }
})

export default router