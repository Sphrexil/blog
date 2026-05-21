<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'

const router = useRouter()
const authStore = useAuthStore()

const username = ref('admin')
const password = ref('admin123')
const loading = ref(false)
const errorMsg = ref('')

async function handleLogin() {
  if (!username.value || !password.value) {
    errorMsg.value = '请输入用户名和密码'
    return
  }
  loading.value = true
  errorMsg.value = ''
  try {
    const res = await authStore.login(username.value, password.value)
      if (res.code === 200) {
      router.push('/')
    } else {
      errorMsg.value = res.message || '登录失败'
    }
  } catch (e: any) {
    errorMsg.value = e.message || '登录异常'
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="login-page">
    <div class="login-card">
      <div class="login-header">
        <div class="login-logo">✦ 星光后台</div>
        <div class="login-title">管理后台登录</div>
        <div class="login-subtitle">请输入管理员账号信息</div>
      </div>
      <div class="login-form">
        <div class="form-group">
          <label class="form-label">用户名</label>
          <input
            v-model="username"
            type="text"
            placeholder="请输入用户名"
            class="form-input"
            @keyup.enter="handleLogin"
          />
        </div>
        <div class="form-group">
          <label class="form-label">密码</label>
          <input
            v-model="password"
            type="password"
            placeholder="请输入密码"
            class="form-input"
            @keyup.enter="handleLogin"
          />
        </div>
        <div v-if="errorMsg" class="form-error">{{ errorMsg }}</div>
        <button class="login-btn" :disabled="loading" @click="handleLogin">
          {{ loading ? '登录中...' : '登 录' }}
        </button>
        <div class="login-hint">
          <small>提示：admin / admin123（mock 环境）</small>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.login-page {
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  background:
    radial-gradient(at 15% 20%, rgba(99,140,255,0.07)  0%, transparent 55%),
    radial-gradient(at 82% 75%, rgba(139,92,246,0.06)  0%, transparent 50%),
    linear-gradient(155deg, #080b14 0%, #0c071c 50%, #07101a 100%);
}
.login-card {
  width: 400px;
  padding: 40px 36px;
  background: #1a1d2b;
  border: 1px solid rgba(99,140,255,0.08);
  border-radius: 14px;
  box-shadow: 0 20px 56px rgba(0,0,0,0.5), 0 0 0 1px rgba(255,255,255,0.025);
}
.login-header {
  text-align: center;
  margin-bottom: 32px;
}
.login-logo {
  font-size: 20px;
  font-weight: 700;
  color: #8b9cf0;
  margin-bottom: 8px;
}
.login-title {
  font-size: 18px;
  font-weight: 600;
  color: #c2cde0;
}
.login-subtitle {
  font-size: 13px;
  color: #586687;
  margin-top: 6px;
}
.form-group {
  margin-bottom: 18px;
}
.form-label {
  display: block;
  font-size: 13px;
  color: #7689a8;
  margin-bottom: 6px;
  font-weight: 500;
}
.form-input {
  width: 100%;
  padding: 10px 14px;
  background: #141726;
  border: 1px solid rgba(99,140,255,0.10);
  border-radius: 8px;
  color: #c2cde0;
  font-size: 14px;
  outline: none;
  transition: border-color 0.2s;
}
.form-input:focus {
  border-color: #6f8bff;
}
.form-error {
  padding: 8px 12px;
  background: rgba(224,92,118,0.07);
  border: 1px solid rgba(224,92,118,0.16);
  border-radius: 6px;
  color: #e8939e;
  font-size: 13px;
  margin-bottom: 16px;
}
.login-btn {
  width: 100%;
  padding: 12px;
  background: #4d5ea8;
  color: #dde8ff;
  border: none;
  border-radius: 8px;
  font-size: 14px;
  font-weight: 600;
  cursor: pointer;
  transition: background 0.2s, opacity 0.15s;
}
.login-btn:hover { background: #3b4f94; color: #fff; }
.login-btn:disabled { opacity: 0.55; cursor: not-allowed; }
.login-hint {
  text-align: center;
  margin-top: 16px;
  color: #3c4a60;
}
</style>