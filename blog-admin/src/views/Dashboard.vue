<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { ElMessage } from 'element-plus'
import api from '../api'
import PageHeader from '../components/PageHeader.vue'
import StatCard from '../components/StatCard.vue'
import TrendChart from '../components/TrendChart.vue'

const loading = ref(true)
const data = ref<any>(null)
const pendingComments = ref<any[]>([])

async function load() {
  loading.value = true
  try {
    const [stats, comments]: any[] = await Promise.all([
      api.get('/api/v1/admin/stats/overview'),
      api.get('/api/v1/admin/comments', { params: { status: 0, page: 1, page_size: 5 } }),
    ])
    data.value = stats.data
    pendingComments.value = comments.data ?? []
  } finally {
    loading.value = false
  }
}

async function approve(row: any) {
  await api.put(`/api/v1/admin/comments/${row.id}/status`, { status: 1 })
  ElMessage.success('已通过该评论')
  pendingComments.value = pendingComments.value.filter((c) => c.id !== row.id)
  // 同步刷新看板计数
  const stats: any = await api.get('/api/v1/admin/stats/overview')
  data.value = stats.data
}

function fmt(n: number) {
  return (n ?? 0).toLocaleString('en-US')
}

onMounted(load)
</script>

<template>
  <div v-loading="loading" class="dash">
    <PageHeader title="数据看板" desc="站点内容、互动与访问概览">
      <template #actions>
        <el-button :loading="loading" @click="load">
          <el-icon><Refresh /></el-icon>&nbsp;刷新
        </el-button>
        <router-link to="/posts/new">
          <el-button type="primary"><el-icon><EditPen /></el-icon>&nbsp;写文章</el-button>
        </router-link>
      </template>
    </PageHeader>

    <template v-if="data">
      <!-- KPI 卡片 -->
      <div class="kpi-grid">
        <StatCard
          icon="Document"
          tone="accent"
          label="文章总数"
          :value="fmt(data.posts.total)"
          :hint="`已发布 ${data.posts.published} · 草稿 ${data.posts.draft}${data.posts.trash ? ` · 回收站 ${data.posts.trash}` : ''}`"
        />
        <StatCard
          icon="ChatDotRound"
          tone="aqua"
          label="评论总数"
          :value="fmt(data.comments.total)"
          :hint="`待审核 ${data.comments.pending ?? 0} · 已拒绝 ${data.comments.rejected ?? 0}`"
        />
        <StatCard
          icon="View"
          tone="pink"
          label="总阅读量"
          :value="fmt(data.views.total)"
          hint="全部已发布文章累计"
        />
        <StatCard
          icon="Odometer"
          tone="warn"
          label="今日 PV"
          :value="fmt(data.views.today)"
          hint="Redis 实时计数"
        />
      </div>

      <!-- 访问趋势 -->
      <section class="panel glass-panel">
        <div class="panel-head">
          <div>
            <h3>近 7 天访问趋势</h3>
            <p class="panel-sub">每日页面访问量（PV）</p>
          </div>
          <span class="legend"><i class="dot" /> 访问量</span>
        </div>
        <TrendChart :points="data.trend || []" />
      </section>

      <!-- 底部两栏：热门文章 + 待审核评论 -->
      <div class="bottom-grid">
        <section class="panel glass-panel">
          <div class="panel-head">
            <div>
              <h3>热门文章 Top 10</h3>
              <p class="panel-sub">按累计阅读量排序</p>
            </div>
            <router-link to="/posts" class="more">全部文章 →</router-link>
          </div>

          <div v-if="data.top_posts?.length" class="rank-list">
            <div v-for="(p, i) in data.top_posts" :key="p.id" class="rank-row">
              <span class="rank-no" :class="{ top: i < 3 }">{{ i + 1 }}</span>
              <router-link :to="`/posts/${p.id}/edit`" class="rank-title">
                {{ p.title }}
              </router-link>
              <span class="rank-views num">
                <el-icon><View /></el-icon> {{ fmt(p.views) }}
              </span>
            </div>
          </div>
          <el-empty v-else description="暂无已发布文章" :image-size="72" />
        </section>

        <section class="panel glass-panel">
          <div class="panel-head">
            <div>
              <h3>待审核评论</h3>
              <p class="panel-sub">最近 5 条待处理</p>
            </div>
            <router-link to="/comments" class="more">去处理 →</router-link>
          </div>

          <div v-if="pendingComments.length" class="pending-list">
            <div v-for="c in pendingComments" :key="c.id" class="pending-row">
              <div class="pending-main">
                <div class="pending-top">
                  <strong>{{ c.author_name || '匿名' }}</strong>
                  <span class="pending-time">{{ (c.created_at || '').slice(5, 16).replace('T', ' ') }}</span>
                </div>
                <p class="pending-text">{{ c.content }}</p>
              </div>
              <el-button size="small" type="primary" plain @click="approve(c)">通过</el-button>
            </div>
          </div>
          <el-empty v-else description="太好了，没有待审核评论" :image-size="72" />
        </section>
      </div>
    </template>
  </div>
