<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useCategoriesStore } from '@/stores/categories'
import { useDialog, useMessage } from 'naive-ui'

const message = useMessage()
const dialog = useDialog()
const store = useCategoriesStore()

const showDialog = ref(false)
const editing = ref(false)
const editingId = ref<number | null>(null)
const form = ref<{ name: string; slug: string; description: string; color: string }>({
  name: '',
  slug: '',
  description: '',
  color: '#638cff'
})

const colorOptions = [
  '#638cff', '#f472b6', '#34d399', '#fbbf24', '#a78bfa',
  '#fb923c', '#22d3ee', '#f87171', '#818cf8', '#2dd4bf'
]

function openCreate() {
  editing.value = false
  editingId.value = null
  form.value = { name: '', slug: '', description: '', color: '#638cff' }
  showDialog.value = true
}

function openEdit(cat: { id: number; name: string; slug: string; description: string; color: string }) {
  editing.value = true
  editingId.value = cat.id
  form.value = { name: cat.name, slug: cat.slug, description: cat.description, color: cat.color }
  showDialog.value = true
}

function closeDialog() {
  showDialog.value = false
}

function generateSlug() {
  form.value.slug = form.value.name
    .replace(/\s+/g, '-')
    .toLowerCase()
    .replace(/[^\w-]+/g, '')
}

async function handleSave() {
  if (!form.value.name.trim()) { message.error('请输入分类名称'); return }
  let res
  if (editing.value && editingId.value) {
    res = await store.update(editingId.value, form.value)
  } else {
    res = await store.create(form.value)
  }
  if (res.code === 200) {
    message.success(editing.value ? '已更新' : '已创建')
    closeDialog()
  } else {
    message.error(res.message || '保存失败')
  }
}

async function handleDelete(id: number) {
  dialog.warning({
    title: '确认删除',
    content: '删除分类后，相关文章的关联信息将保留。',
    positiveText: '删除',
    negativeText: '取消',
    onPositiveClick: async () => {
      const res = await store.remove(id)
      if (res.code === 200) message.success('已删除')
      else message.error(res.message || '删除失败')
    },
  })
}

onMounted(() => { store.fetchList() })
</script>

<template>
  <div class="categories-page">
    <div class="page-header">
      <h1 class="page-title">分类标签</h1>
      <button class="action-btn primary" @click="openCreate">+ 新建分类</button>
    </div>

    <div v-if="store.loading" class="loading-container">
      <div class="loading-spinner">加载中...</div>
    </div>

    <div v-else class="table-wrapper">
      <table class="data-table">
        <thead>
          <tr>
            <th>颜色</th>
            <th>名称</th>
            <th>Slug</th>
            <th>描述</th>
            <th>文章数</th>
            <th>操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="cat in store.list" :key="cat.id">
            <td><span class="color-dot" :style="{ background: cat.color }" /></td>
            <td class="title-cell">{{ cat.name }}</td>
            <td class="slug-cell">{{ cat.slug }}</td>
            <td class="desc-cell">{{ cat.description }}</td>
            <td>{{ cat.article_count }}</td>
            <td class="action-cell">
              <button class="table-btn edit" @click="openEdit(cat)">编辑</button>
              <button class="table-btn delete" @click="handleDelete(cat.id)">删除</button>
            </td>
          </tr>
        </tbody>
      </table>
      <div v-if="!store.list.length" class="empty-state">暂无分类，点击「新建分类」开始设置</div>
    </div>

    <!-- 弹窗 -->
    <div v-if="showDialog" class="modal-overlay" @click.self="closeDialog">
      <div class="modal-card">
        <h2 class="modal-title">{{ editing ? '编辑分类' : '新建分类' }}</h2>
        <div class="modal-body">
          <div class="form-group">
            <label class="form-label">分类名称 *</label>
            <input v-model="form.name" class="form-input" placeholder="如：技术、生活" @input="generateSlug" />
          </div>
          <div class="form-group">
            <label class="form-label">Slug</label>
            <input v-model="form.slug" class="form-input" placeholder="自动生成，英文 URL 友好" />
          </div>
          <div class="form-group">
            <label class="form-label">描述</label>
            <textarea v-model="form.description" class="form-textarea" rows="2" placeholder="简短描述" />
          </div>
          <div class="form-group">
            <label class="form-label">标识颜色</label>
            <div class="color-options">
              <div
                v-for="c in colorOptions" :key="c"
                class="color-option"
                :class="{ selected: form.color === c }"
                :style="{ background: c }"
                @click="form.color = c"
              />
            </div>
          </div>
        </div>
        <div class="modal-footer">
          <button class="modal-btn ghost" @click="closeDialog">取消</button>
          <button class="modal-btn primary" @click="handleSave">{{ editing ? '保存' : '创建' }}</button>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.categories-page { max-width: 960px; margin: 0 auto; }
