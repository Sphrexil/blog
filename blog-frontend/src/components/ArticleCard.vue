<script setup lang="ts">
import { computed } from 'vue';
import type { Article } from '../api';

const props = defineProps<{ article: Article; searchTerm?: string }>();
const emit = defineEmits<{ (e: 'click'): void }>();

const searchTerm = computed(() => props.searchTerm || '');

function hl(txt: string, kw: string): string {
  if (!kw.trim() || !txt) return txt;
  const escaped = kw.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
  const re = new RegExp(`(${escaped})`, 'gi');
  return txt.replace(re, '<mark>$1</mark>');
}

const showExcerpt = computed(() => {
  const src = props.article.excerpt || (props.article.content || '').substring(0, 120) + '…';
  return hl(src, searchTerm.value);
});

const showTitle = computed(() => hl(props.article.title, searchTerm.value));

const CAT_LABEL: Record<string, string> = {
  tech: '科技', life: '生活', anime: '动漫', game: '游戏',
  music: '音乐', novel: '小说', film: '影视', food: '美食',
  travel: '旅行', art: '艺术', photo: '摄影', code: '代码',
};
function catLabel(key: string): string { return CAT_LABEL[key] || key; }

const catClass = computed(() => {
  const map: Record<string, string> = {
    tech: 'tag-tech', anime: 'tag-anime', life: 'tag-life',
    travel: 'tag-travel', thought: 'tag-thought', draw: 'tag-draw',
  };
  return map[props.article.category || ''] || '';
});

const BASE_URL = 'http://localhost:8080';

const coverUrl = computed(() => {
  const c = props.article.cover;
  if (!c) return '';
  return c.startsWith('/') ? BASE_URL + c : c;
});

const avatarUrl = computed(() => {
  const a = props.article.avatar_url;
  if (!a) return '';
  return a.startsWith('/') ? BASE_URL + a : a;
});

function readTime(): string {
  const t = Date.parse((props.article as any).created_at || (props.article as any).date || '');
  if (isNaN(t)) return '约1分钟';
  const diffSec = Math.floor((Date.now() - t) / 1000);
  if (diffSec < 0) return '刚刚';
  if (diffSec < 60) return diffSec + '秒前';
  const diffMin = Math.floor(diffSec / 60);
  if (diffMin < 60) return diffMin + '分钟前';
  const diffHr = Math.floor(diffMin / 60);
  if (diffHr < 24) return diffHr + '小时前';
  const diffDay = Math.floor(diffHr / 24);
  if (diffDay < 30) return diffDay + '天前';
  const diffMon = Math.floor(diffDay / 30);
  if (diffMon < 12) return diffMon + '个月前';
  const diffYr = Math.floor(diffMon / 12);
  return diffYr + '年前';
}
function authorText(): string { return props.article.author || '星梦旅人'; }
</script>

<template>
  <article class="article-card-vertical" @click="$emit('click')">
    <div class="card-tag-top" :class="catClass">{{ catLabel(article.category || 'tech') }}</div>
    <div class="card-cover-wrapper">
      <img v-if="coverUrl" :src="coverUrl" class="card-cover-full" alt="cover" />
      <div v-else class="card-cover-fallback"></div>
    </div>
    <div class="card-content">
      <h3 class="card-title" v-html="showTitle"></h3>
      <p class="card-excerpt" v-html="showExcerpt"></p>
      <div class="card-meta">
        <div class="card-author">
          <img v-if="avatarUrl" :src="avatarUrl" class="author-avatar-img" alt="author" />
          <span v-else class="author-avatar">✦</span>
          <span class="author-name">{{ authorText() }}</span>
        </div>
        <div class="card-stats">
          <span>
            <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" style="vertical-align:middle;margin-right:4px;">
              <circle cx="12" cy="12" r="10"/>
              <polyline points="12,2 12,12 16,16"/>
            </svg>
            {{ readTime() }}
          </span>
        </div>
      </div>
    </div>
  </article>
