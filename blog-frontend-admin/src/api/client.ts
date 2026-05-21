import axios, { type AxiosResponse } from 'axios'
import type { ApiResponse, PaginationQuery, ArticleForm, SiteSettings, Category, CategoryForm, User } from '@/types'

// Determine if we should use mock data (can be overridden by env var)
const USE_MOCK = import.meta.env.VITE_USE_MOCK === 'true'

// ── Two HTTP clients match backend routing tiers ──────────────
//  /api/v1         → public / auth endpoints
//  /api/admin/v1   → admin-only endpoints
const v1Http = axios.create({
  baseURL: '/api/v1',
  timeout: 10000
})
const adminHttp = axios.create({
  baseURL: '/api/admin/v1',
  timeout: 10000
})

// Auth token lives on adminHttp; /api/v1/auth has no JWT middleware
adminHttp.interceptors.request.use(config => {
  const token = localStorage.getItem('admin_jwt')
  if (token) config.headers.Authorization = `Bearer ${token}`
  return config
})

// Shared response interceptor — applied to both clients
function attachResponseInterceptor(http: ReturnType<typeof axios.create>) {
  http.interceptors.response.use(
    (res) => res,
    (err) => {
      if (err.response?.status === 401) {
        localStorage.removeItem('admin_jwt')
        window.location.href = '/admin#/login'
      }
      if (err.response?.data && typeof err.response.data === 'object' && 'code' in (err.response.data as any)) {
        return Promise.reject(err.response.data as ApiResponse)
      }
      return Promise.reject<ApiResponse>({
        code: err.response?.status || 500,
        data: null,
        message: err.response?.data?.message || err.message || '网络错误',
      })
    }
  )
}
attachResponseInterceptor(v1Http)
attachResponseInterceptor(adminHttp)

// ── Response unwrapper ─────────────────────────────────────
function asApiResponse<T = any>(res: ApiResponse<T> | AxiosResponse<ApiResponse<T>>): ApiResponse<T> {
  return (res as AxiosResponse<ApiResponse<T>>).data
}

// Factory helpers — each bound to its respective HTTP client
function realApiGet<T = any>(http: ReturnType<typeof axios.create>, url: string, config?: any): Promise<ApiResponse<T>> {
  return http.get<ApiResponse<T>>(url, config).then(asApiResponse)
}
function realApiPost<T = any>(http: ReturnType<typeof axios.create>, url: string, data?: any, config?: any): Promise<ApiResponse<T>> {
  return http.post<ApiResponse<T>>(url, data, config).then(asApiResponse)
}
function realApiPut<T = any>(http: ReturnType<typeof axios.create>, url: string, data?: any, config?: any): Promise<ApiResponse<T>> {
  return http.put<ApiResponse<T>>(url, data, config).then(asApiResponse)
}
function realApiDelete<T = any>(http: ReturnType<typeof axios.create>, url: string, config?: any): Promise<ApiResponse<T>> {
  return http.delete<ApiResponse<T>>(url, config).then(asApiResponse)
}

/* =========================================================
   Exported API — all real-path calls resolve to exactly
   Promise<ApiResponse> so stores / views can freely read
   .code / .data / .message with no type assertions.
   ========================================================= */

// --- auth ────────────────────────────────────────────────
// Auth lives under /api/v1 (not /api/admin/v1), so use v1Http
export const loginApi = (username: string, password: string) =>
  USE_MOCK ? _mockLogin(username, password) : realApiPost(v1Http, '/auth/login', { username, password })

// --- dashboard ───────────────────────────────────────────
export const dashboardApi = {
  overview: () =>
    USE_MOCK ? _mockDashboardOverview() : realApiGet(adminHttp, '/dashboard'),
  trend: (days = 7) =>
    USE_MOCK ? _mockDashboardTrend(days) : realApiGet(adminHttp, `/stats/trend?days=${days}`),
}

