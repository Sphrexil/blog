---
// src/components/LikeButton.vue
// client:visible — 文章点赞按钮，进入视口才挂载
//
// 后端接口（blog-backend）：
//   POST /api/v1/articles/:id/like  需 JWT → {"code":200,"message":"ok"}
//   GET  /api/v1/articles/:id       → {"code":200,"data":{like_count: N}}
// apiGet 返回原始 JSON {code,data,message}，data 字段由调用方按需访问
import { ref } from 'vue';
import { apiGet, apiPost } from '../lib/api.ts';

const props = defineProps<{ articleId: number; initialCount: number }>();
const emit = defineEmits<{
  (e: 'toggle', liked: boolean, count: number): void;
}>();

const liked   = ref(false);
const count   = ref(props.initialCount);
const loading = ref(false);

// ── 触发点赞 / 取消点赞 ──────────────────────────────────────────
// 流程：POST toggle → 成功 → GET 文章 → 同步最新 like_count
async function toggle() {
  const token = localStorage.getItem('jwt');
  if (!token) { return; } // 未登录时静默跳过（可后续扩展跳→登录页）

  loading.value = true;
  try {
    // 1) 乐观更新本地状态（体验友好）
    liked.value = !liked.value;
    count.value += liked.value ? 1 : -1;

    // 2) POST toggle 到后端（返回 {code, message}）
    const res = await apiPost<{ code: number; message: string }>(
      `/articles/${props.articleId}/like`
    );

    if (res.code === 200) {
      // 3) 后端 luôn 返回最新 like_count → GET 拉取同步
      const articleRes = await apiGet<{
        code: number;
        data: { like_count: number };
        message: string;
      }>(`/articles/${props.articleId}`);

      if (articleRes.code === 200 && articleRes.data) {
        // 用后端最新计数校准本地状态
        count.value = articleRes.data.like_count;
      }
      emit('toggle', liked.value, count.value);
      spawnParticles(liked.value);
    } else {
      // POST 失败：回滚乐观更新
      liked.value = !liked.value;
      count.value += liked.value ? 1 : -1;
    }
  } catch {
    // 网络错误：回滚
    liked.value = !liked.value;
    count.value += liked.value ? 1 : -1;
  } finally {
    loading.value = false;
  }
}

// ── 粒子爆炸效果 ─────────────────────────────────────────────────
function spawnParticles(show: boolean) {
  if (!show) return;
  const btn = document.querySelector('.like-btn');
  if (!btn || typeof btn.getBoundingClientRect !== 'function') return;
  const r       = btn.getBoundingClientRect();
  const emojis  = ['💖', '✨', '💫', '🌸', '💜', '🎀', '⭐', '💗'];
  const cx      = r.left + r.width / 2;
  const cy      = r.top + r.height / 2;

  for (let i = 0; i < 12; i++) {
    const p = document.createElement('div');
    p.className = 'like-particle';
    p.textContent = emojis[Math.floor(Math.random() * emojis.length)];
    const tx = (Math.random() - 0.5) * 120;
    const ty = -(Math.random() * 100 + 30);
    p.style.left = cx + 'px';
    p.style.top  = cy + 'px';
    p.style.setProperty('--tx', tx + 'px');
    p.style.setProperty('--ty', ty + 'px');
    document.body.appendChild(p);
    setTimeout(() => p.remove(), 1000);
  }
}
---

<template>
  <button class="like-btn" :class="{ liked }" @click="toggle" :disabled="loading">
    <span class="heart">{{ liked ? '❤️' : '♡' }}</span>
    <span>{{ count }}</span>
  </button>
</template>
