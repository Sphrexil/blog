<script setup lang="ts">
import { reactive, onMounted } from 'vue'
import { useSettingsStore } from '@/stores/settings'
import { useMessage } from 'naive-ui'
import type { SiteSettings } from '@/types'

const message = useMessage()
const store = useSettingsStore()
const form = reactive<SiteSettings>({
  site_name: '',
  site_desc: '',
  danmaku_enabled: false,
  kanban_enabled: false,
  comment_review: false,
})

async function handleSave() {
  const res = await store.update({ ...form })
  if (res.code === 200) {
    message.success('设置已保存')
  } else {
    message.error(res.message)
  }
}

async function handleReset() {
  await store.fetchSettings()
  Object.assign(form, store.settings)
}

onMounted(async () => {
  await store.fetchSettings()
  Object.assign(form, store.settings)
})
</script>

<template>
  <div class="settings-page">
    <div class="page-header">
      <h1 class="page-title">站点设置</h1>
      <div class="header-actions">
        <button class="action-btn ghost" @click="handleReset">重置</button>
        <button class="action-btn primary" @click="handleSave">保存设置</button>
      </div>
    </div>

    <div v-if="store.loading" class="loading-container">
      <div class="loading-spinner">加载中...</div>
    </div>

    <div v-else class="settings-container">
      <div class="settings-section">
        <h3 class="section-title">基本信息</h3>
        <div class="form-row">
          <div class="form-field full">
            <label class="field-label">站点名称</label>
            <input v-model="form.site_name" class="field-input" placeholder="我的博客" />
          </div>
        </div>
        <div class="form-row">
          <div class="form-field full">
            <label class="field-label">站点描述</label>
            <textarea v-model="form.site_desc" class="field-textarea" rows="3" placeholder="一段简洁的描述" />
          </div>
        </div>
      </div>

      <div class="settings-section">
        <h3 class="section-title">功能开关</h3>
        <div class="toggle-row">
          <div class="toggle-info">
            <span class="toggle-label">弹幕开关</span>
            <span class="toggle-desc">在文章页面显示滚动弹幕</span>
          </div>
          <label class="toggle-switch">
            <input v-model="form.danmaku_enabled" type="checkbox" />
            <span class="toggle-track" />
          </label>
        </div>
        <div class="toggle-row">
          <div class="toggle-info">
            <span class="toggle-label">看板娘</span>
            <span class="toggle-desc">在页面右下角显示看板娘</span>
          </div>
          <label class="toggle-switch">
            <input v-model="form.kanban_enabled" type="checkbox" />
            <span class="toggle-track" />
          </label>
        </div>
        <div class="toggle-row">
          <div class="toggle-info">
            <span class="toggle-label">评论审核</span>
            <span class="toggle-desc">开启后评论需审核才能显示</span>
          </div>
          <label class="toggle-switch">
            <input v-model="form.comment_review" type="checkbox" />
            <span class="toggle-track" />
          </label>
        </div>
      </div>

      <div class="settings-section">
        <h3 class="section-title">关于</h3>
        <div class="about-info">
          <p>星光夢幻ノ手帳 v2.0</p>
          <p class="about-desc">一个二次元风格的个人博客系统</p>
          <p class="about-desc">技术栈：Vue 3 + Vite + Pinia + Naive UI</p>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.settings-page { max-width: 800px; margin: 0 auto; }
.page-header { display: flex; align-items: center; justify-content: space-between; margin-bottom: 24px; flex-wrap: wrap; gap: 10px; }
.page-title { font-size: 22px; font-weight: 600; color: #e2e8f0; }
.header-actions { display: flex; gap: 10px; }

.settings-container { display: flex; flex-direction: column; gap: 20px; }
.settings-section {
  background: #161e2e;
  border: 1px solid rgba(99,140,255,0.08);
  border-radius: 10px;
  padding: 24px;
}
.section-title { font-size: 15px; font-weight: 600; color: #e2e8f0; margin-bottom: 16px; padding-bottom: 10px; border-bottom: 1px solid rgba(99,140,255,0.08); }
.form-row { display: flex; gap: 16px; margin-bottom: 14px; flex-wrap: wrap; }
.form-field { flex: 1; min-width: 180px; }
.form-field.full { flex: 1 1 100%; }
.field-label { display: block; font-size: 12px; color: #8892b0; margin-bottom: 6px; font-weight: 500; }
.field-input, .field-textarea, .field-select {
  width: 100%;
  padding: 9px 12px;
  background: #0c1018;
  border: 1px solid rgba(99,140,255,0.15);
  border-radius: 6px;
  color: #dde4f0;
  font-size: 13px;
  outline: none;
  transition: border-color 0.15s;
  font-family: inherit;
}
.field-input:focus, .field-textarea:focus { border-color: #638cff; }
.field-textarea { resize: vertical; min-height: 60px; }

.toggle-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 12px 0;
  border-bottom: 1px solid rgba(99,140,255,0.04);
}
.toggle-row:last-child { border-bottom: none; }
.toggle-info { flex: 1; }
.toggle-label { font-size: 14px; color: #dde4f0; display: block; }
.toggle-desc { font-size: 12px; color: #6b7a99; margin-top: 2px; }
.toggle-switch { position: relative; width: 44px; height: 24px; flex-shrink: 0; }
.toggle-switch input { opacity: 0; width: 0; height: 0; position: absolute; }
.toggle-track {
  position: absolute; inset: 0;
  background: #2a3554;
  border-radius: 12px;
  transition: background 0.2s;
  cursor: pointer;
}
.toggle-track::after {
  content: '';
  position: absolute;
  width: 18px; height: 18px;
  border-radius: 50%;
  background: #8892b0;
  top: 3px; left: 3px;
  transition: transform 0.2s, background 0.2s;
}
.toggle-switch input:checked + .toggle-track { background: #638cff; }
.toggle-switch input:checked + .toggle-track::after { transform: translateX(20px); background: #fff; }

.about-info p { font-size: 13px; color: #8892b0; line-height: 1.8; }
.about-info .about-desc { font-size: 12px; color: #4a5568; }

.loading-container { text-align: center; padding: 60px; }
</style>