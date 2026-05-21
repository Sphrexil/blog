import { describe, it, expect } from 'vitest'
import {
  mockFetchArticles, mockFetchArticle, mockCreateArticle, mockUpdateArticle,
  mockDeleteArticle, mockBatchDeleteArticles,
  mockFetchComments, mockApproveComment, mockDeleteComment,
  mockFetchMedia, mockUploadMedia, mockDeleteMedia,
  mockFetchSettings, mockUpdateSettings,
  mockFetchDashboardStats, mockFetchTrend,
  mockLogin,
  mockFetchCategories, mockCreateCategory, mockUpdateCategory, mockDeleteCategory,
  mockFetchUsers, mockUpdateUserRole, mockDeleteUser
} from './mock'

describe('mockFetchArticles', () => {
  it('returns paginated articles', async () => {
    const res = await mockFetchArticles(1, 10)
    expect(res).toHaveProperty('data')
    expect(res).toHaveProperty('total')
  })
  it('filters by status', () => {
    return mockFetchArticles(1, 100, 'published').then(res => {
      expect(res.data.every((a: any) => a.status === 'published')).toBe(true)
    })
  })
  it('filters by keyword', () => {
    return mockFetchArticles(1, 100, undefined, 'Go').then(res => {
      expect(res.data.some((a: any) => a.title.includes('Go'))).toBe(true)
    })
  })
})

describe('mockFetchArticle', () => {
  it('returns article by id', () => {
    return mockFetchArticle(1).then(a => expect(a.id).toBe(1))
  })
  it('throws for non-existent id', () => {
    return expect(mockFetchArticle(999)).rejects.toThrow('文章不存在')
  })
})

describe('mockCreateArticle', () => {
  it('creates article with auto id and slug', () => {
    return mockCreateArticle({ title: 'Test Post', slug: '', excerpt: '', content: '', category: 'tech', status: 'draft', cover: '' }).then(a => {
      expect(a.id).toBeGreaterThan(0)
      expect(a.slug).toBe('test-post')
    })
  })
})

describe('mockUpdateArticle', () => {
  it('updates article', () => {
    return mockUpdateArticle(1, { title: 'Updated' }).then(a => expect(a.title).toBe('Updated'))
  })
  it('throws for non-existent id', () => {
    return expect(mockUpdateArticle(999, { title: 'x' } as any)).rejects.toThrow('文章不存在')
  })
})

describe('mockDeleteArticle', () => {
  it('deletes article', () => {
    return mockDeleteArticle(6).then(() => expect(true).toBe(true))
  })
  it('throws for non-existent id', () => {
    return expect(mockDeleteArticle(999)).rejects.toThrow('文章不存在')
  })
})

describe('mockBatchDeleteArticles', () => {
  it('batch deletes', () => {
    return mockBatchDeleteArticles([3, 6])
  })
})

describe('mockFetchComments', () => {
  it('returns paginated comments', () => {
    return mockFetchComments().then(res => {
      expect(res.data.length).toBeGreaterThan(0)
      expect(res.total).toBeGreaterThan(0)
    })
  })
})

describe('mockApproveComment', () => {
  it('approves comment', () => {
    return mockApproveComment(4)
  })
  it('throws for non-existent id', () => {
    return expect(mockApproveComment(999)).rejects.toThrow('评论不存在')
  })
})

describe('mockDeleteComment', () => {
  it('deletes comment', () => {
    return mockDeleteComment(4)
  })
  it('throws for non-existent id', () => {
    return expect(mockDeleteComment(999)).rejects.toThrow('评论不存在')
  })
})

describe('mockFetchMedia', () => {
  it('returns media list', () => {
    return mockFetchMedia().then(media => {
      expect(Array.isArray(media)).toBe(true)
    })
  })
})

describe('mockUploadMedia', () => {
  it('uploads file and returns media entry', () => {
    const file = new File(['data'], 'upload-test.png', { type: 'image/png' })
    return mockUploadMedia(file).then(m => {
      expect(m.filename).toBe('upload-test.png')
      expect(m.id).toBeGreaterThan(0)
    })
  })
})

