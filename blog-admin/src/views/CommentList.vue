<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import api from '../api'
import PageHeader from '../components/PageHeader.vue'
import { siteUrl } from '../site'

const comments = ref<any[]>([])
const total = ref(0)
const loading = ref(false)
const query = reactive({ page: 1, page_size: 10, status: '0', q: '' })
const counts = reactive({ pending: 0, approved: 0, rejected: 0, total: 0 })
const selected = ref<any[]>([])
const busyIds = ref<number[]>([])

const statusTabs = computed(() => [
  { label: '待审核', value: '0', count: counts.pending },
  { label: '已通过', value: '1', count: counts.approved },
  { label: '已拒绝', value: '2', count: counts.rejected },
  { label: '全部', value: '-1', count: counts.total },
])

// 头像用作者名首字母，配一组稳定的柔和色
const avatarColors = ['var(--accent)', 'var(--aqua)', 'var(--pink)', '#e6a23c', '#7c9bff', '#f08a5d']
function avatarColor(name: string) {
  let sum = 0
  for (const ch of name || '?') sum += ch.charCodeAt(0)
  return avatarColors[sum % avatarColors.length]
}
function initial(name: string) {
  return (name || '匿').trim().charAt(0).toUpperCase()
}

async function loadCounts() {
  try {
    const res: any = await api.get('/api/v1/admin/comments/counts')
    const d = res.data ?? {}
    counts.pending = d.pending ?? 0
    counts.approved = d.approved ?? 0
    counts.rejected = d.rejected ?? 0
    counts.total = d.total ?? 0
  } catch {
    /* 计数失败不影响主流程 */
  }
}

async function load() {
  loading.value = true
  try {
    const res: any = await api.get('/api/v1/admin/comments', { params: query })
    comments.value = res.data ?? []
    total.value = res.total ?? 0
  } finally {
    loading.value = false
  }
}

function refreshAll() {
  loadCounts()
  load()
}

function switchTab(v: string) {
  query.status = v
  query.page = 1
  selected.value = []
  load()
}

function search() {
  query.page = 1
  load()
}

function clearSearch() {
  query.q = ''
  query.page = 1
  load()
}

async function review(row: any, status: number) {
  busyIds.value = [...busyIds.value, row.id]
  try {
    await api.put(`/api/v1/admin/comments/${row.id}/status`, { status })
    ElMessage.success(status === 1 ? '已通过' : '已拒绝')
    refreshAll()
  } finally {
    busyIds.value = busyIds.value.filter((id) => id !== row.id)
  }
}

async function remove(row: any) {
  try {
    await ElMessageBox.confirm('确认删除该评论？此操作不可恢复。', '删除确认', {
      type: 'warning',
      confirmButtonText: '删除',
      confirmButtonClass: 'el-button--danger',
    })
  } catch {
    return
  }
  busyIds.value = [...busyIds.value, row.id]
  try {
    await api.delete(`/api/v1/admin/comments/${row.id}`)
    ElMessage.success('已删除')
    refreshAll()
  } finally {
    busyIds.value = busyIds.value.filter((id) => id !== row.id)
  }
}

/* ---------------- 批量操作 ---------------- */
function toggleSelect(row: any) {
  const hit = selected.value.find((c) => c.id === row.id)
  if (hit) selected.value = selected.value.filter((c) => c.id !== row.id)
  else selected.value = [...selected.value, row]
}

function toggleAll() {
  if (selected.value.length === comments.value.length) selected.value = []
  else selected.value = [...comments.value]
}

const allSelected = computed(
  () => comments.value.length > 0 && selected.value.length === comments.value.length,
)

async function batchReview(status: number) {
  if (!selected.value.length) return
  const ids = selected.value.map((c) => c.id)
  const res: any = await api.post('/api/v1/admin/comments/batch/status', { ids, status })
  ElMessage.success(`${status === 1 ? '已通过' : '已拒绝'} ${res.affected ?? ids.length} 条评论`)
  selected.value = []
  refreshAll()
}

