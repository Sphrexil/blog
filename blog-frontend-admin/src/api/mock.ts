import type { Article, Comment, Media, DashboardStats, ArticleForm, SiteSettings, Category, CategoryForm, User } from '@/types'

// ============== 模拟数据 ==============

let mockArticles: Article[] = [
  { id: 1, title: '致那些陪我看星星的人们', slug: 'zhi-na-xie-peng-ni-kan-xing-xing-de-ren-men', excerpt: '在无数个夜晚，我仰望星空，寻找属于我们的光芒。', content: '# 致那些陪我看星星的人们\n\n在无数个夜晚，我仰望星空，寻找属于我们的光芒。\n\n> 每一颗星星都是一个未说完的故事。', category: 'life', status: 'published', cover: 'linear-gradient(135deg, #667eea 0%, #764ba2 100%)', view_count: 2341, like_count: 187, created_at: '2025-05-01T10:00:00Z', updated_at: '2025-05-01T10:00:00Z' },
  { id: 2, title: 'Go 并发模式实战备忘录', slug: 'go-bing-fa-mo-shi-shi-zhan-bei-wang-lu', excerpt: '从 select 到 errgroup，Go 并发原语的最佳实践总结。', content: '# Go 并发模式实战备忘录\n\n## select 多路复用\n```go\nselect {\ncase msg := <-ch1:\n    fmt.Println(msg)\ncase msg := <-ch2:\n    fmt.Println(msg)\ncase <-time.After(1 * time.Second):\n    fmt.Println("timeout")\n}\n```', category: 'tech', status: 'published', cover: 'linear-gradient(135deg, #f093fb 0%, #f5576c 100%)', view_count: 1872, like_count: 134, created_at: '2025-04-28T14:30:00Z', updated_at: '2025-04-28T14:30:00Z' },
  { id: 3, title: '【草稿】夏日祭回忆录', slug: 'cao-gao-xia-ri-jiao-hui-yi-lu', excerpt: '祭典的灯火、浴衣的少女、金鱼捞起的夏天。', content: '# 夏日祭回忆录\n\n那段关于青春和祭典的记忆...', category: 'life', status: 'draft', cover: 'linear-gradient(135deg, #ffecd2 0%, #fcb69f 100%)', view_count: 0, like_count: 0, created_at: '2025-05-10T09:00:00Z', updated_at: '2025-05-10T09:00:00Z' },
  { id: 4, title: '樱花树下的算法课', slug: 'ying-hua-shu-xia-de-suan-fa-ke', excerpt: '用分治的思想，赏一场完整的樱花。', content: '# 樱花树下的算法课\n\n归并排序就像樱花飘落...', category: 'tech', status: 'published', cover: 'linear-gradient(135deg, #a18cd1 0%, #fbc2eb 100%)', view_count: 956, like_count: 72, created_at: '2025-04-15T08:00:00Z', updated_at: '2025-04-15T08:00:00Z' },
  { id: 5, title: '深夜厨房：关东煮配方', slug: 'shen-ye-chu-fang-guan-dong-zhu-pei-fang', excerpt: '一个人的深夜食堂，从一锅高汤开始。', content: '# 深夜厨房\n\n## 关东煮高汤\n1. 昆布 20g\n2. 木鱼花 30g\n3. 水 1000ml', category: 'life', status: 'published', cover: 'linear-gradient(135deg, #ff9a9e 0%, #fecfef 100%)', view_count: 634, like_count: 45, created_at: '2025-04-01T19:00:00Z', updated_at: '2025-04-01T19:00:00Z' },
  { id: 6, title: 'TypeScript 5.0 踩坑指南', slug: 'typescript-50-cai-keng-zhi-nan', excerpt: '装饰器、模式匹配、新的类型体操技巧。', content: '# TypeScript 5.0 踩坑指南\n\n## 装饰器变化\n```ts\ndecorator function bound(_: any, context: any) { ... }\n```', category: 'tech', status: 'draft', cover: 'linear-gradient(135deg, #89f7fe 0%, #66a6ff 100%)', view_count: 0, like_count: 0, created_at: '2025-05-12T11:00:00Z', updated_at: '2025-05-12T11:00:00Z' }
]