// --- articles ────────────────────────────────────────────
export const articleApi = {
  list: (params?: PaginationQuery) =>
    USE_MOCK ? _mockArticleList(params) : realApiGet(adminHttp, '/articles', { params: params as any }),
  get: (id: number) =>
    USE_MOCK ? _mockArticleGet(id) : realApiGet(adminHttp, `/articles/${id}`),
  getArticle: (id: number) =>
    USE_MOCK ? _mockArticleGet(id) : realApiGet(adminHttp, `/articles/${id}`),
  create: (payload: ArticleForm) =>
    USE_MOCK ? _mockArticleCreate(payload) : realApiPost(adminHttp, '/articles', payload),
  createArticle: (payload: ArticleForm) =>
    USE_MOCK ? _mockArticleCreate(payload) : realApiPost(adminHttp, '/articles', payload),
  update: (id: number, payload: ArticleForm) =>
    USE_MOCK ? _mockArticleUpdate(id, payload) : realApiPut(adminHttp, `/articles/${id}`, payload),
  updateArticle: (id: number, payload: ArticleForm) =>
    USE_MOCK ? _mockArticleUpdate(id, payload) : realApiPut(adminHttp, `/articles/${id}`, payload),
  delete: (id: number) =>
    USE_MOCK ? _mockArticleDelete(id) : realApiDelete(adminHttp, `/articles/${id}`),
  batchDelete: (ids: number[]) =>
    USE_MOCK ? _mockArticleBatchDelete(ids) : realApiPost(adminHttp, '/articles/batch-delete', { ids }),
}

// --- comments ────────────────────────────────────────────
export const commentApi = {
  list: (params?: { page?: number; limit?: number; status?: string }) =>
    USE_MOCK ? _mockCommentList(params) : realApiGet(adminHttp, '/comments', { params: params as any }),
  approve: (id: number) =>
    USE_MOCK ? _mockCommentApprove(id) : realApiPost(adminHttp, `/comments/${id}/approve`),
  reject: (id: number) =>
    USE_MOCK ? _mockCommentReject(id) : realApiPost(adminHttp, `/comments/${id}/reject`),
  delete: (id: number) =>
    USE_MOCK ? _mockCommentDelete(id) : realApiDelete(adminHttp, `/comments/${id}`),
}

// --- media ───────────────────────────────────────────────
export const mediaApi = {
  list: () =>
    USE_MOCK ? _mockMediaList() : realApiGet(adminHttp, '/media'),
  upload: (file: File) => {
    if (USE_MOCK) return _mockMediaUpload(file)
    const form = new FormData()
    form.append('file', file)
    return adminHttp.post<ApiResponse>('/media/upload', form, {
      headers: { 'Content-Type': 'multipart/form-data' },
    }).then(asApiResponse)
  },
  delete: (id: number) =>
    USE_MOCK ? _mockMediaDelete(id) : realApiDelete(adminHttp, `/media/${id}`),
}

// --- settings ────────────────────────────────────────────
export const settingsApi = {
  get: () =>
    USE_MOCK ? _mockSettingsGet() : realApiGet(adminHttp, '/settings'),
  update: (payload: Partial<SiteSettings>) =>
    USE_MOCK ? _mockSettingsUpdate(payload) : realApiPut(adminHttp, '/settings', payload),
}

// --- categories ──────────────────────────────────────────
export const categoryApi = {
  list: () =>
    USE_MOCK ? _mockCategoryList() : realApiGet(adminHttp, '/categories'),
  create: (payload: CategoryForm) =>
    USE_MOCK ? _mockCategoryCreate(payload) : realApiPost(adminHttp, '/categories', payload),
  update: (id: number, payload: CategoryForm) =>
    USE_MOCK ? _mockCategoryUpdate(id, payload) : realApiPut(adminHttp, `/categories/${id}`, payload),
  delete: (id: number) =>
    USE_MOCK ? _mockCategoryDelete(id) : realApiDelete(adminHttp, `/categories/${id}`),
}

// --- users ───────────────────────────────────────────────
export const userApi = {
  list: () =>
    USE_MOCK ? _mockUserList() : realApiGet(adminHttp, '/users'),
  updateRole: (id: number, payload: { is_admin: boolean }) =>
    USE_MOCK ? _mockUserUpdateRole(id, payload) : realApiPut(adminHttp, `/users/${id}/role`, payload),
  delete: (id: number) =>
    USE_MOCK ? _mockUserDelete(id) : realApiDelete(adminHttp, `/users/${id}`),
}

/* =========================================================
   Mock Implementation (kept for development / tests)
   ========================================================= */

