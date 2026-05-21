<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useMediaStore } from '@/stores/media'
import { useDialog, useMessage } from 'naive-ui'

const message = useMessage()
const dialog = useDialog()
const store = useMediaStore()
const uploadRef = ref<HTMLDivElement>(null)
const dragOver = ref(false)

onMounted(() => {
  store.fetchList()
})

async function handleFileUpload(e: Event) {
  const file = (e.target as HTMLInputElement).files?.[0]
  if (!file) return
  if (!file.type.startsWith('image/')) {
    message.error('仅支持图片文件')
    return
  }
  const res = await store.upload(file)
  if (res.code === 200) {
    message.success('上传成功')
  } else {
    message.error(res.message)
  }
}

async function handleDelete(id: number) {
  dialog.warning({
    title: '确认删除',
    content: '删除后文件将无法恢复，文章中的引用会变成失效链接。',
    positiveText: '删除',
    negativeText: '取消',
    onPositiveClick: async () => {
      const res = await store.remove(id)
      if (res.code === 200) {
        message.success('已删除')
      }
    },
  })
}

function formatSize(bytes: number) {
  if (bytes < 1024) return bytes + ' B'
  if (bytes < 1024 * 1024) return (bytes / 1024).toFixed(1) + ' KB'
  return (bytes / (1024 * 1024)).toFixed(1) + ' MB'
}
</script>

<template>
  <div class="media-page">
    <div class="page-header">
      <h1 class="page-title">媒体库</h1>
      <div class="header-actions">
        <label class="upload-btn" for="media-upload-input">+ 上传图片</label>
        <input id="media-upload-input" ref="uploadRef" type="file" accept="image/*" class="hidden-input" @change="handleFileUpload" />
      </div>
    </div>

    <div v-if="store.loading" class="loading-container">
      <div class="loading-spinner">加载中...</div>
    </div>

    <div v-else>
      <div v-if="store.list.length" class="media-grid">
        <div v-for="item in store.list" :key="item.id" class="media-card">
          <div class="media-preview">
            <img :src="item.url" :alt="item.filename" class="media-thumb" />
            <div class="media-overlay">
              <button class="overlay-btn delete" @click="handleDelete(item.id)">删除</button>
              <button class="overlay-btn copy" @click="navigator.clipboard.writeText(item.url)">复制链接</button>
            </div>
          </div>
          <div class="media-info">
            <div class="media-filename">{{ item.filename }}</div>
            <div class="media-meta">
              <span>{{ formatSize(item.size) }}</span>
              <span>{{ item.mime_type }}</span>
              <span>{{ item.created_at.slice(0, 10) }}</span>
            </div>
          </div>
        </div>
      </div>
      <div v-else class="empty-state">
        <div class="empty-icon">🖼</div>
        <p>暂无媒体文件</p>
        <p class="empty-hint">点击上方按钮上传图片</p>
      </div>
    </div>
  </div>
</template>

<style scoped>
.media-page { max-width: 1200px; margin: 0 auto; }
.page-header { display: flex; align-items: center; justify-content: space-between; margin-bottom: 20px; }
.page-title { font-size: 22px; font-weight: 600; color: #e2e8f0; }
.header-actions { display: flex; gap: 10px; }
.upload-btn {
  padding: 8px 20px; background: #638cff; color: #fff; border-radius: 8px;
  font-size: 13px; font-weight: 500; cursor: pointer; transition: background 0.15s;
}
.upload-btn:hover { background: #4a6de0; }
.hidden-input { display: none; }

.loading-container { text-align: center; padding: 60px; color: #6b7a99; }

.media-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(240px, 1fr)); gap: 16px; }
.media-card { background: #161e2e; border: 1px solid rgba(99,140,255,0.08); border-radius: 10px; overflow: hidden; }
.media-preview { position: relative; height: 180px; overflow: hidden; background: #0c1018; }
.media-thumb { width: 100%; height: 100%; object-fit: cover; transition: transform 0.2s; }
.media-card:hover .media-thumb { transform: scale(1.05); }
.media-overlay {
  position: absolute; inset: 0; background: rgba(0,0,0,0.5);
  display: flex; align-items: center; justify-content: center; gap: 8px;
  opacity: 0; transition: opacity 0.15s;
}
.media-card:hover .media-overlay { opacity: 1; }
.overlay-btn {
  padding: 6px 14px; font-size: 12px; border: 1px solid rgba(255,255,255,0.2);
  border-radius: 4px; color: #fff; background: rgba(0,0,0,0.3); cursor: pointer; transition: all 0.15s;
}
.overlay-btn:hover { background: rgba(255,255,255,0.15); }
.overlay-btn.delete { border-color: rgba(248,113,113,0.4); color: #f87171; }
.overlay-btn.copy { border-color: rgba(52,211,153,0.4); color: #34d399; }

.media-info { padding: 12px; }
.media-filename { font-size: 13px; color: #dde4f0; font-weight: 500; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.media-meta { display: flex; gap: 10px; font-size: 11px; color: #4a5568; margin-top: 4px; }

.empty-state { text-align: center; padding: 80px; color: #4a5568; }
.empty-icon { font-size: 48px; margin-bottom: 12px; }
.empty-hint { font-size: 12px; color: #3a4560; }
</style>