let mockComments: Comment[] = [
  { id: 1, article_id: 1, user_id: 1, nickname: '星屑旅人', avatar_color: '#ff6b9d', content: '每次看完你的文章都觉得星空更近了✨', likes: 23, status: 'approved', created_at: '2025-05-02T08:30:00Z' },
  { id: 2, article_id: 1, user_id: null, nickname: '匿名猫猫', avatar_color: '#a78bfa', content: '第二段那段描写真的好美，收藏了！', likes: 11, status: 'approved', created_at: '2025-05-02T14:22:00Z' },
  { id: 3, article_id: 2, user_id: 2, nickname: 'CodeRunner', avatar_color: '#60a5fa', content: 'errgroup 的 timeout 处理能再细讲一下吗？', likes: 5, status: 'approved', created_at: '2025-04-29T10:15:00Z' },
  { id: 4, article_id: 1, user_id: null, nickname: '路过的小星星', avatar_color: '#fbbf24', content: '🌟🌟🌟🌟🌟 五颗星！', likes: 8, status: 'pending', created_at: '2025-05-03T16:45:00Z' },
  { id: 5, article_id: 3, user_id: 1, nickname: '星屑旅人', avatar_color: '#ff6b9d', content: '期待写出来！夏日祭最棒了🎆', likes: 3, status: 'approved', created_at: '2025-05-10T20:00:00Z' },
  { id: 6, article_id: 2, user_id: null, nickname: '技术喵', avatar_color: '#34d399', content: '总结得太到位了，go:generate 那块我之前一直踩坑', likes: 15, status: 'approved', created_at: '2025-04-30T09:00:00Z' },
  { id: 7, article_id: 4, user_id: null, nickname: '赏樱人', avatar_color: '#fb923c', content: '樱花+算法，绝配！', likes: 7, status: 'pending', created_at: '2025-04-16T11:20:00Z' }
]

let mockMedia: Media[] = [
  { id: 1, filename: 'starry-sky-1.jpg', url: '/media/starry-sky-1.jpg', mime_type: 'image/jpeg', size: 2048576, uploaded_by: 1, created_at: '2025-04-20T12:00:00Z' },
  { id: 2, filename: 'sakura-pink.png', url: '/media/sakura-pink.png', mime_type: 'image/png', size: 1048576, uploaded_by: 1, created_at: '2025-04-22T09:30:00Z' },
  { id: 3, filename: 'blog-banner.webp', url: '/media/blog-banner.webp', mime_type: 'image/webp', size: 5242880, uploaded_by: 1, created_at: '2025-05-01T15:00:00Z' },
  { id: 4, filename: 'avatar-nya.jpg', url: '/media/avatar-nya.jpg', mime_type: 'image/jpeg', size: 314572, uploaded_by: 1, created_at: '2025-05-05T18:45:00Z' }
]

let mockCategories: Category[] = [
  { id: 1, name: '技术', slug: 'tech', description: '编程、架构与技术思考', article_count: mockArticles.filter(a => a.category === 'tech').length, color: '#638cff', created_at: '2025-01-01T00:00:00Z' },
  { id: 2, name: '生活', slug: 'life', description: '日常随笔与生活记录', article_count: mockArticles.filter(a => a.category === 'life').length, color: '#f472b6', created_at: '2025-01-01T00:00:00Z' },
  { id: 3, name: '随笔', slug: 'note', description: '随手写下的一些想法', article_count: 0, color: '#34d399', created_at: '2025-03-01T00:00:00Z' },
]

let mockUsers: User[] = [
  { id: 1, username: 'admin', email: 'admin@blog.com', is_admin: true, avatar_url: '', created_at: '2025-01-01T00:00:00Z' },
  { id: 2, username: 'CodeRunner', email: 'coder@example.com', is_admin: false, avatar_url: '', created_at: '2025-02-15T00:00:00Z' },
  { id: 3, username: '星屑旅人', email: 'star@example.com', is_admin: false, avatar_url: '', created_at: '2025-03-20T00:00:00Z' },
]

const mockSettings: SiteSettings = {
  site_name: '星光夢幻ノ手帳',
  site_desc: '一个二次元风格的个人博客——记录星光与梦想',
  danmaku_enabled: true,
  kanban_enabled: true,
  comment_review: false
}

const mockTrendData = [
  { day: '05-09', count: 42 },
  { day: '05-10', count: 68 },
  { day: '05-11', count: 55 },
  { day: '05-12', count: 91 },
  { day: '05-13', count: 124 },
  { day: '05-14', count: 87 },
  { day: '05-15', count: 103 }
]

// ============== Mock Service ==============

const delay = (ms: number) => new Promise(resolve => setTimeout(resolve, ms))

// -- 文章 CRUD --
export async function mockFetchArticles(page = 1, limit = 10, status?: string, keyword?: string) {
  await delay(300)
  let list = [...mockArticles]
  if (status) list = list.filter(a => a.status === status)
  if (keyword) list = list.filter(a => a.title.includes(keyword) || a.excerpt.includes(keyword))
  const total = list.length
  const start = (page - 1) * limit
  const data = list.slice(start, start + limit)
  return { data, total, page, limit }
}

export async function mockFetchArticle(id: number) {
  await delay(200)
  const article = mockArticles.find(a => a.id === id)
  if (!article) throw new Error('文章不存在')
  return article
}

export async function mockCreateArticle(payload: ArticleForm) {
  await delay(400)
  const newArticle: Article = {
    id: mockArticles.length + 1,
    ...payload,
    slug: payload.title.replace(/\s+/g, '-').toLowerCase().replace(/[^\w-]+/g, ''),
    view_count: 0,
    like_count: 0,
    created_at: new Date().toISOString(),
    updated_at: new Date().toISOString()
  }
  mockArticles.unshift(newArticle)
  return newArticle
}

