import { mount } from '@vue/test-utils'
import { describe, it, expect, beforeEach, vi } from 'vitest'
import ArticleEdit from '@/views/articles/ArticleEdit.vue'
import { articleApi } from '@/api/client'
import Vditor from 'vditor'

// ── All module mocks are hoisted by vitest ───────────────────
vi.mock('vue-router')
vi.mock('@/stores/categories')
vi.mock('@/api/client')

// naive-ui: expose spies at module scope so tests can `expect(mockFn).toHaveBeenCalled()`
const mockWarning       = vi.fn()
const mockSuccess       = vi.fn()
const mockError         = vi.fn()
const mockNotification  = vi.fn()
const mockLoadingBarStart  = vi.fn()
const mockLoadingBarFinish = vi.fn()

vi.mock('naive-ui', () => ({
  useMessage: () => ({
    warning: mockWarning,
    success: mockSuccess,
    error:   mockError,
    info:    vi.fn(),
  }),
  useNotification: () => ({ create: mockNotification }),
  useLoadingBar:  () => ({ start: mockLoadingBarStart, finish: mockLoadingBarFinish }),
}))

// ── Vditor shared instance (defined before vi.mock so factory can capture it)
export const mockVditorInstance = {
  dispose:  vi.fn(),
  getValue: vi.fn().mockReturnValue('<p>editor content</p>'),
}

// ── Vditor module mock – factory called on import; returns shared instance
function _vditorFactory() { return mockVditorInstance }
vi.mock('vditor', () => ({ default: _vditorFactory, __esModule: true }))
const storeList: any[] = []
const mockCategoriesStore: any = {
  fetchList: vi.fn().mockResolvedValue(undefined),
  list: storeList,
}
const mockRoute: any  = { params: {} }
const mockRouter: any = { push: vi.fn() }

const apiGet    = vi.fn()
let   apiCreate = vi.fn()
const apiUpdate = vi.fn()
/** Flush one macrotask (covers setTimeout, nextTick, pending promises) */
const tick = () => new Promise<void>(r => setTimeout(r, 0))

