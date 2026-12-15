<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import api from '../api'

const data = ref<any>(null)
const loading = ref(true)

async function load() {
  loading.value = true
  try {
    const res: any = await api.get('/api/v1/admin/stats/overview')
    data.value = res.data
  } finally {
    loading.value = false
  }
}

// 趋势柱状图高度：相对最大值归一化，全 0 时留最小高度
const maxPv = computed(() => Math.max(1, ...(data.value?.trend ?? []).map((t: any) => t.pv)))

function barHeight(pv: number) {
  return `${Math.max(2, Math.round((pv / maxPv.value) * 100))}%`
}

onMounted(load)
</script>

<template>
  <div v-loading="loading" class="page">
    <header class="bar">
      <h2>数据看板</h2>
      <div>
        <router-link to="/posts" style="margin-right: 8px">
          <el-button>文章管理</el-button>
        </router-link>
        <router-link to="/comments">
          <el-button>评论管理</el-button>
        </router-link>
      </div>
    </header>

    <div v-if="data" class="cards">
      <div class="card">
        <p class="label">文章</p>
        <p class="value">{{ data.posts.total }}</p>
        <p class="sub">已发布 {{ data.posts.published }} · 草稿 {{ data.posts.draft }}</p>
      </div>
      <div class="card">
        <p class="label">评论</p>
        <p class="value">{{ data.comments.total }}</p>
        <p class="sub" :class="{ warn: data.comments.pending > 0 }">
          待审核 {{ data.comments.pending }}
        </p>
      </div>
      <div class="card">
        <p class="label">总阅读量</p>
        <p class="value">{{ data.views.total }}</p>
        <p class="sub">全部已发布文章累计</p>
      </div>
      <div class="card">
        <p class="label">今日 PV</p>
        <p class="value">{{ data.views.today }}</p>
        <p class="sub">Redis 实时计数</p>
      </div>
    </div>

    <section v-if="data" class="panel">
      <h3>近 7 天访问趋势</h3>
      <div class="chart">
        <div v-for="t in data.trend" :key="t.day" class="col">
          <span class="num">{{ t.pv }}</span>
          <div class="bar-wrap">
            <div class="bar" :style="{ height: barHeight(t.pv) }" />
          </div>
          <span class="day">{{ t.day.slice(5) }}</span>
        </div>
      </div>
    </section>

    <section v-if="data" class="panel">
      <h3>热门文章 Top 10</h3>
      <el-table :data="data.top_posts" stripe>
        <el-table-column label="#" type="index" width="60" />
        <el-table-column prop="title" label="标题" min-width="240" />
        <el-table-column prop="views" label="阅读量" width="110" />
      </el-table>
    </section>
  </div>
</template>

<style scoped>
.page {
  max-width: 960px;
  margin: 0 auto;
  padding: 24px;
}
.bar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
}
.bar h2 {
  margin: 0;
}
.cards {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 16px;
  margin-bottom: 24px;
}
.card {
  background: #fff;
  border: 1px solid #ebeef5;
  border-radius: 8px;
  padding: 16px 20px;
}
.label {
  margin: 0;
  color: #909399;
  font-size: 13px;
}
.value {
  margin: 6px 0;
  font-size: 28px;
  font-weight: 600;
  color: #303133;
}
.sub {
  margin: 0;
  font-size: 12px;
  color: #909399;
}
.sub.warn {
  color: #e6a23c;
}
.panel {
  background: #fff;
  border: 1px solid #ebeef5;
  border-radius: 8px;
  padding: 16px 20px;
  margin-bottom: 20px;
}
.panel h3 {
  margin: 0 0 16px;
  font-size: 15px;
}
.chart {
  display: flex;
  align-items: flex-end;
  gap: 12px;
  height: 180px;
}
.col {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  height: 100%;
}
.num {
  font-size: 12px;
  color: #606266;
}
.bar-wrap {
  flex: 1;
  width: 100%;
  display: flex;
  align-items: flex-end;
  justify-content: center;
  padding: 6px 0;
}
.bar {
  width: 60%;
  background: linear-gradient(180deg, #409eff, #79bbff);
  border-radius: 4px 4px 0 0;
  min-height: 2px;
}
.day {
  font-size: 12px;
  color: #909399;
}
</style>
