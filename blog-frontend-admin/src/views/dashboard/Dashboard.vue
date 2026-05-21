<script setup lang="ts">
import { onMounted, computed } from 'vue'
import { useDashboardStore } from '@/stores/dashboard'
import StatCard from '@/components/StatCard.vue'

const dashboard = useDashboardStore()

onMounted(async () => {
  await dashboard.fetchOverview()
  await dashboard.fetchTrend(7)
})

const trendChartOption = computed(() => {
  const data = dashboard.trendData
  return {
    tooltip: { trigger: 'axis' },
    grid: { left: 40, right: 20, top: 20, bottom: 30 },
    xAxis: {
      type: 'category',
      data: data.map(d => d.day),
      axisLine: { lineStyle: { color: '#2a3554' } },
      axisLabel: { color: '#6b7a99', fontSize: 11 }
    },
    yAxis: {
      type: 'value',
      axisLine: { show: false },
      splitLine: { lineStyle: { color: '#1a2240' } },
      axisLabel: { color: '#6b7a99' }
    },
    series: [{
      data: data.map(d => d.count),
      type: 'line',
      smooth: true,
      symbol: 'circle',
      symbolSize: 6,
      lineStyle: { color: '#638cff', width: 2 },
      itemStyle: { color: '#638cff' },
      areaStyle: {
        color: {
          type: 'linear',
          x: 0, y: 0, x2: 0, y2: 1,
          colorStops: [
            { offset: 0, color: 'rgba(99,140,255,0.25)' },
            { offset: 1, color: 'rgba(99,140,255,0.02)' }
          ]
        }
      }
    }]
  }
})

function formatDate(dateStr: string) {
  const d = new Date(dateStr)
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
}
</script>

<template>
  <div class="dashboard-page">
    <div class="page-header">
      <h1 class="page-title">数据看板</h1>
      <p class="page-desc">系统运行总览，实时掌握站点状态</p>
    </div>

    <div v-if="dashboard.loading" class="loading-container">
      <div class="loading-spinner">加载中...</div>
    </div>

    <template v-else-if="dashboard.stats">
      <div class="stats-grid">
        <StatCard title="文章总数" :value="dashboard.stats.total_articles" icon="📄" trend="↑ 本周 +3" />
        <StatCard title="累计阅读" :value="dashboard.stats.total_views.toLocaleString()" icon="👁" trend="↑ 本周 +1.2k" />
        <StatCard title="评论总数" :value="dashboard.stats.total_comments" icon="💬" trend="↑ 本周 +24" />
        <StatCard title="待审评论" :value="dashboard.stats.pending_comments" icon="⏳" :trend="dashboard.stats.pending_comments > 0 ? '需处理' : '已清空'" :trend-danger="dashboard.stats.pending_comments > 0" />
      </div>

      <div class="charts-grid">
        <div class="chart-card">
          <h3 class="chart-title">7 日访问趋势</h3>
          <div class="chart-container">
            <!-- CSS 柱状图 fallback（无需 ECharts/ApexCharts 依赖） -->
            <div class="chart-fallback">
              <div
                v-for="(d, i) in dashboard.trendData"
                :key="i"
                class="chart-bar-wrapper"
              >
                <div
                  class="chart-bar"
                  :style="{ height: (d.count / (Math.max(...dashboard.trendData.map(x => x.count)) || 1) * 100) + '%' }"
                ></div>
                <span class="chart-bar-label">{{ d.day }}</span>
              </div>
            </div>
            <div class="chart-y-axis">
              <span v-for="n in 5" :key="n" class="y-label">{{ Math.round(dashboard.stats.total_views / 5 * (6 - n)) }}</span>
            </div>
          </div>
        </div>

        <div class="chart-card">
          <h3 class="chart-title">热门文章 TOP 5</h3>
          <div class="top-list">
            <div v-for="(article, i) in dashboard.stats.top_articles" :key="article.id" class="top-item">
              <span class="top-rank" :class="`rank-${i < 3 ? i + 1 : 4}`">{{ i + 1 }}</span>
              <div class="top-info">
                <div class="top-title">{{ article.title }}</div>
                <div class="top-meta">
                  <span>阅读 {{ article.view_count.toLocaleString() }}</span>
                  <span>点赞 {{ article.like_count }}</span>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <div class="recent-card">
        <h3 class="chart-title">最新评论</h3>
        <div class="comment-list">
          <div v-for="c in dashboard.stats.recent_comments" :key="c.id" class="comment-item">
            <div class="comment-avatar" :style="{ background: c.avatar_color }">{{ c.nickname[0] }}</div>
            <div class="comment-body">
              <div class="comment-header">
                <span class="comment-nickname">{{ c.nickname }}</span>
                <span class="comment-status" :class="`status-${c.status}`">{{
                  c.status === 'approved' ? '已通过' : c.status === 'pending' ? '待审核' : '已拒绝'
                }}</span>
              </div>
              <div class="comment-text">{{ c.content }}</div>
              <div class="comment-meta">{{ formatDate(c.created_at) }} · 获赞 {{ c.likes }}</div>
            </div>
          </div>
          <div v-if="!dashboard.stats.recent_comments.length" class="empty-state">暂无评论</div>
        </div>
      </div>
    </template>
  </div>
