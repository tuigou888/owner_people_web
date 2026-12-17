<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import api from '../api'
import PageHeader from '../components/PageHeader.vue'
import { siteUrl } from '../site'

const route = useRoute()
const router = useRouter()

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

// 标签筛选：来自 /tags 页的「查看文章」跳转（?tag=xxx）
const tagFilter = computed(() => (route.query.tag as string) || '')

// 批量选择与行内发布状态切换
const selected = ref<any[]>([])
const togglingIds = ref<number[]>([])

async function load() {
  loading.value = true
  try {
    const params: any = { ...query }
    if (tagFilter.value) params.tag = tagFilter.value
    const res: any = await api.get('/api/v1/admin/posts', { params })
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

function clearTagFilter() {
  router.replace({ query: {} })
}

// 从标签页跳转过来时（可能已停留在本页），监听 query 变化刷新
watch(tagFilter, () => search())

/* ---------------- 快捷发布 / 下架（行内开关 + 批量） ---------------- */
async function setStatus(ids: number[], publish: boolean) {
  const results = await Promise.allSettled(
    ids.map((id) => api.put(`/api/v1/admin/posts/${id}/status`, { publish })),
  )
  const ok = results.filter((r) => r.status === 'fulfilled').length
  const failed = ids.length - ok
  if (failed === 0) {
    ElMessage.success(publish ? `已发布 ${ok} 篇文章` : `已下架 ${ok} 篇文章`)
  } else {
    ElMessage.warning(`成功 ${ok} 篇，失败 ${failed} 篇`)
  }
  load()
}

function toggleRow(row: any, publish: boolean) {
  togglingIds.value = [...togglingIds.value, row.id]
  setStatus([row.id], publish).finally(() => {
    togglingIds.value = togglingIds.value.filter((id) => id !== row.id)
  })
}

async function batchSet(publish: boolean) {
  const ids = selected.value.map((r) => r.id)
  if (!ids.length) return
  try {
    await ElMessageBox.confirm(
      `确认将选中的 ${ids.length} 篇文章${publish ? '发布' : '下架'}？`,
      publish ? '批量发布' : '批量下架',
      { type: 'info', confirmButtonText: publish ? '发布' : '下架' },
    )
  } catch {
    return
  }
  await setStatus(ids, publish)
}

async function batchRemove() {
  const ids = selected.value.map((r) => r.id)
  if (!ids.length) return
  try {
    await ElMessageBox.confirm(
      `确认将选中的 ${ids.length} 篇文章移入回收站？可在回收站恢复或永久删除。`,
      '批量删除',
      {
        type: 'warning',
        confirmButtonText: '移入回收站',
        confirmButtonClass: 'el-button--danger',
      },
    )
  } catch {
    return
  }
  const results = await Promise.allSettled(ids.map((id) => api.delete(`/api/v1/admin/posts/${id}`)))
  const ok = results.filter((r) => r.status === 'fulfilled').length
  const failed = ids.length - ok
  if (failed === 0) {
    ElMessage.success(`已移入回收站 ${ok} 篇`)
  } else {
    ElMessage.warning(`成功 ${ok} 篇，失败 ${failed} 篇`)
  }
  load()
}

/* ---------------- 单篇操作 ---------------- */
async function remove(row: any) {
  try {
    await ElMessageBox.confirm(
      `确认将「${row.title}」移入回收站？可在回收站恢复或永久删除。`,
      '移入回收站',
      {
        type: 'warning',
        confirmButtonText: '移入回收站',
        confirmButtonClass: 'el-button--danger',
      },
    )
  } catch {
    return
  }
  await api.delete(`/api/v1/admin/posts/${row.id}`)
  ElMessage.success('已移入回收站')
  load()
}

function openSite(row: any) {
  window.open(`${siteUrl}/posts/${row.slug}`, '_blank')
}

function fmtDate(s?: string) {
  return (s || '').slice(0, 10)
}

onMounted(load)
</script>

<template>
  <div class="post-list">
    <PageHeader title="文章管理" :desc="`共 ${total} 篇文章${tagFilter ? ` · 筛选标签「${tagFilter}」` : ''}`">
      <template #actions>
        <router-link to="/posts/new">
          <el-button type="primary"><el-icon><EditPen /></el-icon>&nbsp;写文章</el-button>
        </router-link>
      </template>
    </PageHeader>

    <!-- 工具栏 -->
    <div class="toolbar glass-panel">
      <div class="toolbar-main">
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

        <button
          v-if="tagFilter"
          class="tag-chip"
          title="点击移除标签筛选"
          @click="clearTagFilter"
        >
          <el-icon><PriceTag /></el-icon>
          {{ tagFilter }}
          <el-icon class="chip-x"><Close /></el-icon>
        </button>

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

      <!-- 批量操作条：选中文章后出现 -->
      <transition name="bulk">
        <div v-if="selected.length" class="bulk-bar">
          <span class="bulk-info num">已选 {{ selected.length }} 篇</span>
          <el-button size="small" type="primary" plain @click="batchSet(true)">
            <el-icon><Upload /></el-icon>&nbsp;发布
          </el-button>
          <el-button size="small" plain @click="batchSet(false)">
            <el-icon><Download /></el-icon>&nbsp;下架
          </el-button>
          <el-button size="small" plain type="danger" @click="batchRemove">
            <el-icon><Delete /></el-icon>&nbsp;删除
          </el-button>
          <el-button size="small" text @click="selected = []">取消选择</el-button>
        </div>
      </transition>
    </div>

    <!-- 表格 -->
    <div class="table-wrap glass-panel" v-loading="loading">
      <el-table
        :data="posts"
        style="width: 100%"
        row-key="id"
        @selection-change="(rows: any[]) => (selected = rows)"
      >
        <el-table-column type="selection" width="42" />

        <el-table-column label="文章" min-width="300">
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
                  <router-link
                    v-for="tag in row.tags"
                    :key="tag.id"
                    :to="`/posts?tag=${encodeURIComponent(tag.name)}`"
                    class="tag"
                    :title="`筛选标签「${tag.name}」`"
                  >
                    {{ tag.name }}
                  </router-link>
                </div>
              </div>
            </div>
          </template>
        </el-table-column>

        <el-table-column label="状态" width="128" align="center">
          <template #default="{ row }">
            <el-switch
              :model-value="row.status === 1"
              :loading="togglingIds.includes(row.id)"
              inline-prompt
              active-text="发布"
              inactive-text="草稿"
              title="快捷发布 / 下架"
              style="--el-switch-on-color: var(--accent); --el-switch-off-color: var(--border-strong)"
              @change="(v: any) => toggleRow(row, !!v)"
            />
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

        <el-table-column label="操作" width="180" align="center" fixed="right">
          <template #default="{ row }">
            <div class="row-actions">
              <router-link :to="`/posts/${row.id}/edit`" class="act edit" title="编辑">
                <el-icon><EditPen /></el-icon>
              </router-link>
              <button
                v-if="row.status === 1"
                class="act view"
                title="查看原文（新窗口）"
                @click="openSite(row)"
              >
                <el-icon><Top /></el-icon>
              </button>
              <button class="act del" title="删除" @click="remove(row)">
                <el-icon><Delete /></el-icon>
              </button>
            </div>
          </template>
        </el-table-column>

        <template #empty>
          <el-empty :description="tagFilter ? `没有使用标签「${tagFilter}」的文章` : '没有匹配的文章'" :image-size="90" />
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
  flex-direction: column;
  gap: 12px;
  padding: 12px 16px;
  margin-bottom: var(--admin-gap);
}

.toolbar-main {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  flex-wrap: wrap;
}

.status-tabs {
  display: inline-flex;
  gap: 4px;
  padding: 4px;
  border-radius: 0;
  background: var(--glass-bar);
  border: 1px solid var(--border);
}

.status-tab {
  border: none;
  background: transparent;
  color: var(--muted);
  font-size: 13.5px;
  font-weight: 500;
  padding: 7px 16px;
  border-radius: 0;
  cursor: pointer;
  transition: all 0.2s var(--admin-ease);
  font-family: inherit;
}

.status-tab:hover {
  color: var(--fg);
}

.status-tab.active {
  color: var(--accent-ink);
  background: var(--accent);
  font-weight: 600;
  box-shadow: 0 4px 14px -6px var(--accent-a60);
}

/* 标签筛选 chip */
.tag-chip {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 6px 12px;
  border-radius: 0;
  border: 1px solid var(--aqua-a32);
  background: var(--aqua-a12);
  color: var(--aqua);
  font-size: 12.5px;
  font-family: var(--mono);
  cursor: pointer;
  transition: all 0.2s var(--admin-ease);
}

.tag-chip:hover {
  border-color: var(--aqua);
  background: var(--aqua-a20);
}

.tag-chip .chip-x {
  font-size: 12px;
  opacity: 0.7;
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

/* 批量操作条 */
.bulk-bar {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 9px 14px;
  border-radius: 0;
  background: var(--accent-a08);
  border: 1px solid var(--accent-a32);
  flex-wrap: wrap;
}

.bulk-info {
  font-size: 13px;
  font-weight: 600;
  color: var(--accent);
  margin-right: 4px;
}

.bulk-enter-active,
.bulk-leave-active {
  transition: all 0.22s var(--admin-ease);
}

.bulk-enter-from,
.bulk-leave-to {
  opacity: 0;
  transform: translateY(-4px);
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
  border-bottom-color: var(--border);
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
  color: var(--fg);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  transition: color 0.2s;
}

.post-title:hover {
  color: var(--accent);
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
  color: var(--faint);
  font-family: 'SF Mono', ui-monospace, monospace;
}

.tag {
  font-size: 11px;
  color: var(--aqua);
  background: var(--aqua-a12);
  border: 1px solid var(--aqua-a20);
  padding: 1px 8px;
  border-radius: 0;
  font-family: var(--mono);
  letter-spacing: 0.04em;
  transition: all 0.2s;
}

.tag:hover {
  color: var(--aqua);
  border-color: var(--aqua-a32);
  background: var(--aqua-a20);
  text-decoration: none;
}

.views {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  font-size: 13px;
  color: var(--fg-dim);
}

.date {
  font-size: 12.5px;
  color: var(--muted);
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
  border-radius: 0;
  border: 1px solid var(--border-strong);
  background: var(--ghost-bg);
  color: var(--fg-dim);
  cursor: pointer;
  font-size: 15px;
  transition: all 0.2s var(--admin-ease);
}

.act.edit:hover {
  color: var(--accent);
  border-color: var(--accent-a40);
  background: var(--accent-a10);
}

.act.view:hover {
  color: var(--aqua);
  border-color: var(--aqua-a32);
  background: var(--aqua-a12);
}

.act.del:hover {
  color: var(--danger);
  border-color: var(--danger);
  background: color-mix(in srgb, var(--danger) 12%, transparent);
}

.pager {
  display: flex;
  justify-content: flex-end;
  padding-top: 18px;
}

@media (max-width: 720px) {
  .toolbar-main {
    flex-direction: column;
    align-items: stretch;
  }
  .search-box {
    max-width: none;
  }
}
</style>