<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import api from '../api'
import PageHeader from '../components/PageHeader.vue'

const comments = ref<any[]>([])
const total = ref(0)
const loading = ref(false)
const pendingCount = ref(0)
const query = reactive({ page: 1, page_size: 10, status: '0' })

const statusTabs = [
  { label: '待审核', value: '0' },
  { label: '已通过', value: '1' },
  { label: '已拒绝', value: '2' },
  { label: '全部', value: '-1' },
]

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

async function loadPending() {
  try {
    const res: any = await api.get('/api/v1/admin/stats/overview')
    pendingCount.value = res.data?.comments?.pending ?? 0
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

function switchTab(v: string) {
  query.status = v
  query.page = 1
  load()
}

async function review(row: any, status: number) {
  await api.put(`/api/v1/admin/comments/${row.id}/status`, { status })
  ElMessage.success(status === 1 ? '已通过' : '已拒绝')
  loadPending()
  load()
}

async function remove(row: any) {
  try {
    await ElMessageBox.confirm('确认删除该评论？此操作不可恢复。', '删除确认', {
      type: 'warning',
      confirmButtonText: '删除',
    })
  } catch {
    return
  }
  await api.delete(`/api/v1/admin/comments/${row.id}`)
  ElMessage.success('已删除')
  loadPending()
  load()
}

function fmtTime(s?: string) {
  return (s || '').slice(0, 16).replace('T', ' ')
}

const statusMeta = computed(() => ([
  { text: '待审核', cls: 'pending' },
  { text: '已通过', cls: 'approved' },
  { text: '已拒绝', cls: 'rejected' },
]))

onMounted(() => {
  load()
  loadPending()
})
</script>

<template>
  <div class="comment-list">
    <PageHeader title="评论管理" :desc="`待审核 ${pendingCount} 条 · 当前筛选 ${total} 条`" />

    <!-- 状态筛选 -->
    <div class="toolbar glass-panel">
      <div class="status-tabs">
        <button
          v-for="t in statusTabs"
          :key="t.value"
          class="status-tab"
          :class="{ active: query.status === t.value }"
          @click="switchTab(t.value)"
        >
          {{ t.label }}
          <span v-if="t.value === '0' && pendingCount > 0" class="tab-badge num">{{ pendingCount }}</span>
        </button>
      </div>
      <el-button :loading="loading" text @click="load">
        <el-icon><Refresh /></el-icon>&nbsp;刷新
      </el-button>
    </div>

    <!-- 评论流 -->
    <div v-loading="loading" class="list">
      <article v-for="c in comments" :key="c.id" class="comment-card glass-panel">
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
            <span v-if="c.parent_id" class="c-reply">回复 #{{ c.parent_id }}</span>

            <div class="c-actions">
              <el-button
                v-if="c.status !== 1"
                size="small"
                type="primary"
                plain
                @click="review(c, 1)"
              >
                <el-icon><Check /></el-icon>&nbsp;通过
              </el-button>
              <el-button
                v-if="c.status !== 2"
                size="small"
                plain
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

      <el-empty v-if="!loading && !comments.length" description="该状态下暂无评论" :image-size="96" />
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
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  padding: 10px 14px;
  margin-bottom: var(--admin-gap);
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
  display: inline-flex;
  align-items: center;
  gap: 7px;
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

/* 评论流 */
.list {
  display: flex;
  flex-direction: column;
  gap: 12px;
  min-height: 120px;
}

.comment-card {
  display: flex;
  gap: 14px;
  padding: 16px 18px;
  transition: border-color 0.2s, transform 0.2s var(--admin-ease);
}

.comment-card:hover {
  border-color: var(--accent-a32);
  transform: translateY(-1px);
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
}
</style>