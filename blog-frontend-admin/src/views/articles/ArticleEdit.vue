<script setup lang="ts">
import { ref, watch, computed, onMounted, onUnmounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useCategoriesStore } from '@/stores/categories'
import { articleApi } from '@/api/client'
import { useMessage, useNotification, useLoadingBar } from 'naive-ui'
import Vditor from 'vditor'
import 'vditor/dist/index.css'

// ── Props ──────────────────────────────────────────────────
const props = defineProps<{ isNew?: boolean }>()
const isNew = computed(() => Boolean(props.isNew))

// ── Router ─────────────────────────────────────────────────
const route  = useRoute()
const router = useRouter()
const articleId = route.params.id ? Number(route.params.id) : undefined

// ── Store ──────────────────────────────────────────────────
const categoriesStore = useCategoriesStore()
const categories = ref<{ label: string; value: string }[]>([])

// ── Form state ──────────────────────────────────────────────
const loading = ref(false)
const articleForm = ref({
  title: '',
  slug: '',
  excerpt: '',
  content: '',
  category: '',
  status: 'published' as 'published' | 'draft',
  cover: '',
})

// ── Naive UI discrete APIs ──────────────────────────────────
const message     = useMessage()
const notification = useNotification()
const loadingBar  = useLoadingBar()

// ── Vditor instance ─────────────────────────────────────────
let vditorInstance: null | Vditor = null

// ── Init ───────────────────────────────────────────────────
onMounted(async () => {
  await categoriesStore.fetchList()
  categoriesStore.list.forEach(cat => {
    categories.value.push({ label: cat.name, value: cat.slug })
  })

  if (!isNew.value && articleId !== undefined) {
    loadArticle(articleId)
  } else {
    initVditor()
  }
})

// ── Auto-slug from title ────────────────────────────────────
function slugifyTitle(title: string): string {
  // Keep all Unicode letters/numbers (CJK inclusive), strip only symbols/emoji
  return title
    .toLowerCase()
    .trim()
    .replace(/\s+/g, '-')
    .replace(/[^\p{L}\p{N}-]+/gu, '')
    .replace(/^-+|-+$/g, '')
}

// Reset slug whenever title changes (user may have typed a CJK title)
watch(
  () => articleForm.value.title,
  (newTitle) => {
    if (!articleForm.value.slug && newTitle) {
      articleForm.value.slug = slugifyTitle(newTitle)
    }
  },
)

// ── Load existing article ───────────────────────────────────
async function loadArticle(id: number) {
  loadingBar.start()
  try {
    const resp = await articleApi.getArticle(id)
    if (resp.code === 200 && resp.data) {
      const d = resp.data
      articleForm.value = {
        title:    d.title,
        slug:     d.slug,
        excerpt:  d.excerpt || '',
        content:  d.content || '',
        category: d.category,
        status:   d.status,
        cover:    d.cover || '',
      }
      initVditor()
    } else {
      message.error(resp.message || '加载文章失败')
    }
  } catch (e: any) {
    message.error(e.message || '加载文章失败')
  } finally {
    loadingBar.finish()
  }
}

// ── Vditor ──────────────────────────────────────────────────
function initVditor() {
  if (vditorInstance) vditorInstance.destroy()
  vditorInstance = null
  try {
    const created = new Vditor('vditor-editor', {
      height: 400,
      tab: '\t',
      mode: 'sv',
      lang: 'zh_CN',
      value: articleForm.value.content,
      toolbar: [
        'emoji', 'headings', 'bold', 'italic', 'strike', 'line', 'quote',
        'list', 'ordered-list', 'check', 'code', 'inline-code', 'link',
        'image', 'table', 'hr', 'indent', 'outdent', 'undo', 'redo',
        'preview', 'fullscreen', 'info', 'help',
      ],
      placeholder: '在此输入文章内容...',
      customWysiwygToolbar: () => {},
    })
    if (created) {
      vditorInstance = created
    }
  } catch (_e) {
    vditorInstance = null
  }
}

function handleVditorValueChange(v: string) {
  articleForm.value.content = v
}

// ── Submit ──────────────────────────────────────────────────
async function submitForm() {
  if (!articleForm.value.title.trim()) {
    message.warning('请输入文章标题')
    return
  }
  if (!articleForm.value.category) {
    message.warning('请选择文章分类')
    return
  }
  if (!vditorInstance) {
    message.warning('编辑器尚未初始化')
    return
  }

  articleForm.value.content = vditorInstance.getValue()

  loadingBar.start()
  try {
    const resp = isNew.value
      ? await articleApi.createArticle(articleForm.value)
      : await articleApi.updateArticle(articleId!, articleForm.value)

    const isSuccess = resp.code >= 200 && resp.code < 300
    if (isSuccess) {
      message.success(isNew.value ? '文章创建成功' : '文章更新成功')
      router.push({ path: '/articles' })
    } else {
      message.error(resp.message || '操作失败')
    }
  } catch (e: any) {
    message.error(e.message || '操作失败')
  } finally {
    loadingBar.finish()
  }
}

