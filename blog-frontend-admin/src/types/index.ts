// ============== 基础类型 ==============

export interface Article {
  id: number
  title: string
  slug: string
  excerpt: string
  content: string
  category: string
  status: 'draft' | 'published'
  cover: string
  view_count: number
  like_count: number
  created_at: string
  updated_at: string
  comments?: Comment[]
  selected?: boolean   // UI-only flag for batch-delete checkbox
}

export interface Comment {
  id: number
  article_id: number
  user_id: number | null
  nickname: string
  avatar_color: string
  content: string
  likes: number
  status: 'pending' | 'approved' | 'rejected'
  created_at: string
}

export interface Media {
  id: number
  filename: string
  url: string
  mime_type: string
  size: number
  uploaded_by: number
  created_at: string
}

export interface DashboardStats {
  total_articles: number
  total_views: number
  total_comments: number
  pending_comments: number
  top_articles: Array<{ id: number; title: string; view_count: number; like_count: number }>
  recent_comments: Comment[]
}

export interface ArticleForm {
  title: string
  slug: string
  excerpt: string
  content: string
  category: string
  status: 'draft' | 'published'
  cover: string
}

export interface SiteSettings {
  site_name: string
  site_desc: string
  danmaku_enabled: boolean
  kanban_enabled: boolean
  comment_review: boolean
}

export interface Category {
  id: number
  name: string
  slug: string
  description: string
  article_count: number
  color: string
  created_at: string
}

export interface CategoryForm {
  name: string
  slug: string
  description: string
  color: string
}

export interface User {
  id: number
  username: string
  email: string
  is_admin: boolean
  avatar_url: string
  created_at: string
}

export interface PaginationQuery {
  page?: number
  limit?: number
  status?: string
  keyword?: string
}

// ============== API 响应包装 ==============

export interface ApiResponse<T = any> {
  code: number
  data: T
  message: string
}