async function batchRemove() {
  if (!selected.value.length) return
  const ids = selected.value.map((c) => c.id)
  try {
    await ElMessageBox.confirm(`确认删除选中的 ${ids.length} 条评论？此操作不可恢复。`, '批量删除', {
      type: 'warning',
      confirmButtonText: '删除',
      confirmButtonClass: 'el-button--danger',
    })
  } catch {
    return
  }
  const res: any = await api.post('/api/v1/admin/comments/batch/delete', { ids })
  ElMessage.success(`已删除 ${res.affected ?? ids.length} 条评论`)
  selected.value = []
  refreshAll()
}

// 打开评论所属文章的读者端页面
function openPost(c: any) {
  if (c.post_slug) window.open(`${siteUrl}/posts/${c.post_slug}`, '_blank')
}

function fmtTime(s?: string) {
  return (s || '').slice(0, 16).replace('T', ' ')
}

const statusMeta = computed(() => [
  { text: '待审核', cls: 'pending' },
  { text: '已通过', cls: 'approved' },
  { text: '已拒绝', cls: 'rejected' },
])

onMounted(refreshAll)
</script>

<template>
  <div class="comment-list">
    <PageHeader title="评论管理" :desc="`待审核 ${counts.pending} 条 · 当前筛选 ${total} 条`" />

    <!-- 筛选工具栏 -->
    <div class="toolbar glass-panel">
      <div class="toolbar-main">
        <div class="status-tabs">
          <button
            v-for="t in statusTabs"
            :key="t.value"
            class="status-tab"
            :class="{ active: query.status === t.value }"
            @click="switchTab(t.value)"
          >
            {{ t.label }}
            <span v-if="t.count > 0" class="tab-badge num">{{ t.count }}</span>
          </button>
        </div>

        <div class="search-box">
          <el-input
            v-model="query.q"
            placeholder="搜索作者、邮箱或评论内容…"
            clearable
            @keyup.enter="search"
            @clear="clearSearch"
          >
            <template #prefix><el-icon><Search /></el-icon></template>
          </el-input>
          <el-button type="primary" @click="search">搜索</el-button>
        </div>
      </div>

      <!-- 批量操作条 -->
      <transition name="bulk">
        <div v-if="selected.length" class="bulk-bar">
          <span class="bulk-info num">已选 {{ selected.length }} 条</span>
          <el-button size="small" type="primary" plain @click="batchReview(1)">
            <el-icon><Check /></el-icon>&nbsp;通过
          </el-button>
          <el-button size="small" plain @click="batchReview(2)">
            <el-icon><Close /></el-icon>&nbsp;拒绝
          </el-button>
          <el-button size="small" plain type="danger" @click="batchRemove">
            <el-icon><Delete /></el-icon>&nbsp;删除
          </el-button>
          <el-button size="small" text @click="selected = []">取消选择</el-button>
        </div>
      </transition>
    </div>

    <!-- 评论流 -->
    <div v-loading="loading" class="list">
      <div v-if="comments.length" class="list-head">
        <button class="check-all" :class="{ on: allSelected }" @click="toggleAll">
          <el-icon v-if="allSelected"><Select /></el-icon>
          <span v-else class="check-empty" />
          {{ allSelected ? '取消全选' : '全选本页' }}
        </button>
        <el-button text size="small" :loading="loading" @click="refreshAll">
          <el-icon><Refresh /></el-icon>&nbsp;刷新
        </el-button>
      </div>

      <article
        v-for="c in comments"
        :key="c.id"
        class="comment-card glass-panel"
        :class="{ picked: selected.some((s) => s.id === c.id) }"
      >
        <button
          class="c-check"
          :class="{ on: selected.some((s) => s.id === c.id) }"
          :title="selected.some((s) => s.id === c.id) ? '取消选择' : '选择该评论'"
          @click="toggleSelect(c)"
        >
          <el-icon v-if="selected.some((s) => s.id === c.id)"><Check /></el-icon>
        </button>

        <div class="c-avatar" :style="{ background: avatarColor(c.author_name) }">
          {{ initial(c.author_name) }}
        </div>

        <div class="c-body">
          <div class="c-head">
            <div class="c-author">
              <strong>{{ c.author_name || '匿名' }}</strong>
              <span v-if="c.author_email" class="c-email">{{ c.author_email }}</span>
            </div>
            <span class="c-status" :class="statusMeta[c.status]?.cls">
              {{ statusMeta[c.status]?.text }}
            </span>
          </div>

          <p class="c-content">{{ c.content }}</p>

          <div class="c-foot">
            <span class="c-time"><el-icon><Clock /></el-icon> {{ fmtTime(c.created_at) }}</span>
            <span
              v-if="c.post_title"
              class="c-post"
              title="查看原文（新窗口）"
              @click="openPost(c)"
            >
              <el-icon><Link /></el-icon>《{{ c.post_title }}》
            </span>
            <span v-else class="c-post gone">原文章已删除</span>
            <span v-if="c.parent_id" class="c-reply">回复 #{{ c.parent_id }}</span>

            <div class="c-actions">
              <el-button
                v-if="c.status !== 1"
                size="small"
                type="primary"
                plain
                :loading="busyIds.includes(c.id)"
                @click="review(c, 1)"
              >
                <el-icon><Check /></el-icon>&nbsp;通过
              </el-button>
              <el-button
                v-if="c.status !== 2"
                size="small"
                plain
                :disabled="busyIds.includes(c.id)"
                @click="review(c, 2)"
              >
                <el-icon><Close /></el-icon>&nbsp;拒绝
              </el-button>
              <el-button size="small" plain type="danger" @click="remove(c)">
                <el-icon><Delete /></el-icon>&nbsp;删除
              </el-button>
            </div>
          </div>
        </div>
      </article>

      <el-empty
        v-if="!loading && !comments.length"
        :description="query.q ? '没有匹配的评论' : '该状态下暂无评论'"
        :image-size="96"
      />
    </div>

    <div v-if="total > query.page_size" class="pager glass-panel">
      <el-pagination
        v-model:current-page="query.page"
        v-model:page-size="query.page_size"
        :total="total"
        :page-sizes="[10, 20, 50]"
        background
        layout="total, sizes, prev, pager, next"
        @current-change="load"
        @size-change="() => { query.page = 1; load() }"
      />
    </div>
  </div>