// ── Cleanup ─────────────────────────────────────────────────
onUnmounted(() => {
  if (vditorInstance) vditorInstance.destroy()
})
</script>

<template>
  <div class="article-edit-page">
    <div class="page-header">
      <h1 class="page-title">{{ isNew ? '新建文章' : '编辑文章' }}</h1>
      <div class="header-actions">
        <button class="action-btn" @click="router.push({ path: '/articles' })">
          返回列表
        </button>
        <button class="action-btn primary" @click="submitForm">
          {{ isNew ? '创建文章' : '更新文章' }}
        </button>
      </div>
    </div>

    <div v-if="loading" class="loading-container">
      <div class="loading-spinner">加载中...</div>
    </div>

    <form @submit.prevent="submitForm" class="article-edit-form">
      <div class="form-group">
        <label class="form-label">标题 *</label>
        <input v-model="articleForm.title" placeholder="请输入文章标题" class="form-input" />
        <span class="form-hint">标题将自动生成URL别名（slug）</span>
      </div>

      <div class="form-group">
        <label class="form-label">URL别名 (Slug)</label>
        <input v-model="articleForm.slug" placeholder="自动生成，可手动修改" class="form-input" />
        <span class="form-hint">仅支持小写字母、数字、连字符和下划线</span>
      </div>

      <div class="form-group">
        <label class="form-label">摘要</label>
        <textarea v-model="articleForm.excerpt" rows="3"
                  placeholder="文章摘要，用于列表页展示" class="form-input"></textarea>
      </div>

      <div class="form-group">
        <label class="form-label">分类 *</label>
        <select v-model="articleForm.category" class="form-select">
          <option value="">请选择分类</option>
          <option v-for="cat in categories" :key="cat.value" :value="cat.value">
            {{ cat.label }}
          </option>
        </select>
      </div>

      <div class="form-group">
        <label class="form-label">状态</label>
        <div class="radio-group">
          <label class="radio-label">
            <input type="radio" value="published" v-model="articleForm.status" /> 已发布
          </label>
          <label class="radio-label">
            <input type="radio" value="draft" v-model="articleForm.status" /> 草稿
          </label>
        </div>
      </div>

      <div class="form-group">
        <label class="form-label">封面 (渐变色)</label>
        <input v-model="articleForm.cover"
               placeholder="例如：linear-gradient(135deg, #667eea 0%, #764ba2 100%)"
               class="form-input" />
        <span class="form-hint">支持CSS渐变函数，用于文章卡片封面背景</span>
      </div>

      <div class="form-group">
        <label class="form-label">文章内容 *</label>
        <div id="vditor-editor" class="vditor-container"></div>
      </div>
    </form>
  </div>
</template>

<style scoped>
.article-edit-page { max-width: 1000px; margin: 0 auto; }
.page-header { display: flex; align-items: center; justify-content: space-between; margin-bottom: 24px; }
.page-title { font-size: 22px; font-weight: 600; color: #e2e8f0; }
.header-actions { display: flex; gap: 10px; }
.action-btn { padding: 8px 20px; border: none; border-radius: 8px; font-size: 13px; font-weight: 500; cursor: pointer; transition: all .15s; background: rgba(99,140,255,.1); color: #dde4f0; border: 1px solid rgba(99,140,255,.2); }
.action-btn:hover { background: rgba(99,140,255,.2); }
.action-btn.primary { background: #638cff; color: #fff; border-color: transparent; }
.action-btn.primary:hover { background: #4a6de0; }

.article-edit-form { background: #161e2e; border: 1px solid rgba(99,140,255,.08); border-radius: 10px; padding: 24px; }
.form-group { margin-bottom: 20px; }
.form-label { display: block; margin-bottom: 8px; font-size: 13px; color: #dde4f0; }
.form-input,
.form-select {
  width: 100%; padding: 10px 12px; background: #0c1018;
  border: 1px solid rgba(99,140,255,.15); border-radius: 6px;
  color: #dde4f0; font-size: 13px; outline: none;
}
.form-input:focus, .form-select:focus { border-color: #638cff; }
.form-input::placeholder { color: #6b7a99; }
.form-hint { display: block; margin-top: 6px; font-size: 11px; color: #6b7a99; }
.radio-group { display: flex; gap: 20px; align-items: center; }
.radio-label { display: flex; align-items: center; gap: 6px; cursor: pointer; font-size: 13px; color: #dde4f0; }
.radio-label input { width: 16px; height: 16px; cursor: pointer; }
.vditor-container { border: 1px solid rgba(99,140,255,.15); border-radius: 6px; height: 400px; }
.loading-container { text-align: center; padding: 80px; color: #6b7a99; }
.loading-spinner { font-size: 14px; color: #638cff; }
</style>