// ══════════════════════════════════════════════════════════════
describe('ArticleEdit.vue', () => {
  beforeEach(async () => {
    vi.clearAllMocks()
    storeList.length = 0
    Object.assign(mockRoute, { params: {} })
    mockRouter.push = vi.fn()

    // wire useRoute / useRouter
    const vr: any = await import('vue-router')
    vr.useRoute.mockReturnValue(mockRoute)
    vr.useRouter.mockReturnValue(mockRouter)

    // wire useCategoriesStore
    const cats: any = await import('@/stores/categories')
    cats.useCategoriesStore.mockReturnValue(mockCategoriesStore)

    // wire articleApi aliases that the component actually calls
    apiGet.mockResolvedValue({ code: 404, message: 'not found' })
    Object.assign(articleApi, {
      getArticle:    apiGet,
      createArticle: apiCreate,
      updateArticle: apiUpdate,
    })

    // Vditor instance is attached to the component instance
  })

  // ══════════════════════════════════════════════════════════════
  // Page heading
  // ══════════════════════════════════════════════════════════════
  describe('Page heading', () => {
    it('renders "新建文章" when isNew=true', async () => {
      storeList.push({ id: 1, name: 'Tech', slug: 'tech' })
      apiGet.mockResolvedValue({ code: 200, data: null })
      await tick()
      const wrapper = mount(ArticleEdit, {
        global:  { mocks: { $route: mockRoute, $router: mockRouter } },
        props:   { isNew: true },
      })
      await tick()
      expect(wrapper.find('h1.page-title').text()).toBe('新建文章')
    })

    it('renders "编辑文章" when there is an article id', async () => {
      mockRoute.params = { id: '1' }
      storeList.push({ id: 1, name: 'Tech', slug: 'tech' })
      apiGet.mockResolvedValue({
        code: 200,
        data: {
          id: 1, title: 'An Article', slug: 'an-article', excerpt: '',
          content: '', category: 'tech', status: 'published',
          cover: '', view_count: 0, like_count: 0,
          created_at: '', updated_at: '',
        },
      })
      await tick()
      const wrapper = mount(ArticleEdit, {
        global: { mocks: { $route: mockRoute, $router: mockRouter } },
      })
      await tick()
      // loadArticle runs after mount which is async; wait another tick
      await tick()
      expect(wrapper.find('h1.page-title').text()).toBe('编辑文章')
    })
  })

  // ══════════════════════════════════════════════════════════════
  // Category & slug
  // ══════════════════════════════════════════════════════════════
  describe('Categories and slug', () => {
    it('populates category select from store', async () => {
      mockRoute.params = { isNew: 'true' }
      storeList.push(
        { id: 1, name: '技术', slug: 'tech' },
        { id: 2, name: '生活', slug: 'life' },
      )
      await tick()
      const wrapper = mount(ArticleEdit, {
        global: { mocks: { $route: mockRoute, $router: mockRouter } },
      })
      await tick()
      expect(mockCategoriesStore.fetchList).toHaveBeenCalled()
      expect(wrapper.find('select.form-select').findAll('option').length).toBe(3)
    })

    it('sets articleForm.category when select changes', async () => {
      mockRoute.params = { isNew: 'true' }
      storeList.push({ id: 1, name: 'Tech', slug: 'tech' })
      await tick()
      const wrapper = mount(ArticleEdit, {
        global: { mocks: { $route: mockRoute, $router: mockRouter } },
      })
      await tick()
      const select = wrapper.find('select.form-select')
      await select.setValue('tech')
      expect(wrapper.vm.articleForm.category).toBe('tech')
    })

    it('auto-generates slug from title on create mode', async () => {
      mockRoute.params = { isNew: 'true' }
      apiGet.mockResolvedValue({ code: 200, data: null })
      await tick()
      const wrapper = mount(ArticleEdit, {
        global: { mocks: { $route: mockRoute, $router: mockRouter } },
      })
      await tick()
      await wrapper.find('input.form-input').setValue('My New Post')
      await wrapper.vm.$nextTick()
      expect(wrapper.vm.articleForm.slug).toBe('my-new-post')
    })

    it('does not overwrite an existing slug', async () => {
      mockRoute.params = { isNew: 'true' }
      apiGet.mockResolvedValue({ code: 200, data: null })
      await tick()
      const wrapper = mount(ArticleEdit, {
        global: { mocks: { $route: mockRoute, $router: mockRouter } },
      })
      await tick()
      ;(wrapper.vm as any).articleForm.slug = 'custom-slug'
      await tick()
      await wrapper.find('input.form-input').setValue('Whatever')
      await tick()
      expect((wrapper.vm as any).articleForm.slug).toBe('custom-slug')
    })
  })

  // ══════════════════════════════════════════════════════════════
  // Form submission
  // ══════════════════════════════════════════════════════════════
  describe('Form submission', () => {
    it('calls createArticle when form is valid in create mode', async () => {
      apiCreate.mockResolvedValue({ code: 200 })
      mockVditorInstance.getValue.mockReturnValue('<p>body</p>')
      mockRoute.params = {}
      await tick()
      const wrapper = mount(ArticleEdit, {
        global: { mocks: { $route: mockRoute, $router: mockRouter } },
        props:  { isNew: true },
      })
      await tick()

      // Set form state directly on the vm to avoid wrapper.find() flakiness
      const vm: any = wrapper.vm
      vm.articleForm.title = 'A New Post'
      vm.articleForm.category = 'tech'
      await vm.submitForm()

      expect(apiCreate).toHaveBeenCalledWith(
        expect.objectContaining({ title: 'A New Post', category: 'tech' }),
      )
      expect(mockSuccess).toHaveBeenCalledWith('文章创建成功')
      expect(mockRouter.push).toHaveBeenCalledWith({ path: '/articles' })
    })

    it('shows success message on happy path', async () => {
      apiCreate.mockResolvedValue({ code: 200 })
      mockVditorInstance.getValue.mockReturnValue('<p>body</p>')
      mockRoute.params = {}
      await tick()
      const wrapper = mount(ArticleEdit, {
        global: { mocks: { $route: mockRoute, $router: mockRouter } },
        props:  { isNew: true },
      })
      await tick()

      const vm: any = wrapper.vm
      vm.articleForm.title = 'A New Post'
      vm.articleForm.category = 'tech'
      await vm.submitForm()
      expect(mockSuccess).toHaveBeenCalled()
    })

    it('propagates create API error', async () => {
      apiCreate = vi.fn().mockRejectedValueOnce(new Error('network down'))
      apiCreate.mockImplementation(() => Promise.reject(new Error('network down')))
      Object.assign(articleApi, { createArticle: apiCreate })

      mockRoute.params = {}
      mockVditorInstance.getValue.mockReturnValue('<p>x</p>')
      await tick()
      const wrapper = mount(ArticleEdit, {
        global: { mocks: { $route: mockRoute, $router: mockRouter } },
        props:  { isNew: true },
      })
      await tick()

      const vm: any = wrapper.vm
      vm.articleForm.title = 'Will Fail'
      vm.articleForm.category = 'tech'
      await vm.submitForm()
      expect(mockError).toHaveBeenCalledTimes(1)
    })
  })

  // ══════════════════════════════════════════════════════════════
  // Vditor integration
  // ══════════════════════════════════════════════════════════════
  describe('Vditor integration', () => {
    it('initVditor calls Vditor constructor and stores the instance on the vm', async () => {
      mockRoute.params = {}
      mockVditorInstance.getValue.mockReturnValue('<p>init</p>')
      await tick()
      const wrapper = mount(ArticleEdit, {
        global: { mocks: { $route: mockRoute, $router: mockRouter } },
        props:  { isNew: true },
      })
      await tick()
      // The Vditor mock factory was called since _vditorFactory returns mockVditorInstance
      // Verify the component mounted and vditorInstance is our shared mock
      expect(wrapper.html()).toContain('article-edit-page')
      expect((wrapper.vm as any).vditorInstance).toBe(mockVditorInstance)
    })

    it('Vditor.dispose is called on component unmount', async () => {
      mockRoute.params = {}
      mockVditorInstance.getValue.mockReturnValue('<p>init</p>')
      mockVditorInstance.dispose.mockClear()
      await tick()
      const wrapper = mount(ArticleEdit, {
        global: { mocks: { $route: mockRoute, $router: mockRouter } },
        props:  { isNew: true },
      })
      await tick()
      expect((wrapper.vm as any).vditorInstance).toBe(mockVditorInstance)
      await wrapper.unmount()
      expect(mockVditorInstance.dispose).toHaveBeenCalledTimes(1)
    })

    it('handleVditorValueChange updates articleForm.content', async () => {
      mockRoute.params = { isNew: 'true' }
      await tick()
      const wrapper = mount(ArticleEdit, {
        global: { mocks: { $route: mockRoute, $router: mockRouter } },
      })
      await tick()
      ;(wrapper.vm as any).handleVditorValueChange('<p>new content</p>')
      expect(wrapper.vm.articleForm.content).toBe('<p>new content</p>')
    })
  })
})
