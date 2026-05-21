<script setup lang="ts">
import { ref } from 'vue';
import StickerPicker from './StickerPicker.vue';

type Comment = { id: number; author: string; text: string; time: string; likes: number };

const props = defineProps<{ articleId: number }>();
const comments = ref<Comment[]>([
  { id: 1, author: '小梦酱', text: '✨ awesome!', time: '2026.05.14', likes: 8 },
  { id: 2, author: '代码小王子', text: 'mark 一下~', time: '2026.05.13', likes: 14 },
]);
const inputVal = ref('');
const showStickers = ref(false);

function send() {
  const text = inputVal.value?.trim();
  if (!text) return;
  comments.value?.unshift({
    id: Date.now(),
    author: '当前用户',
    text,
    time: new Date().toISOString().split('T')[0].replace(/-/g, '.'),
    likes: 0,
  });
  inputVal.value = '';
  showStickers.value = false;
}

function likeComment(id: number) {
  const c = comments.value?.find(x => x.id === id);
  if (c) c.likes++;
}

function onInsert(sticker: string) {
  inputVal.value = (inputVal.value || '') + sticker;
}
</script>

<template>
  <div class="comments-section">
    <h3>
      <span class="title-icon"><i class="fas fa-comments" /></span>
      评论区
      <span class="count-bubble">{{ comments.length }}</span>
    </h3>
    <div class="comment-box">
      <div class="comment-input-area">
        <textarea
          class="comment-textarea"
          v-model="inputVal"
          placeholder="写下你的感想吧~ (๑•̀ㅂ•́)و✧"
        />
        <button class="comment-send-btn" @click="send"><i class="fas fa-paper-plane" /></button>
      </div>
      <button class="sticker-toggle" @click="showStickers = !showStickers">😊 添加表情贴纸</button>
      <StickerPicker v-if="showStickers" @insert="onInsert" />
    </div>
    <div class="comment-list">
      <div
        v-for="c in comments"
        :key="c.id"
        class="comment-item"
        :style="{ animationDelay: `${comments.indexOf(c) * 0.1}s` }"
      >
        <div
          class="comment-avatar"
          :class="['cat-ear-' + ((comments.indexOf(c) % 2) + 1)]"
          :style="{ background: `linear-gradient(135deg, hsl(${comments.indexOf(c) * 60}deg,70%,65%), hsl(${comments.indexOf(c) * 60 + 40}deg,70%,55%))` }"
        >
          {{ c.author.charAt(0) }}
        </div>
        <div class="comment-body">
          <div class="comment-head">
            <span class="comment-author">{{ c.author }}</span>
            <span class="comment-badge">Lv.{{ 5 + (comments.indexOf(c) % 3) }}</span>
            <span class="comment-time">{{ c.time }}</span>
          </div>
          <div class="comment-text">{{ c.text }}</div>
          <span class="comment-like" @click="likeComment(c.id)">
            <i class="far fa-heart" /><span>{{ c.likes }}</span>
          </span>
        </div>
      </div>
    </div>
  </div>
</template>
