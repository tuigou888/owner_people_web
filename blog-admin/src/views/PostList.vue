<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import api from '../api'
import PageHeader from '../components/PageHeader.vue'

const posts = ref<any[]>([])
const total = ref(0)
const loading = ref(false)
const query = reactive({ page: 1, page_size: 10, q: '', status: '-1' })

// 状态筛选选项：value 与后端 status 参数一致
const statusTabs = [
  { label: '全部', value: '-1' },
  { label: '已发布', value: '1' },
  { label: '草稿', value: '0' },
]

async function load() {
  loading.value = true
  try {
    const res: any = await api.get('/api/v1/admin/posts', { params: query })
    posts.value = res.data ?? []
    total.value = res.total ?? 0
  } finally {
    loading.value = false
  }
}

function search() {
  query.page = 1
  load()
}

function switchStatus(v: string) {
  query.status = v
  search()
}

async function remove(row: any) {
  try {
    await ElMessageBox.confirm(`确认删除「${row.title}」？此操作不可恢复。`, '删除确认', {
      type: 'warning',
      confirmButtonText: '删除',
      confirmButtonClass: 'el-button--danger',
    })
  } catch {
    return
  }
  await api.delete(`/api/v1/admin/posts/${row.id}`)
  ElMessage.success('已删除')
  load()
}

function fmtDate(s?: string) {
  return (s || '').slice(0, 10)
}

onMounted(load)
</script>

<template>
  <div class="post-list">
    <PageHeader title="文章管理" :desc="`共 ${total} 篇文章`">
      <template #actions>
        <router-link to="/posts/new">
          <el-button type="primary"><el-icon><EditPen /></el-icon>&nbsp;写文章</el-button>
        </router-link>
      </template>
    </PageHeader>

    <!-- 工具栏 -->
    <div class="toolbar glass-panel">
      <div class="status-tabs">
        <button
          v-for="t in statusTabs"
          :key="t.value"
          class="status-tab"
          :class="{ active: query.status === t.value }"
          @click="switchStatus(t.value)"
        >
          {{ t.label }}
        </button>
      </div>

      <div class="search-box">
        <el-input
          v-model="query.q"
          placeholder="按标题搜索…"
          clearable
          @keyup.enter="search"
          @clear="search"
        >
          <template #prefix><el-icon><Search /></el-icon></template>
        </el-input>
        <el-button type="primary" @click="search">搜索</el-button>
      </div>
    </div>

    <!-- 表格 -->
    <div class="table-wrap glass-panel" v-loading="loading">
      <el-table :data="posts" style="width: 100%" row-key="id">
        <el-table-column label="文章" min-width="320">
          <template #default="{ row }">
            <div class="post-cell">
              <div class="cover" :class="{ empty: !row.cover_url }">
                <img v-if="row.cover_url" :src="row.cover_url" :alt="row.title" />
                <el-icon v-else><Picture /></el-icon>
              </div>
              <div class="post-meta">
                <router-link :to="`/posts/${row.id}/edit`" class="post-title">
                  {{ row.title }}
                </router-link>
                <div class="post-sub">
                  <span class="slug">/{{ row.slug }}</span>
                  <span v-for="tag in row.tags" :key="tag.id" class="tag">{{ tag.name }}</span>
                </div>
              </div>
            </div>
          </template>
        </el-table-column>

        <el-table-column label="状态" width="110" align="center">
          <template #default="{ row }">
            <span class="status-badge" :class="row.status === 1 ? 'pub' : 'draft'">
              <i class="sdot" />{{ row.status === 1 ? '已发布' : '草稿' }}
            </span>
          </template>
        </el-table-column>

        <el-table-column label="阅读" width="100" align="center">
          <template #default="{ row }">
            <span class="views num"><el-icon><View /></el-icon> {{ row.views }}</span>
          </template>
        </el-table-column>

        <el-table-column label="时间" width="130">
          <template #default="{ row }">
            <span class="date">{{ fmtDate(row.published_at || row.created_at) }}</span>
          </template>
        </el-table-column>

        <el-table-column label="操作" width="150" align="center" fixed="right">
          <template #default="{ row }">
            <div class="row-actions">
              <router-link :to="`/posts/${row.id}/edit`" class="act edit" title="编辑">
                <el-icon><EditPen /></el-icon>
              </router-link>
              <button class="act del" title="删除" @click="remove(row)">
                <el-icon><Delete /></el-icon>
              </button>
            </div>
          </template>
        </el-table-column>

        <template #empty>
          <el-empty description="没有匹配的文章" :image-size="90" />
        </template>
      </el-table>

      <div class="pager">
        <el-pagination
          v-model:current-page="query.page"
          v-model:page-size="query.page_size"
          :total="total"
          :page-sizes="[10, 20, 50]"
          background
          layout="total, sizes, prev, pager, next"
          @current-change="load"
          @size-change="search"
        />
      </div>
    </div>
  </div>