let _articles: any[] = [
  { id: 1, title: '致那些陪我看星星的人们', slug: 'zhi-na-xie-peng-ni-kan-xing-xing-de-ren-men', excerpt: '在无数个夜晚,我仰望星空,寻找属于我们的光芒。', content: '# 致那些陪我看星星的人们\n\n在无数个夜晚...\n> 每一颗星星都是一个未说完的故事。', category: 'life', status: 'published', cover: 'linear-gradient(135deg, #667eea 0%, #764ba2 100%)', view_count: 2341, like_count: 187, created_at: '2025-05-01T10:00:00Z', updated_at: '2025-05-01T10:00:00Z' },
  { id: 2, title: 'Go 并发模式实战备忘录', slug: 'go-bing-fa-mo-shi-shi-zhan-bei-wang-lu', excerpt: '从 select 到 errgroup 的最佳实践', content: '# Go 并发模式\n```go\nselect {...}\n```', category: 'tech', status: 'published', cover: 'linear-gradient(135deg, #f093fb 0%, #f5576c 100%)', view_count: 1872, like_count: 134, created_at: '2025-04-28T14:30:00Z', updated_at: '2025-04-28T14:30:00Z' },
  { id: 3, title: '【草稿】夏日祭回忆录', slug: 'cao-gao-xia-ri-jiao-hui-yi-lu', excerpt: '祭典的灯火、浴衣的少女、金鱼捞起的夏天。', content: '# 夏日祭回忆录\n\n那段关于青春和祭典的记忆...', category: 'life', status: 'draft', cover: 'linear-gradient(135deg, #ffecd2 0%, #fcb69f 100%)', view_count: 0, like_count: 0, created_at: '2025-05-10T09:00:00Z', updated_at: '2025-05-10T09:00:00Z' },
  { id: 4, title: '樱花树下的算法课', slug: 'ying-hua-shu-xia-de-suan-fa-ke', excerpt: '用分治的思想,赏一场完整的樱花。', content: '# 樱花树下的算法课\n归并排序就像樱花飘落...',category: 'tech', status: 'published', cover: 'linear-gradient(135deg, #a18cd1 0%, #fbc2eb 100%)', view_count: 956, like_count: 72, created_at: '2025-04-15T08:00:00Z', updated_at: '2025-04-15T08:00:00Z' },
  { id: 5, title: '深夜厨房：关东煮配方', slug: 'shen-ye-chu-fang-guan-dong-zhu-pei-fang', excerpt: '一个人的深夜食堂,从一锅高汤开始。', content: '# 深夜厨房\n\n## 关东煮高汤\n...', category: 'life', status: 'published', cover: 'linear-gradient(135deg, #ff9a9e 0%, #fecfef 100%)', view_count: 634, like_count: 45, created_at: '2025-04-01T19:00:00Z', updated_at: '2025-04-01T19:00:00Z' },
  { id: 6, title: 'TypeScript 5.0 踩坑指南', slug: 'typescript-50-cai-keng-zhi-nan', excerpt: '装饰器、模式匹配、新的类型体操技巧。', content: '# TypeScript 5.0', category: 'tech', status: 'draft', cover: 'linear-gradient(135deg, #89f7fe 0%, #66a6ff 100%)', view_count: 0, like_count: 0, created_at: '2025-05-12T11:00:00Z', updated_at: '2025-05-12T11:00:00Z' },
]

let _comments: any[] = [
  { id: 1, article_id: 1, user_id: 1, nickname: '星屑旅人', avatar_color: '#ff6b9d', content: '每次看完你的文章都觉得星空更近了✨', likes: 23, status: 'approved', created_at: '2025-05-02T08:30:00Z' },
  { id: 2, article_id: 1, user_id: null, nickname: '匿名猫猫', avatar_color: '#a78bfa', content: '第二段那段描写真的好美,收藏了！', likes: 11, status: 'approved', created_at: '2025-05-02T14:22:00Z' },
  { id: 3, article_id: 2, user_id: 2, nickname: 'CodeRunner', avatar_color: '#60a5fa', content: 'errgroup 的 timeout 处理能再细讲一下吗？', likes: 5, status: 'approved', created_at: '2025-04-29T10:15:00Z' },
  { id: 4, article_id: 1, user_id: null, nickname: '路过的小星星', avatar_color: '#fbbf24', content: '🌟🌟🌟🌟🌟 五颗星！', likes: 8, status: 'pending', created_at: '2025-05-03T16:45:00Z' },
  { id: 5, article_id: 3, user_id: 1, nickname: '星屑旅人', avatar_color: '#ff6b9d', content: '期待写出来！夏日祭最棒了🎆', likes: 3, status: 'approved', created_at: '2025-05-10T20:00:00Z' },
  { id: 7, article_id: 4, user_id: null, nickname: '赏樱人', avatar_color: '#fb923c', content: '樱花+算法，绝配！', likes: 7, status: 'pending', created_at: '2025-04-16T11:20:00Z' },
]

