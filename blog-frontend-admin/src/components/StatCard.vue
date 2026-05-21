<script setup lang="ts">
defineProps<{
  title: string
  value: string | number
  icon: string
  trend?: string
  trendDanger?: boolean
}>()
</script>

<template>
  <div class="stat-card">
    <div class="stat-icon">{{ icon }}</div>
    <div class="stat-body">
      <div class="stat-value">{{ value }}</div>
      <div class="stat-title">{{ title }}</div>
      <div v-if="trend" class="stat-trend" :class="{ danger: trendDanger }">{{ trend }}</div>
    </div>
  </div>
</template>

<style scoped>
.stat-card {
  background: #161e2e;
  border: 1px solid rgba(99,140,255,0.08);
  border-radius: 10px;
  padding: 20px;
  display: flex;
  gap: 16px;
  align-items: flex-start;
  transition: border-color 0.15s;
}
.stat-card:hover { border-color: rgba(99,140,255,0.2); }
.stat-icon { font-size: 28px; line-height: 1; }
.stat-body { flex: 1; min-width: 0; }
.stat-value { font-size: 28px; font-weight: 700; color: #e2e8f0; line-height: 1.2; }
.stat-title { font-size: 13px; color: #6b7a99; margin-top: 2px; }
.stat-trend { font-size: 11px; margin-top: 6px; }
.stat-trend:not(.danger) { color: #34d399; }
.stat-trend.danger { color: #fbbf24; }
</style>