.page-header { display: flex; align-items: center; justify-content: space-between; margin-bottom: 20px; }
.page-title { font-size: 22px; font-weight: 600; color: #e2e8f0; }
.action-btn { padding: 8px 20px; border: none; border-radius: 8px; font-size: 13px; font-weight: 500; cursor: pointer; color: #0c1018; background: #638cff; transition: background 0.15s; }
.action-btn:hover { background: #4a6de0; }
.action-btn.primary { color: #fff; background: #638cff; }
.action-btn.primary:hover { background: #4a6de0; }

.table-wrapper { background: #161e2e; border: 1px solid rgba(99,140,255,0.08); border-radius: 10px; overflow: hidden; }
.data-table { width: 100%; border-collapse: collapse; font-size: 13px; }
.data-table th { text-align: left; padding: 12px 16px; font-size: 11px; letter-spacing: 0.08em; text-transform: uppercase; color: #6b7a99; border-bottom: 1px solid rgba(99,140,255,0.1); font-weight: 400; }
.data-table td { padding: 12px 16px; border-bottom: 1px solid rgba(255,255,255,0.03); color: #8892b0; }
.data-table tr:hover td { background: rgba(255,255,255,0.015); }
.title-cell { color: #dde4f0; font-weight: 500; }
.slug-cell { font-family: 'JetBrains Mono', monospace; font-size: 11px; color: #4a5568; }
.desc-cell { max-width: 200px; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.color-dot { display: inline-block; width: 14px; height: 14px; border-radius: 50%; }
.action-cell { display: flex; gap: 6px; }
.table-btn { padding: 4px 10px; font-size: 12px; border: 1px solid transparent; border-radius: 4px; cursor: pointer; transition: background 0.15s; }
.table-btn.edit { color: #638cff; background: rgba(99,140,255,0.08); }
.table-btn.edit:hover { background: rgba(99,140,255,0.2); }
.table-btn.delete { color: #f87171; background: rgba(248,113,113,0.08); }
.table-btn.delete:hover { background: rgba(248,113,113,0.2); }
.empty-state { text-align: center; padding: 40px; color: #4a5568; }
.loading-container { text-align: center; padding: 60px; color: #6b7a99; }
.loading-spinner { color: #638cff; }

/* Modal */
.modal-overlay { position: fixed; inset: 0; background: rgba(0,0,0,0.6); display: flex; align-items: center; justify-content: center; z-index: 100; }
.modal-card { width: 480px; background: #1a2240; border: 1px solid rgba(99,140,255,0.15); border-radius: 12px; overflow: hidden; }
.modal-title { padding: 18px 22px; font-size: 16px; font-weight: 600; color: #e2e8f0; border-bottom: 1px solid rgba(99,140,255,0.08); }
.modal-body { padding: 20px 22px; display: flex; flex-direction: column; gap: 14px; }
.form-group { display: flex; flex-direction: column; gap: 5px; }
.form-label { font-size: 12px; color: #8892b0; font-weight: 500; }
.form-input { padding: 9px 12px; background: #0c1018; border: 1px solid rgba(99,140,255,0.15); border-radius: 6px; color: #dde4f0; font-size: 13px; outline: none; }
.form-input:focus { border-color: #638cff; }
.form-textarea { padding: 9px 12px; background: #0c1018; border: 1px solid rgba(99,140,255,0.15); border-radius: 6px; color: #dde4f0; font-size: 13px; outline: none; resize: vertical; min-height: 60px; }
.form-textarea:focus { border-color: #638cff; }
.color-options { display: flex; gap: 8px; flex-wrap: wrap; }
.color-option { width: 28px; height: 28px; border-radius: 50%; cursor: pointer; border: 2px solid transparent; transition: border-color 0.15s; }
.color-option.selected { border-color: #fff; box-shadow: 0 0 0 2px rgba(99,140,255,0.4); }
.modal-footer { padding: 14px 22px; display: flex; justify-content: flex-end; gap: 10px; border-top: 1px solid rgba(99,140,255,0.08); }
.modal-btn { padding: 7px 18px; border-radius: 6px; font-size: 13px; cursor: pointer; transition: background 0.15s; border: none; font-family: inherit; }
.modal-btn.ghost { background: transparent; color: #8892b0; }
.modal-btn.primary { background: #638cff; color: #fff; }
.modal-btn.primary:hover { background: #4a6de0; }
</style>