let _media: any[] = [
  { id: 1, filename: 'starry-sky-1.jpg', url: '/media/starry-sky-1.jpg', mime_type: 'image/jpeg', size: 2048576, uploaded_by: 1, created_at: '2025-04-20T12:00:00Z' },
  { id: 2, filename: 'sakura-pink.png', url: '/media/sakura-pink.png', mime_type: 'image/png', size: 1048576, uploaded_by: 1, created_at: '2025-04-22T09:30:00Z' },
]

let _settings: any = {
  site_name: '星光夢幻ノ手帳', site_desc: '一个二次元风格的个人博客',
  danmaku_enabled: true, kanban_enabled: true, comment_review: false,
}
const _trend = [
  { day: '05-09', count: 42 }, { day: '05-10', count: 68 }, { day: '05-11', count: 55 },
  { day: '05-12', count: 91 }, { day: '05-13', count: 124 }, { day: '05-14', count: 87 }, { day: '05-15', count: 103 },
]
let _categories: Category[] = [
  { id: 1, name: '技术', slug: 'tech', description: '编程、架构与技术思考', article_count: 3, color: '#638cff', created_at: '2025-01-01T00:00:00Z' },
  { id: 2, name: '生活', slug: 'life', description: '日常随笔与生活记录', article_count: 3, color: '#f472b6', created_at: '2025-01-01T00:00:00Z' },
  { id: 3, name: '随笔', slug: 'note', description: '随手写下的一些想法', article_count: 0, color: '#34d399', created_at: '2025-03-01T00:00:00Z' },
]
let _users: User[] = [
  { id: 1, username: 'admin', email: 'admin@blog.com', is_admin: true, avatar_url: '', created_at: '2025-01-01T00:00:00Z' },
  { id: 2, username: 'CodeRunner', email: 'coder@example.com', is_admin: false, avatar_url: '', created_at: '2025-02-15T00:00:00Z' },
  { id: 3, username: '星屑旅人', email: 'star@example.com', is_admin: false, avatar_url: '', created_at: '2025-03-20T00:00:00Z' },
]
const delay = (ms: number) => new Promise(r => setTimeout(r, ms))
const ok = <T>(data: T): ApiResponse<T> => ({ code: 200, data, message: 'success' })

// ─── Mock implementations ────────────────────────────────
const _mockLogin = (username: string, password: string) =>
  delay(400).then(() =>
    username === 'admin' && password === 'admin123'
      ? ok({ token: 'mock-' + Date.now(), user: { id: 1, username: 'admin', email: 'admin@blog.com', is_admin: true } })
      : { code: 401, data: null, message: '用户名或密码错误' })

const _mockDashboardOverview = () =>
  delay(500).then(() => ok({
    total_articles: _articles.length,
    total_views: _articles.reduce((s: number, a: any) => s + a.view_count, 0),
    total_comments: _comments.length,
    pending_comments: _comments.filter((c: any) => c.status === 'pending').length,
    top_articles: [..._articles].sort((a: any, b: any) => b.view_count - a.view_count).slice(0, 5),
    recent_comments: _comments.slice(0, 5),
  }))

const _mockDashboardTrend = (days = 7) =>
  delay(300).then(() => ok(_trend.slice(-days)))

const _mockArticleList = (params?: PaginationQuery) =>
  delay(300).then(() => {
    let list = [..._articles]
    if (params?.status) list = list.filter(a => a.status === params.status)
    if (params?.keyword) list = list.filter(a => a.title.includes(params.keyword!) || a.excerpt!.includes(params.keyword!))
    const total = list.length
    const p = params?.page ?? 1, l = params?.limit ?? 10
    return ok({ data: list.slice((p - 1) * l, p * l), total, page: p, limit: l })
  })

const _mockArticleGet = (id: number) =>
  delay(200).then(() => {
    const a = _articles.find(x => x.id === id)
    return a ? ok(a) : { code: 404, data: null, message: '文章不存在' }
  })

const _mockArticleCreate = (payload: ArticleForm) =>
  delay(400).then(() => {
    const a = { ...payload, id: _articles.length + 1, slug: payload.title.replace(/\s+/g, '-').toLowerCase().replace(/[^\w-]+/g, ''), view_count: 0, like_count: 0, created_at: new Date().toISOString(), updated_at: new Date().toISOString() }
    _articles.unshift(a)
    return ok(a)
  })

const _mockArticleUpdate = (id: number, payload: ArticleForm) =>
  delay(400).then(() => {
    const idx = _articles.findIndex(a => a.id === id)
    if (idx === -1) return { code: 404, data: null, message: '文章不存在' }
    _articles[idx] = { ..._articles[idx], ...payload, updated_at: new Date().toISOString() }
    return ok(_articles[idx])
  })