</template>

<style scoped>
.post-list {
  max-width: 1180px;
  margin: 0 auto;
}

/* 工具栏 */
.toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  padding: 12px 16px;
  margin-bottom: var(--admin-gap);
  flex-wrap: wrap;
}

.status-tabs {
  display: inline-flex;
  gap: 4px;
  padding: 4px;
  border-radius: 11px;
  background: rgba(255, 255, 255, 0.04);
}

.status-tab {
  border: none;
  background: transparent;
  color: #8b93a5;
  font-size: 13.5px;
  font-weight: 500;
  padding: 7px 16px;
  border-radius: 8px;
  cursor: pointer;
  transition: all 0.2s var(--admin-ease);
  font-family: inherit;
}

.status-tab:hover {
  color: #eef1f6;
}

.status-tab.active {
  color: #0a0d05;
  background: linear-gradient(135deg, #c6f24e, #aee03f);
  font-weight: 600;
  box-shadow: 0 4px 14px -6px rgba(198, 242, 78, 0.6);
}

.search-box {
  display: flex;
  gap: 10px;
  flex: 1;
  max-width: 360px;
}

.search-box .el-input {
  flex: 1;
}

/* 表格容器 */
.table-wrap {
  padding: 6px 16px 16px;
}

.table-wrap :deep(.el-table) {
  background: transparent;
}

.table-wrap :deep(.el-table td.el-table__cell),
.table-wrap :deep(.el-table th.el-table__cell.is-leaf) {
  border-bottom-color: rgba(255, 255, 255, 0.06);
}

/* 文章单元格 */
.post-cell {
  display: flex;
  align-items: center;
  gap: 13px;
}

.cover {
  flex: 0 0 62px;
  width: 62px;
  height: 42px;
  border-radius: 8px;
  overflow: hidden;
  display: grid;
  place-items: center;
  background: rgba(255, 255, 255, 0.05);
  border: 1px solid rgba(255, 255, 255, 0.08);
  color: #565d6d;
  font-size: 18px;
}

.cover img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.post-meta {
  min-width: 0;
}

.post-title {
  display: block;
  font-size: 14px;
  font-weight: 600;
  color: #eef1f6;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  transition: color 0.2s;
}

.post-title:hover {
  color: #c6f24e;
}

.post-sub {
  display: flex;
  align-items: center;
  gap: 7px;
  margin-top: 5px;
  flex-wrap: wrap;
}

.slug {
  font-size: 11.5px;
  color: #6d7484;
  font-family: 'SF Mono', ui-monospace, monospace;
}

.tag {
  font-size: 11px;
  color: #4ff0d0;
  background: rgba(79, 240, 208, 0.1);
  border: 1px solid rgba(79, 240, 208, 0.2);
  padding: 1px 8px;
  border-radius: 999px;
}

/* 状态徽章 */
.status-badge {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 12.5px;
  font-weight: 500;
  padding: 4px 11px;
  border-radius: 999px;
}

.status-badge .sdot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
}

.status-badge.pub {
  color: #c6f24e;
  background: rgba(198, 242, 78, 0.12);
}

.status-badge.pub .sdot {
  background: #c6f24e;
  box-shadow: 0 0 7px 1px rgba(198, 242, 78, 0.7);
}

.status-badge.draft {
  color: #8b93a5;
  background: rgba(255, 255, 255, 0.06);
}

.status-badge.draft .sdot {
  background: #8b93a5;
}

.views {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  font-size: 13px;
  color: #b9c0ce;
}

.date {
  font-size: 12.5px;
  color: #8b93a5;
  font-variant-numeric: tabular-nums;
}

/* 行操作 */
.row-actions {
  display: inline-flex;
  gap: 8px;
}

.act {
  width: 32px;
  height: 32px;
  display: grid;
  place-items: center;
  border-radius: 9px;
  border: 1px solid rgba(255, 255, 255, 0.1);
  background: rgba(255, 255, 255, 0.03);
  color: #b9c0ce;
  cursor: pointer;
  font-size: 15px;
  transition: all 0.2s var(--admin-ease);
}

.act.edit:hover {
  color: #c6f24e;
  border-color: rgba(198, 242, 78, 0.4);
  background: rgba(198, 242, 78, 0.1);
}

.act.del:hover {
  color: #ff6b6b;
  border-color: rgba(255, 107, 107, 0.4);
  background: rgba(255, 107, 107, 0.1);
}

.pager {
  display: flex;
  justify-content: flex-end;
  padding-top: 18px;
}

@media (max-width: 720px) {
  .toolbar {
    flex-direction: column;
    align-items: stretch;
  }
  .search-box {
    max-width: none;
  }
}
</style>