</template>

<style scoped>
.dash {
  max-width: 1180px;
  margin: 0 auto;
}

.kpi-grid {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: var(--admin-gap);
  margin-bottom: var(--admin-gap);
}

.panel {
  padding: 20px 22px;
  margin-bottom: var(--admin-gap);
}

.panel-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 18px;
}

.panel-head h3 {
  margin: 0;
  font-size: 15.5px;
  font-weight: 650;
  color: var(--fg);
}

.panel-sub {
  margin: 5px 0 0;
  font-size: 12.5px;
  color: var(--faint);
}

.legend {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  font-size: 12.5px;
  color: var(--muted);
}

.legend .dot {
  width: 9px;
  height: 9px;
  border-radius: 50%;
  background: linear-gradient(135deg, var(--aqua), var(--accent));
}

.more {
  font-size: 13px;
  color: var(--muted);
  white-space: nowrap;
  transition: color 0.2s;
}

.more:hover {
  color: var(--accent);
}

.bottom-grid {
  display: grid;
  grid-template-columns: 1.35fr 1fr;
  gap: var(--admin-gap);
}

.bottom-grid .panel {
  margin-bottom: 0;
}

/* 热门排行榜 */
.rank-list {
  display: flex;
  flex-direction: column;
}

.rank-row {
  display: flex;
  align-items: center;
  gap: 13px;
  padding: 11px 4px;
  border-bottom: 1px solid var(--border);
}

.rank-row:last-child {
  border-bottom: none;
}

.rank-no {
  flex: 0 0 24px;
  height: 24px;
  display: grid;
  place-items: center;
  border-radius: 0;
  font-size: 12px;
  font-weight: 700;
  color: var(--muted);
  background: var(--chip-bg);
  font-variant-numeric: tabular-nums;
}

.rank-no.top {
  color: var(--accent-ink);
  background: linear-gradient(135deg, var(--accent), var(--aqua));
}

.rank-title {
  flex: 1;
  min-width: 0;
  color: var(--fg-dim);
  font-size: 13.5px;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  transition: color 0.2s;
}

.rank-title:hover {
  color: var(--accent);
}

.rank-views {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  font-size: 12.5px;
  color: var(--muted);
  white-space: nowrap;
}

/* 待审核评论 */
.pending-list {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.pending-row {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px 14px;
  border-radius: 0;
  background: var(--glass-bar);
  border: 1px solid var(--border);
}

.pending-main {
  flex: 1;
  min-width: 0;
}

.pending-top {
  display: flex;
  align-items: baseline;
  gap: 9px;
  margin-bottom: 4px;
}

.pending-top strong {
  font-size: 13px;
  color: var(--fg);
}

.pending-time {
  font-size: 11.5px;
  color: var(--faint);
}

.pending-text {
  margin: 0;
  font-size: 12.5px;
  color: var(--muted);
  line-height: 1.5;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

@media (max-width: 1080px) {
  .kpi-grid {
    grid-template-columns: repeat(2, 1fr);
  }
  .bottom-grid {
    grid-template-columns: 1fr;
  }
}

@media (max-width: 560px) {
  .kpi-grid {
    grid-template-columns: 1fr;
  }
}
</style>