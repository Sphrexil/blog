---
<script setup lang="ts">
import { ref, onMounted } from 'vue';
import type { DanmakuMessage } from '../lib/constants.ts';

// 初始弹幕预设 → 页面挂载后自动播放
const INITIAL_MESSAGES: DanmakuMessage[] = [
  { text: '✨ 好きなものに嘘をつくな！', color: '#ff2d95' },
  { text: '🌸 樱花好美~',                 color: '#00d4ff' },
  { text: '💻 代码即艺术！',              color: '#00ffd1' },
  { text: '🏆 肝帝の更新を期待！',         color: '#ffe156' },
  { text: '🐱 猫耳赛高！',                 color: '#b44dff' },
  { text: '🔥 绝赞更新中！',               color: '#ff2d95' },
];

const props = defineProps<{ articleId?: number }>();
const messages = ref<DanmakuMessage[]>(() => [...INITIAL_MESSAGES]);
const inputText  = ref('');
const chosenColor = ref<string>('#ff2d95');
const COLORS = ['#ff2d95', '#00d4ff', '#00ffd1', '#ffe156', '#b44dff'];

function emitDanmaku(color: string, text: string, delay = 0) {
  const el = document.createElement('div');
  el.className = 'danmaku';
  el.textContent = text;
  el.style.setProperty('--dc', color);
  el.style.setProperty('--dd', `${(Math.random() * 6 + 10).toFixed(1)}s`);
  el.style.setProperty('--ds', `${delay}s`);
  el.style.top = `${(Math.random() * 80 + 5).toFixed(1)}%`;
  el.style.setProperty('--do', `${(Math.random() * 0.3 + 0.2).toFixed(2)}`);
  document.getElementById('danmakuContainer')?.appendChild(el);
  setTimeout(() => el.remove(), 23000);
}

onMounted(() => {
  INITIAL_MESSAGES.forEach((m, i) =>
    setTimeout(() => emitDanmaku(m.color, m.text), i * 800)
  );
  const pool = messages.value;
  setInterval(() => {
    const msg = pool[Math.floor(Math.random() * pool.length)];
    emitDanmaku(msg.color, msg.text);
  }, 5000);
});

function sendUserDanmaku() {
  const text = inputText.value?.trim();
  if (!text) return;
  emitDanmaku(chosenColor.value, text);
  messages.value.push({ text, color: chosenColor.value });
  inputText.value = '';
}
</script>

<template>
  <div>
    <!-- 全页弹幕容器（id 挂在全局 #bgLayer 之后） -->
    <div class="danmaku-container" id="danmakuContainer" />

    <!-- 视频流/详情页的弹幕输入条 -->
    <div v-if="articleId" class="danmaku-input-bar active" style="display:flex">
      <button
        v-for="c in COLORS"
        :key="c"
        class="danmaku-color-btn"
        :class="{ active: chosenColor === c }"
        :style="{ background: c }"
        @click="chosenColor = c"
      />
      <input
        v-model="inputText"
        type="text"
        placeholder="发条弹幕飞过吧~"
        @keydown.enter="sendUserDanmaku"
      />
      <button class="danmaku-send" @click="sendUserDanmaku">
        <i class="fas fa-paper-plane" />
      </button>
    </div>
  </div>
</template>