const _mockArticleDelete = (id: number) =>
  delay(300).then(() => {
    const idx = _articles.findIndex(a => a.id === id)
    if (idx === -1) return { code: 404, data: null, message: '文章不存在' }
    _articles.splice(idx, 1)
    return ok(undefined)
  })

const _mockArticleBatchDelete = (ids: number[]) =>
  delay(400).then(() => {
    _articles = _articles.filter(a => !ids.includes(a.id))
    return ok(undefined)
  })

const _mockCommentList = (params?: { page?: number; limit?: number; status?: string }) =>
  delay(300).then(() => {
    let list = [..._comments]
    if (params?.status) list = list.filter(c => c.status === params.status)
    const total = list.length
    const p = params?.page ?? 1, l = params?.limit ?? 10
    return ok({ data: list.slice((p - 1) * l, p * l), total, page: p, limit: l })
  })

const _mockCommentApprove = (id: number) =>
  delay(200).then(() => {
    const c = _comments.find(x => x.id === id)
    if (c) c.status = 'approved'
    return c ? ok(undefined) : { code: 404, data: null, message: '评论不存在' }
  })

const _mockCommentReject = (id: number) =>
  delay(200).then(() => {
    const c = _comments.find(x => x.id === id)
    if (c) c.status = 'rejected'
    return c ? ok(undefined) : { code: 404, data: null, message: '评论不存在' }
  })

const _mockCommentDelete = (id: number) =>
  delay(200).then(() => {
    const idx = _comments.findIndex(c => c.id === id)
    if (idx === -1) return { code: 404, data: null, message: '评论不存在' }
    _comments.splice(idx, 1)
    return ok(undefined)
  })

const _mockMediaList = () =>
  delay(300).then(() => ok([..._media]))

const _mockMediaUpload = (file: File) =>
  delay(500).then(() => {
    const m: any = { id: _media.length + 1, filename: file.name, url: '/media/uploaded/' + file.name, mime_type: file.type, size: file.size, uploaded_by: 1, created_at: new Date().toISOString() }
    _media.unshift(m)
    return ok(m)
  })

const _mockMediaDelete = (id: number) =>
  delay(200).then(() => {
    const idx = _media.findIndex(m => m.id === id)
    if (idx === -1) return { code: 404, data: null, message: '文件不存在' }
    _media.splice(idx, 1)
    return ok(undefined)
  })

const _mockSettingsGet = () =>
  delay(200).then(() => ok({ ..._settings }))

const _mockSettingsUpdate = (payload: Partial<SiteSettings>) =>
  delay(300).then(() => { Object.assign(_settings, payload); return ok({ ..._settings }) })

const _mockCategoryList = () =>
  delay(200).then(() => ok(_categories.map(c => ({ ...c, article_count: _articles.filter((a: any) => a.category === c.slug).length }))))

const _mockCategoryCreate = (payload: CategoryForm) =>
  delay(300).then(() => {
    const c: Category = { id: _categories.length + 1, ...payload, article_count: 0, created_at: new Date().toISOString() }
    _categories.unshift(c)
    return ok(c)
  })

const _mockCategoryUpdate = (id: number, payload: CategoryForm) =>
  delay(300).then(() => {
    const idx = _categories.findIndex(c => c.id === id)
    if (idx === -1) return { code: 404, data: null, message: '分类不存在' }
    _categories[idx] = { ..._categories[idx], ...payload }
    return ok(_categories[idx])
  })

const _mockCategoryDelete = (id: number) =>
  delay(300).then(() => {
    const idx = _categories.findIndex(c => c.id === id)
    if (idx === -1) return { code: 404, data: null, message: '分类不存在' }
    _categories.splice(idx, 1)
    return ok(undefined)
  })

const _mockUserList = () =>
  delay(200).then(() => ok(_users))

const _mockUserUpdateRole = (id: number, payload: { is_admin: boolean }) =>
  delay(200).then(() => {
    const u = _users.find(u => u.id === id)
    if (!u) return { code: 404, data: null, message: '用户不存在' }
    u.is_admin = payload.is_admin
    return ok(u)
  })

const _mockUserDelete = (id: number) =>
  delay(200).then(() => {
    const idx = _users.findIndex(u => u.id === id)
    if (idx === -1) return { code: 404, data: null, message: '用户不存在' }
    _users.splice(idx, 1)
    return ok(undefined)
  })
