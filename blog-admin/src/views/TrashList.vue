<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import api from '../api'
import PageHeader from '../components/PageHeader.vue'

const posts = ref<any[]>([])
const total = ref(0)
const loading = ref(false)
const query = reactive({ page: 1, page_size: 10, q: '' })
const busyIds = ref<number[]>([])
const purgingAll = ref(false)

async function load() {
  loading.value = true
  try {
    const res: any = await api.get('/api/v1/admin/trash/posts', { params: query })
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

async function restore(row: any) {
  busyIds.value = [...busyIds.value, row.id]
  try {
    await api.post(`/api/v1/admin/posts/${row.id}/restore`)
    ElMessage.success(`已恢复「${row.title}」`)
    load()
  } finally {
    busyIds.value = busyIds.value.filter((id) => id !== row.id)
  }
}

async function purge(row: any) {
  try {
    await ElMessageBox.confirm(
      `确认永久删除「${row.title}」？正文、标签关联与评论都会被清除，不可恢复。`,
      '永久删除',
      { type: 'warning', confirmButtonText: '永久删除', confirmButtonClass: 'el-button--danger' },
    )
  } catch {
    return
  }
  busyIds.value = [...busyIds.value, row.id]
  try {
    await api.delete(`/api/v1/admin/posts/${row.id}/purge`)
    ElMessage.success('已永久删除')
    load()
  } finally {
    busyIds.value = busyIds.value.filter((id) => id !== row.id)
  }
}

async function purgeAll() {
  if (!total.value) return
  try {
    await ElMessageBox.confirm(
      `确认清空回收站？将永久删除全部 ${total.value} 篇文章，不可恢复。`,
      '清空回收站',
      { type: 'warning', confirmButtonText: '清空', confirmButtonClass: 'el-button--danger' },
    )
  } catch {
    return
  }
  purgingAll.value = true
  try {
    const res: any = await api.delete('/api/v1/admin/trash')
    ElMessage.success(`已清空回收站（${res.deleted ?? 0} 篇）`)
    query.page = 1
    load()
  } finally {
    purgingAll.value = false
  }
}

function fmtTime(s?: string) {
  return (s || '').slice(0, 16).replace('T', ' ')
}

onMounted(load)
</script>

<template>
  <div class="trash-list">
    <PageHeader title="回收站" :desc="`已删除文章 ${total} 篇 · 可恢复或永久删除`">
      <template #actions>
        <el-button :loading="loading" @click="load">
          <el-icon><Refresh /></el-icon>&nbsp;刷新
        </el-button>
        <el-button type="danger" plain :loading="purgingAll" :disabled="!total" @click="purgeAll">
          <el-icon><Delete /></el-icon>&nbsp;清空回收站
        </el-button>
      </template>
    </PageHeader>

    <div class="toolbar glass-panel">
      <div class="search-box">
        <el-input
          v-model="query.q"
          placeholder="按标题搜索回收站…"
          clearable
          @keyup.enter="search"
          @clear="search"
        >
          <template #prefix><el-icon><Search /></el-icon></template>
        </el-input>
        <el-button type="primary" @click="search">搜索</el-button>
      </div>
      <p class="hint">
        <el-icon><InfoFilled /></el-icon>
        回收站中的文章不再对读者可见，也不再参与搜索与统计。
      </p>
    </div>

    <div class="table-wrap glass-panel" v-loading="loading">
      <el-table :data="posts" style="width: 100%" row-key="id">
        <el-table-column label="文章" min-width="300">
          <template #default="{ row }">
            <div class="post-cell">
              <div class="cover" :class="{ empty: !row.cover_url }">
                <img v-if="row.cover_url" :src="row.cover_url" :alt="row.title" />
                <el-icon v-else><Picture /></el-icon>
              </div>
              <div class="post-meta">
                <span class="post-title">{{ row.title }}</span>
                <div class="post-sub">
                  <span class="slug">/{{ row.slug }}</span>
                  <span class="status-tag" :class="row.status === 1 ? 'pub' : 'draft'">
                    {{ row.status === 1 ? '已发布' : '草稿' }}
                  </span>
                </div>
              </div>
            </div>
          </template>
        </el-table-column>

        <el-table-column label="删除时间" width="160">
          <template #default="{ row }">
            <span class="date">{{ fmtTime(row.deleted_at) }}</span>
          </template>
        </el-table-column>

        <el-table-column label="操作" width="220" align="center" fixed="right">
          <template #default="{ row }">
            <div class="row-actions">
              <el-button
                size="small"
                type="primary"
                plain
                :loading="busyIds.includes(row.id)"
                @click="restore(row)"
              >
                <el-icon><RefreshLeft /></el-icon>&nbsp;恢复
              </el-button>
              <el-button
                size="small"
                plain
                type="danger"
                :disabled="busyIds.includes(row.id)"
                @click="purge(row)"
              >
                <el-icon><Delete /></el-icon>&nbsp;彻底删除
              </el-button>
            </div>
          </template>
        </el-table-column>

        <template #empty>
          <el-empty description="回收站是空的" :image-size="90" />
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
.trash-list {
  max-width: 1180px;
  margin: 0 auto;
}

.toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  padding: 12px 16px;
  margin-bottom: var(--admin-gap);
  flex-wrap: wrap;
}

.search-box {
  display: flex;
  gap: 10px;
  flex: 1;
  max-width: 360px;
  min-width: 220px;
}

.search-box .el-input {
  flex: 1;
}

.hint {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  margin: 0;
  font-size: 12.5px;
  color: var(--faint);
}

.table-wrap {
  padding: 6px 16px 16px;
}

.table-wrap :deep(.el-table) {
  background: transparent;
}

.table-wrap :deep(.el-table td.el-table__cell),
.table-wrap :deep(.el-table th.el-table__cell.is-leaf) {
  border-bottom-color: var(--border);
}

.post-cell {
  display: flex;
  align-items: center;
  gap: 13px;
}

.cover {
  flex: 0 0 62px;
  width: 62px;
  height: 42px;
  border-radius: 0;
  overflow: hidden;
  display: grid;
  place-items: center;
  background: var(--chip-bg);
  border: 1px solid var(--border);
  color: var(--faint);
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
  color: var(--fg-dim);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.post-sub {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-top: 5px;
}

.slug {
  font-size: 11.5px;
  color: var(--faint);
  font-family: 'SF Mono', ui-monospace, monospace;
}

.status-tag {
  font-size: 11px;
  padding: 1px 7px;
  font-family: var(--mono);
}

.status-tag.pub {
  color: var(--accent);
  background: var(--accent-a12);
}

.status-tag.draft {
  color: var(--muted);
  background: var(--chip-bg);
}

.date {
  font-size: 12.5px;
  color: var(--muted);
  font-variant-numeric: tabular-nums;
}

.row-actions {
  display: inline-flex;
  gap: 8px;
}

.pager {
  display: flex;
  justify-content: flex-end;
  padding-top: 18px;
}

@media (max-width: 720px) {
  .toolbar {
    align-items: stretch;
    flex-direction: column;
  }
  .search-box {
    max-width: none;
  }
}
</style>