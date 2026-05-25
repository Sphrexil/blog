<script setup lang="ts">
import { ref, watch, onMounted } from 'vue';

interface CategoryItem { key: string; label: string; icon: string; }
const categories = ref<CategoryItem[]>([{ key: 'all', icon: '✦', label: '全部' }]);
const loading    = ref(true);
const activeCategory = ref('all');

const props = defineProps<{ modelValue?: string }>();
const emit  = defineEmits<{ (e: 'update:modelValue', v: string): void; (e: 'select', v: string): void }>();

onMounted(async () => {
  try {
    const r  = await fetch('/api/v1/categories');
    const b: any = await r.json().catch(() => ({}));
    const list = Array.isArray(b?.data) ? b.data : [];
    categories.value = [
      { key: 'all',  icon: '✦',  label: '全部' },
      ...list.map((c: any) => ({
        key:  c.slug  || String(c.id),
        label: c.name || '',
        icon: c.slug === 'tech'  ? '💻'
            : c.slug === 'life'  ? '✨'
            : c.slug === 'anime' ? '🌸'
            : c.slug === 'travel'? '✈️'
            : c.slug === 'draw'  ? '🎨'
            : '✦',
      })),
    ];
  } catch {
    // keep static + 全部
  }
  loading.value = false;
});

watch(() => props.modelValue, (v) => { if (v) activeCategory.value = v; });

function select(cat: string) {
  activeCategory.value = cat;
  emit('update:modelValue', cat);
  emit('select', cat);
}
</script>

<template>
  <div class="category-bar">
    <button
      v-for="c in categories" :key="c.key"
      class="cat-btn" :class="{ active: activeCategory === c.key }"
      @click="select(c.key)"
    >{{ c.icon }} {{ c.label }}</button>
  </div>
</template>

<style scoped>
.category-bar { display:flex; flex-wrap:wrap; gap:8px; justify-content:center; padding:10px 0; }
.cat-btn {
  border:1px solid rgba(255,45,149,.25);
  background:rgba(255,255,255,.04);
  color:var(--text-sub);
  border-radius:99px;
  padding:5px 18px;
  font-size:13px;
  cursor:pointer;
  transition:all .25s;
  font-family:inherit;
}
.cat-btn:hover { background:rgba(255,45,149,.12); color:var(--neon-pink); border-color:rgba(255,45,149,.5); }
.cat-btn.active { background:var(--neon-pink); color:#fff; border-color:var(--neon-pink); }
</style>