</template>

<style scoped>
.comment-list {
  max-width: 900px;
  margin: 0 auto;
}

.toolbar {
  display: flex;
  flex-direction: column;
  gap: 12px;
  padding: 12px 14px;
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
  flex-wrap: wrap;
}

.status-tab {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  border: none;
  background: transparent;
  color: var(--muted);
  font-size: 13.5px;
  font-weight: 500;
  padding: 7px 14px;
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

.tab-badge {
  min-width: 18px;
  height: 18px;
  padding: 0 5px;
  display: grid;
  place-items: center;
  border-radius: 999px;
  font-size: 11px;
  font-weight: 700;
  background: var(--pink);
  color: #fff;
}

.status-tab.active .tab-badge {
  background: var(--accent-ink);
  color: var(--accent);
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

/* 评论流 */
.list {
  display: flex;
  flex-direction: column;
  gap: 12px;
  min-height: 120px;
}

.list-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 4px;
}

.check-all {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  border: none;
  background: transparent;
  color: var(--muted);
  font-size: 12.5px;
  font-family: inherit;
  cursor: pointer;
  padding: 4px 6px;
  transition: color 0.2s;
}

.check-all:hover {
  color: var(--fg);
}

.check-empty {
  width: 15px;
  height: 15px;
  border: 1px solid var(--border-strong);
  display: inline-block;
}

.check-all .el-icon {
  font-size: 15px;
  color: var(--accent);
}

.comment-card {
  position: relative;
  display: flex;
  gap: 14px;
  padding: 16px 18px;
  transition: border-color 0.2s, transform 0.2s var(--admin-ease);
}

.comment-card:hover {
  border-color: var(--accent-a32);
  transform: translateY(-1px);
}

.comment-card.picked {
  border-color: var(--accent-a50);
  background: var(--accent-a04);
}

/* 选择框 */
.c-check {
  position: absolute;
  top: 10px;
  right: 10px;
  width: 20px;
  height: 20px;
  display: grid;
  place-items: center;
  border-radius: 0;
  border: 1px solid var(--border-strong);
  background: var(--ghost-bg);
  color: var(--accent-ink);
  font-size: 12px;
  cursor: pointer;
  padding: 0;
  transition: all 0.18s var(--admin-ease);
}

.c-check:hover {
  border-color: var(--accent-a60);
}

.c-check.on {
  background: var(--accent);
  border-color: var(--accent);
}

.c-avatar {
  flex: 0 0 40px;
  width: 40px;
  height: 40px;
  display: grid;
  place-items: center;
  border-radius: 0;
  clip-path: polygon(
    var(--corner-cut-sm) 0,
    100% 0,
    100% calc(100% - var(--corner-cut-sm)),
    calc(100% - var(--corner-cut-sm)) 100%,
    0 100%,
    0 var(--corner-cut-sm)
  );
  font-size: 16px;
  font-weight: 700;
  color: var(--accent-ink);
}

.c-body {
  flex: 1;
  min-width: 0;
}

.c-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 8px;
  padding-right: 26px;
}