describe('mockDeleteMedia', () => {
  it('deletes media', () => {
    return mockDeleteMedia(1)
  })
  it('throws for non-existent id', () => {
    return expect(mockDeleteMedia(999)).rejects.toThrow('文件不存在')
  })
})

describe('mockFetchSettings', () => {
  it('returns site settings', () => {
    return mockFetchSettings().then(s => {
      expect(s.site_name).toBeTruthy()
      expect(typeof s.danmaku_enabled).toBe('boolean')
    })
  })
})

describe('mockUpdateSettings', () => {
  it('updates and returns settings', () => {
    return mockUpdateSettings({ site_name: 'New Name' }).then(s => {
      expect(s.site_name).toBe('New Name')
    })
  })
})

describe('mockFetchDashboardStats', () => {
  it('returns dashboard stats', () => {
    return mockFetchDashboardStats().then(stats => {
      expect(stats.total_articles).toBeGreaterThanOrEqual(0)
      expect(stats.total_views).toBeGreaterThanOrEqual(0)
      expect(stats.total_comments).toBeGreaterThanOrEqual(0)
      expect(Array.isArray(stats.top_articles)).toBe(true)
      expect(Array.isArray(stats.recent_comments)).toBe(true)
    })
  })
})

describe('mockFetchTrend', () => {
  it('returns 7 days trend by default', () => {
    return mockFetchTrend().then(data => {
      expect(data.length).toBe(7)
    })
  })
  it('returns custom days', () => {
    return mockFetchTrend(5).then(data => {
      expect(data.length).toBe(5)
    })
  })
})

describe('mockLogin', () => {
  it('returns token on valid credentials', () => {
    return mockLogin('admin', 'admin123').then(res => {
      expect(res.token).toMatch(/^mock-jwt-token-admin-/)
      expect(res.user.is_admin).toBe(true)
    })
  })
  it('throws on invalid credentials', () => {
    return expect(mockLogin('x', 'y')).rejects.toThrow('用户名或密码错误')
  })
})

describe('mockFetchCategories', () => {
  it('returns categories', () => {
    return mockFetchCategories().then(cats => {
      expect(Array.isArray(cats)).toBe(true)
      expect(cats[0].name).toBeTruthy()
    })
  })
})

describe('mockCreateCategory', () => {
  it('creates category', () => {
    return mockCreateCategory({ name: 'New Cat', slug: 'new-cat', description: 'desc', color: '#000' }).then(c => {
      expect(c.name).toBe('New Cat')
    })
  })
})

describe('mockUpdateCategory', () => {
  it('updates category', () => {
    return mockUpdateCategory(1, { name: 'Updated Cat' }).then(c => expect(c.name).toBe('Updated Cat'))
  })
  it('throws for non-existent id', () => {
    return expect(mockUpdateCategory(999, { name: 'x' } as any)).rejects.toThrow('分类不存在')
  })
})

describe('mockDeleteCategory', () => {
  it('deletes category', () => {
    return mockDeleteCategory(3)
  })
  it('throws for non-existent id', () => {
    return expect(mockDeleteCategory(999)).rejects.toThrow('分类不存在')
  })
})

describe('mockFetchUsers', () => {
  it('returns users', () => {
    return mockFetchUsers().then(users => {
      expect(Array.isArray(users)).toBe(true)
      expect(users.length).toBeGreaterThan(0)
    })
  })
})

describe('mockUpdateUserRole', () => {
  it('updates role', () => {
    return mockUpdateUserRole(2, { is_admin: true }).then(u => expect(u.is_admin).toBe(true))
  })
  it('throws for non-existent id', () => {
    return expect(mockUpdateUserRole(999, { is_admin: true })).rejects.toThrow('用户不存在')
  })
})

describe('mockDeleteUser', () => {
  it('deletes user', () => {
    return mockDeleteUser(3)
  })
  it('throws for non-existent id', () => {
    return expect(mockDeleteUser(999)).rejects.toThrow('用户不存在')
  })
})