</template>

<style scoped>
.article-card-vertical {
  position: relative;
  width: 100%;
  aspect-ratio: 3 / 4;
  overflow: hidden;
  background: linear-gradient(135deg, #ff2d95, #b44dff);
  border-radius: 16px;
  border: 1px solid rgba(255,255,255,0.05);
  transition: all 0.35s cubic-bezier(.4,0,.2,1);
  cursor: pointer;
}
.article-card-vertical:hover {
  transform: translateY(-4px);
  box-shadow: 0 20px 40px rgba(180,77,255,0.12);
  border-color: rgba(255,45,149,0.3);
  background: linear-gradient(135deg, #ff2d95, #b44dff);
}

.card-tag-top {
  position: absolute;
  top: 12px;
  right: 12px;
  z-index: 3;
  padding: 4px 12px;
  border-radius: 50px;
  font-size: 11px;
  font-weight: 700;
  color: #fff;
  backdrop-filter: blur(6px);
  border: 1px solid rgba(255,255,255,0.4);
}

.card-cover-wrapper {
  position: absolute;
  inset: 0;
  overflow: hidden;
  border-radius: 16px;
}
.card-cover-full {
  width: 100%;
  height: 100%;
  object-fit: cover;
  transition: transform 0.4s ease;
}
.card-cover-fallback {
  width: 100%;
  height: 100%;
  background: linear-gradient(135deg, var(--neon-pink), var(--neon-purple));
}
.article-card-vertical:hover .card-cover-full {
  transform: scale(1.08);
}

.card-content {
  position: relative;
  z-index: 2;
  padding: 14px;
  margin-top: auto;
  display: flex;
  flex-direction: column;
  justify-content: flex-end;
  height: 100%;
  background: linear-gradient(to bottom, transparent 10%, rgba(0,0,0,0.6) 100%);
}
.card-title {
  font-size: 16px;
  font-weight: 800;
  margin-bottom: 8px;
  line-height: 1.4;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
  color: #fff !important;
  text-shadow: 0 2px 4px rgba(0,0,0,0.5);
}
.card-excerpt {
  font-size: 13px;
  color: #fff !important;
  line-height: 1.5;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
  margin-bottom: 10px;
  text-shadow: 0 1px 2px rgba(0,0,0,0.4);
}

.card-meta {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-top: 8px;
  padding-top: 8px;
  border-top: 1px solid rgba(255,255,255,0.1);
  font-size: 11px;
  color: #fff !important;
}
.card-author {
  display: flex;
  align-items: center;
  gap: 6px;
}
.author-avatar {
  width: 22px;
  height: 22px;
  border-radius: 50%;
  background: linear-gradient(135deg, var(--neon-pink), var(--neon-purple));
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 9px;
  box-shadow: 0 0 8px rgba(255,45,149,0.3);
}
.author-avatar-img {
  width: 22px;
  height: 22px;
  border-radius: 50%;
  object-fit: cover;
}
.author-name {
  font-size: 11px;
  font-weight: 500;
  color: #fff;
}
.card-stats {
  display: flex;
  gap: 10px;
}
.card-stats span {
  display: flex;
  align-items: center;
  gap: 4px;
  color: #fff !important;
}

.tag-life { background: rgba(255,45,149,0.7); border: 1px solid rgba(255,45,149,0.4); }
.tag-tech { background: rgba(0,212,255,0.7); border: 1px solid rgba(0,212,255,0.4); }
.tag-anime { background: rgba(180,77,255,0.7); border: 1px solid rgba(180,77,255,0.4); }
.tag-travel { background: rgba(255,225,86,0.7); border: 1px solid rgba(255,225,86,0.4); }
.tag-thought { background: rgba(0,255,209,0.7); border: 1px solid rgba(0,255,209,0.4); }
.tag-draw { background: rgba(57,255,20,0.7); border: 1px solid rgba(57,255,20,0.4); }
</style>