.c-author {
  display: flex;
  align-items: baseline;
  gap: 9px;
  min-width: 0;
}

.c-author strong {
  font-size: 14px;
  color: var(--fg);
}

.c-email {
  font-size: 12px;
  color: var(--faint);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.c-status {
  flex: 0 0 auto;
  font-size: 11.5px;
  font-weight: 600;
  padding: 3px 10px;
  border-radius: 0;
  font-family: var(--mono);
  letter-spacing: 0.04em;
}

.c-status.pending {
  color: #e6a23c;
  background: rgba(230, 162, 60, 0.14);
}

.c-status.approved {
  color: var(--aqua);
  background: var(--aqua-a12);
}

.c-status.rejected {
  color: var(--danger);
  background: color-mix(in srgb, var(--danger) 14%, transparent);
}

.c-content {
  margin: 0;
  font-size: 13.5px;
  line-height: 1.65;
  color: var(--fg-dim);
  word-break: break-word;
}

.c-foot {
  display: flex;
  align-items: center;
  gap: 14px;
  margin-top: 12px;
  flex-wrap: wrap;
}

.c-time,
.c-reply {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  font-size: 12px;
  color: var(--faint);
}

.c-reply {
  color: var(--aqua);
}

/* 评论所属文章 */
.c-post {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  font-size: 12px;
  color: var(--muted);
  max-width: 260px;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  cursor: pointer;
  transition: color 0.2s;
}

.c-post:hover {
  color: var(--accent);
}

.c-post.gone {
  cursor: default;
  color: var(--faint);
  opacity: 0.7;
}

.c-post.gone:hover {
  color: var(--faint);
}

.c-actions {
  margin-left: auto;
  display: flex;
  gap: 8px;
}

.pager {
  display: flex;
  justify-content: center;
  padding: 14px;
  margin-top: var(--admin-gap);
}

@media (max-width: 640px) {
  .c-actions {
    margin-left: 0;
    width: 100%;
  }
  .toolbar-main {
    align-items: stretch;
    flex-direction: column;
  }
  .search-box {
    max-width: none;
  }
}
</style>