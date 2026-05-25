<script setup lang="ts">
import { ref, onMounted, watch, inject, computed } from 'vue';
import { useRouter } from 'vue-router';
import { fetchStats, fetchArticles } from '../api';
import type { Article } from '../api';
import CategoryBar from '../components/CategoryBar.vue';
import ArticleCard from '../components/ArticleCard.vue';
import TagCloud from '../components/TagCloud.vue';
import DailyQuote from '../components/DailyQuote.vue';
import CommentSection from '../components/CommentSection.vue';

const router       = useRouter();
const searchInject = inject<Ref<string>>('searchQuery', ref(''));

const searchTerm = computed(() => searchInject.value || '');

// ── init all refs upfront ────────────────────────────────
const stats          = ref({ articles: 0, comments: 0, views: 0 });
const articles       = ref<Article[]>([]);
const activeCategory = ref('all');
const loading        = ref(true);
const loadError      = ref<string | null>(null);

function mapArticle(a: Article): Article {
  return { ...a,
    views:   a.views      ?? a.view_count ?? 0,
    likes:   a.likes      ?? a.like_count ?? 0,
    comments: a.comment_count ?? a.comments ?? 0,
    date:    a.created_at?.slice(0, 10) ?? '',
    readTime: a.readTime ?? '约5分钟',
  };
}

async function loadStats() {
  try { stats.value = await fetchStats(); } catch { /* keep defaults */ }
}

async function loadArticles(cat: string, q: string = searchTerm.value) {
  activeCategory.value = cat;
  loading.value = true;
  loadError.value = null;
  try {
    const res = await fetchArticles(cat === 'all' ? 'all' : cat, q.trim() || undefined);
    articles.value = res.list.map(mapArticle);
  } catch (e: any) {
    loadError.value = e.message || '加载失败';
    articles.value = [];
  } finally { loading.value = false; }
}

function openArticle(id: number) { router.push(`/article/${id}`); }

function onCatChange(cat: string) { loadArticles(cat); }

onMounted(async () => { await Promise.all([loadStats(), loadArticles('all')]); });

watch(() => searchInject.value, (q) => {
  loadArticles(activeCategory.value, q);
});
</script>

<template>
  <main>
    <!-- Stats bar -->
    <div class="stats-bar">
      <div class="stat-item"><i class="fas fa-pen-fancy"></i><span id="sArticles">{{ stats.articles }}</span> 篇文章</div>
      <div class="stat-item"><i class="fas fa-comments"></i><span id="sComments">{{ stats.comments }}</span> 条评论</div>
      <div class="stat-item"><i class="fas fa-eye"></i><span id="sViews">{{ stats.views }}</span> 次浏览</div>
    </div>

    <!-- Category bar -->
    <CategoryBar :modelValue="activeCategory" @update:modelValue="onCatChange" />

    <!-- Error banner -->
    <p v-if="loadError" class="load-error">
      <i class="fas fa-exclamation-triangle"></i> {{ loadError }}
    </p>

    <!-- Article grid -->
    <div class="manga-frame" style="margin-top:0">
      <div class="masonry-grid">
        <p v-if="loading" class="loading"><span class="spinner"></span>加载文章中…</p>
        <p v-else-if="!articles.length" class="empty-plate" v-show="!loadError">
          <i class="far fa-folder-open"></i> 暂无文章
        </p>
        <ArticleCard
          v-for="a in articles" :key="a.id"
          :article="a"
          :search-term="searchTerm"
          @click="openArticle(a.id)"
        />
      </div>
    </div>

    <!-- Tag cloud -->
    <div style="margin-top:40px;position:relative">
      <svg class="inline-deco" style="top:-10px;left:-10px;width:50px;height:50px;opacity:0.25" viewBox="0 0 50 50">
        <circle cx="25" cy="25" r="22" fill="none" stroke="#ff2d95" stroke-width="0.8" opacity="0.3" stroke-dasharray="5 3"></circle>
        <text x="25" y="28" text-anchor="middle" font-size="18" fill="#ff2d95" opacity="0.25" font-family="serif">推</text>
      </svg>
      <h3 style="font-size:20px;font-weight:700;margin-bottom:18px;display:flex;align-items:center;gap:10px">
        <span style="color:var(--neon-purple)"><i class="fas fa-tags"></i></span> 标签云
      </h3>
      <svg class="inline-deco" style="top:-5px;right:0;width:40px;height:40px;opacity:0.25" viewBox="0 0 40 40">
        <path d="M8 32 L28 8" stroke="#ffe156" stroke-width="2.5" stroke-linecap="round"></path>
        <polygon points="28,8 34,12 30,18 28,8" fill="#ffe156" opacity="0.4"></polygon>
      </svg>
      <TagCloud />
    </div>

    <!-- Comments section (homepage) -->
    <div class="comment-wrap">
      <CommentSection :article-id="0" />
    </div>

    <div class="home-footer">
      <p>✦ 星光夢幻ノ手帳 ✦ — Go + Vue 3 &nbsp;|&nbsp; 2026 🌙</p>
    </div>
  </main>
</template>

<script lang="ts">
export default { name: 'Index' };
</script>

<style scoped>
main { min-height: 100vh; }
.stats-bar { display:flex; justify-content:center; gap:40px; padding:24px; background:rgba(255,255,255,0.02); border-bottom:1px solid rgba(255,255,255,0.05); }
.stat-item { display:flex; align-items:center; gap:8px; font-size:14px; color:var(--text-sub); }
.stat-item i { color:var(--neon-pink); font-size:14px; }

.load-error { text-align:center; color:var(--neon-pink); padding:16px; }

.loading { text-align:center; color:var(--text-sub); padding:40px; grid-column:1/-1; }
.spinner { display:inline-block; width:18px; height:18px; border:2px solid rgba(255,45,149,0.2); border-top-color:var(--neon-pink); border-radius:50%; animation:spin .7s linear infinite; vertical-align:middle; margin-right:8px; }
.empty-plate { text-align:center; color:var(--text-dim); padding:40px; grid-column:1/-1; }
@keyframes spin { to { transform:rotate(360deg); } }

.inline-deco svg { position:absolute; }
.comment-wrap { max-width:900px; margin:40px auto; padding:0 30px; }
.home-footer { text-align:center; padding:40px 20px; color:var(--text-dim); font-size:14px; }
</style>
