import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { articleApi, commentApi, mediaApi, settingsApi, categoryApi, userApi, loginApi, dashboardApi } from '@/api/client'

describe('API Client', () => {
  const originalEnv = import.meta.env

  beforeEach(() => {
    vi.resetAllMocks()
    // Default to mock mode for tests unless overridden
    import.meta.env = {
      ...originalEnv,
      VITE_USE_MOCK: 'true'
    } as any
  })

  afterEach(() => {
    import.meta.env = originalEnv
  })

  describe('loginApi', () => {
    it('returns success with valid credentials in mock mode', async () => {
      const res = await loginApi('admin', 'admin123')
      expect(res.code).toBe(200)
      expect(res.data.token).toMatch(/^mock-/)
      expect(res.data.user.username).toBe('admin')
    })

    it('returns 401 with invalid credentials in mock mode', async () => {
      const res = await loginApi('wrong', 'wrong')
      expect(res.code).toBe(401)
      expect(res.data).toBeNull()
    })
  })

  describe('articleApi', () => {
    it('list returns paged articles in mock mode', async () => {
      const res = await articleApi.list({ page: 1, limit: 10 })
      expect(res.code).toBe(200)
      expect(Array.isArray(res.data.data)).toBe(true)
      expect(res.data.total).toBeGreaterThan(0)
      expect(res.data.page).toBe(1)
      expect(res.data.limit).toBe(10)
    })

    it('list filters by status in mock mode', async () => {
      const res = await articleApi.list({ status: 'published' })
      expect(res.code).toBe(200)
      expect(res.data.data.every((a: any) => a.status === 'published')).toBe(true)
    })

    it('list filters by keyword in mock mode', async () => {
      const res = await articleApi.list({ keyword: 'Go' })
      expect(res.code).toBe(200)
      expect(res.data.data.some((a: any) =>
        a.title.includes('Go') || a.excerpt.includes('Go')
      )).toBe(true)
    })

    it('get returns article by id in mock mode', async () => {
      const res = await articleApi.get(1)
      expect(res.code).toBe(200)
      expect(res.data.id).toBe(1)
      expect(res.data.title).toBeTruthy()
    })

    it('get returns 404 for non-existent id in mock mode', async () => {
      const res = await articleApi.get(999)
      expect(res.code).toBe(404)
    })

    it('create adds a new article in mock mode', async () => {
      const payload = { title: 'New Article', slug: 'new-article', excerpt: 'excerpt', content: 'content', category: 'tech', status: 'draft' as const, cover: 'cover' }
      const res = await articleApi.create(payload)
      expect(res.code).toBe(200)
      expect(res.data.id).toBeGreaterThan(0)
      expect(res.data.title).toBe('New Article')
    })

    it('update modifies an article in mock mode', async () => {
      const res = await articleApi.update(1, { title: 'Updated Title' } as any)
      expect(res.code).toBe(200)
      expect(res.data.title).toBe('Updated Title')
    })

    it('delete removes an article in mock mode', async () => {
      const before = (await articleApi.list()).data.data
      const lastId = before[before.length - 1].id
      const res = await articleApi.delete(lastId)
      expect(res.code).toBe(200)
      const after = (await articleApi.list()).data.data
      expect(after.find((a: any) => a.id === lastId)).toBeUndefined()
    })

    it('batchDelete removes multiple articles in mock mode', async () => {
      const before = (await articleApi.list({ limit: 100 })).data.data
      const ids = before.slice(0, 2).map((a: any) => a.id)
      const res = await articleApi.batchDelete(ids)
      expect(res.code).toBe(200)
    })
  })

  // Test that the API functions exist and are callable (real mode would be tested separately with actual backend)
  describe('API structure', () => {
    it('should have all expected API functions', () => {
      expect(typeof articleApi.list).toBe('function')
      expect(typeof articleApi.get).toBe('function')
      expect(typeof articleApi.create).toBe('function')
      expect(typeof articleApi.update).toBe('function')
      expect(typeof articleApi.delete).toBe('function')
      expect(typeof articleApi.batchDelete).toBe('function')
      
      expect(typeof commentApi.list).toBe('function')
      expect(typeof commentApi.approve).toBe('function')
      expect(typeof commentApi.delete).toBe('function')
      
      expect(typeof mediaApi.list).toBe('function')
      expect(typeof mediaApi.upload).toBe('function')
      expect(typeof mediaApi.delete).toBe('function')
      
      expect(typeof settingsApi.get).toBe('function')
      expect(typeof settingsApi.update).toBe('function')
      
      expect(typeof categoryApi.list).toBe('function')
      expect(typeof categoryApi.create).toBe('function')
      expect(typeof categoryApi.update).toBe('function')
      expect(typeof categoryApi.delete).toBe('function')
      
      expect(typeof userApi.list).toBe('function')
      expect(typeof userApi.updateRole).toBe('function')
      expect(typeof userApi.delete).toBe('function')
      
      expect(typeof loginApi).toBe('function')
      expect(typeof dashboardApi.overview).toBe('function')
      expect(typeof dashboardApi.trend).toBe('function')
    })
  })
  })