export async function mockUpdateArticle(id: number, payload: ArticleForm) {
  await delay(400)
  const idx = mockArticles.findIndex(a => a.id === id)
  if (idx === -1) throw new Error('文章不存在')
  mockArticles[idx] = { ...mockArticles[idx], ...payload, updated_at: new Date().toISOString() }
  return mockArticles[idx]
}

export async function mockDeleteArticle(id: number) {
  await delay(300)
  const idx = mockArticles.findIndex(a => a.id === id)
  if (idx === -1) throw new Error('文章不存在')
  mockArticles.splice(idx, 1)
}

export async function mockBatchDeleteArticles(ids: number[]) {
  await delay(400)
  mockArticles = mockArticles.filter(a => !ids.includes(a.id))
}

// -- 评论 --
export async function mockFetchComments(page = 1, limit = 10, status?: string) {
  await delay(300)
  let list = [...mockComments]
  if (status) list = list.filter(c => c.status === status)
  const total = list.length
  const start = (page - 1) * limit
  const data = list.slice(start, start + limit)
  return { data, total, page, limit }
}

export async function mockApproveComment(id: number) {
  await delay(200)
  const comment = mockComments.find(c => c.id === id)
  if (!comment) throw new Error('评论不存在')
  comment.status = 'approved'
}

export async function mockDeleteComment(id: number) {
  await delay(200)
  const idx = mockComments.findIndex(c => c.id === id)
  if (idx === -1) throw new Error('评论不存在')
  mockComments.splice(idx, 1)
}

// -- 媒体 --
export async function mockFetchMedia() {
  await delay(300)
  return [...mockMedia]
}

export async function mockUploadMedia(file: File) {
  await delay(500)
  const newMedia: Media = {
    id: mockMedia.length + 1,
    filename: file.name,
    url: `/media/uploaded/${file.name}`,
    mime_type: file.type,
    size: file.size,
    uploaded_by: 1,
    created_at: new Date().toISOString()
  }
  mockMedia.unshift(newMedia)
  return newMedia
}

export async function mockDeleteMedia(id: number) {
  await delay(200)
  const idx = mockMedia.findIndex(m => m.id === id)
  if (idx === -1) throw new Error('文件不存在')
  mockMedia.splice(idx, 1)
}

// -- 设置 --
export async function mockFetchSettings() {
  await delay(200)
  return { ...mockSettings }
}

export async function mockUpdateSettings(payload: Partial<SiteSettings>) {
  await delay(300)
  Object.assign(mockSettings, payload)
  return mockSettings
}

// -- 看板 --
export async function mockFetchDashboardStats() {
  await delay(400)
  return {
    total_articles: mockArticles.length,
    total_views: mockArticles.reduce((s, a) => s + a.view_count, 0),
    total_comments: mockComments.length,
    pending_comments: mockComments.filter(c => c.status === 'pending').length,
    top_articles: [...mockArticles].sort((a, b) => b.view_count - a.view_count).slice(0, 5).map(a => ({
      id: a.id, title: a.title, view_count: a.view_count, like_count: a.like_count
    })),
    recent_comments: mockComments.slice(0, 5)
  } satisfies DashboardStats
}

export async function mockFetchTrend(days = 7) {
  await delay(300)
  return mockTrendData.slice(-days)
}

// -- 认证 --
export async function mockLogin(username: string, password: string) {
  await delay(500)
  if (username === 'admin' && password === 'admin123') {
    return {
      token: 'mock-jwt-token-admin-' + Date.now(),
      user: { id: 1, username: 'admin', email: 'admin@blog.com', is_admin: true }
    }
  }
  throw new Error('用户名或密码错误')
}

// -- 分类 --
export async function mockFetchCategories() {
  await delay(200)
  return [...mockCategories]
}

export async function mockCreateCategory(payload: CategoryForm) {
  await delay(300)
  const newCat: Category = {
    id: mockCategories.length + 1,
    ...payload,
    article_count: 0,
    created_at: new Date().toISOString()
  }
  mockCategories.unshift(newCat)
  return newCat
}

export async function mockUpdateCategory(id: number, payload: CategoryForm) {
  await delay(300)
  const idx = mockCategories.findIndex(c => c.id === id)
  if (idx === -1) throw new Error('分类不存在')
  mockCategories[idx] = { ...mockCategories[idx], ...payload }
  return mockCategories[idx]
}

export async function mockDeleteCategory(id: number) {
  await delay(300)
  const idx = mockCategories.findIndex(c => c.id === id)
  if (idx === -1) throw new Error('分类不存在')
  mockCategories.splice(idx, 1)
}

// -- 用户 --
export async function mockFetchUsers() {
  await delay(200)
  return [...mockUsers]
}

export async function mockUpdateUserRole(id: number, payload: { is_admin: boolean }) {
  await delay(200)
  const u = mockUsers.find(x => x.id === id)
  if (!u) throw new Error('用户不存在')
  u.is_admin = payload.is_admin
  return u
}

export async function mockDeleteUser(id: number) {
  await delay(200)
  const idx = mockUsers.findIndex(u => u.id === id)
  if (idx === -1) throw new Error('用户不存在')
  mockUsers.splice(idx, 1)
}