</template>

<style scoped>
.dashboard-page { max-width: 1200px; margin: 0 auto; }
.page-header { margin-bottom: 24px; }
.page-title { font-size: 22px; font-weight: 600; color: #e2e8f0; margin-bottom: 4px; }
.page-desc { font-size: 14px; color: #6b7a99; }
.loading-container { text-align: center; padding: 80px; color: #6b7a99; }
.loading-spinner { font-size: 14px; color: #638cff; }

.stats-grid {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 16px;
  margin-bottom: 24px;
}
.charts-grid {
  display: grid;
  grid-template-columns: 2fr 1fr;
  gap: 16px;
  margin-bottom: 24px;
}
.chart-card {
  background: #161e2e;
  border: 1px solid rgba(99,140,255,0.08);
  border-radius: 10px;
  padding: 20px;
}
.chart-title { font-size: 14px; font-weight: 600; color: #e2e8f0; margin-bottom: 16px; }
.chart-container { height: 280px; position: relative; display: flex; }

/* CSS fallback 柱状图 */
.chart-fallback {
  flex: 1;
  display: flex;
  align-items: flex-end;
  gap: 6px;
  height: 100%;
  padding-top: 40px;
  position: relative;
}
.chart-bar-wrapper {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  height: 100%;
  justify-content: flex-end;
}
.chart-bar {
  width: 100%;
  max-width: 36px;
  background: linear-gradient(180deg, #638cff, rgba(99,140,255,0.3));
  border-radius: 4px 4px 0 0;
  transition: height 0.6s ease;
  min-height: 4px;
}
.chart-bar-label {
  font-size: 9px;
  color: #6b7a99;
  margin-top: 6px;
  white-space: nowrap;
}
.chart-y-axis {
  position: absolute;
  left: 0;
  top: 30px;
  bottom: 30px;
  display: flex;
  flex-direction: column;
  justify-content: space-between;
}
.y-label {
  font-size: 9px;
  color: #4a5568;
  font-family: 'JetBrains Mono', monospace;
}

.top-list { display: flex; flex-direction: column; gap: 12px; }
.top-item { display: flex; align-items: center; gap: 12px; padding: 10px; background: #0c1018; border-radius: 8px; }
.top-rank { width: 24px; height: 24px; border-radius: 6px; display: flex; align-items: center; justify-content: center; font-size: 12px; font-weight: 700; }
.rank-1 { background: rgba(251,191,36,0.15); color: #fbbf24; }
.rank-2 { background: rgba(136,136,136,0.15); color: #aaa; }
.rank-3 { background: rgba(184,122,65,0.15); color: #b87a41; }
.rank-4 { background: rgba(99,140,255,0.08); color: #6b7a99; }
.top-info { flex: 1; min-width: 0; }
.top-title { font-size: 13px; color: #dde4f0; font-weight: 500; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.top-meta { font-size: 11px; color: #6b7a99; margin-top: 2px; display: flex; gap: 12px; }

.recent-card { background: #161e2e; border: 1px solid rgba(99,140,255,0.08); border-radius: 10px; padding: 20px; }
.comment-list { display: flex; flex-direction: column; gap: 12px; }
.comment-item { display: flex; gap: 12px; padding: 10px; background: #0c1018; border-radius: 8px; }
.comment-avatar { width: 36px; height: 36px; border-radius: 50%; display: flex; align-items: center; justify-content: center; font-size: 14px; font-weight: 700; color: #fff; flex-shrink: 0; }
.comment-body { flex: 1; min-width: 0; }
.comment-header { display: flex; align-items: center; gap: 8px; margin-bottom: 4px; }
.comment-nickname { font-size: 13px; font-weight: 500; color: #dde4f0; }
.comment-status { font-size: 10px; padding: 1px 6px; border-radius: 4px; font-family: 'JetBrains Mono', monospace; }
.status-approved { background: rgba(52,211,153,0.12); color: #34d399; }
.status-pending { background: rgba(251,191,36,0.12); color: #fbbf24; }
.status-rejected { background: rgba(248,113,113,0.12); color: #f87171; }
.comment-text { font-size: 13px; color: #8892b0; line-height: 1.5; }
.comment-meta { font-size: 11px; color: #4a5568; margin-top: 4px; }
.empty-state { text-align: center; padding: 30px; color: #4a5568; font-size: 13px; }

@media (max-width: 768px) {
  .stats-grid { grid-template-columns: repeat(2, 1fr); }
  .charts-grid { grid-template-columns: 1fr; }
}
</style>