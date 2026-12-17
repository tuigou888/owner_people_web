<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import api from '../api'
import PageHeader from '../components/PageHeader.vue'

const tags = ref<any[]>([])
const loading = ref(false)
// 正在删除的标签 id（卡片级 loading）
const deletingIds = ref<number[]>([])

const totalRefs = computed(() => tags.value.reduce((sum, t) => sum + (t.post_count ?? 0), 0))

/* ---------------- 新建标签 ---------------- */
const createVisible = ref(false)
const newTagName = ref('')
const creating = ref(false)

function openCreate() {
  newTagName.value = ''
  createVisible.value = true
}

async function submitCreate() {
  const name = newTagName.value.trim()
  if (!name) {
    ElMessage.warning('请输入标签名称')
    return
  }
  creating.value = true
  try {
    await api.post('/api/v1/admin/tags', { name })
    ElMessage.success('已新建标签')
    createVisible.value = false
    load()
  } catch {
    // 错误提示（含重名 409）由拦截器统一弹出
  } finally {
    creating.value = false
  }
}

async function load() {
  loading.value = true
  try {
    const res: any = await api.get('/api/v1/admin/tags')
    tags.value = res.data ?? []
  } finally {
    loading.value = false
  }
}

async function remove(tag: any) {
  try {
    await ElMessageBox.confirm(
      `确认删除标签「${tag.name}」？它将从 ${tag.post_count ?? 0} 篇文章上摘除，此操作不可恢复。`,
      '删除标签',
      { type: 'warning', confirmButtonText: '删除', confirmButtonClass: 'el-button--danger' },
    )
  } catch {
    return
  }
  deletingIds.value = [...deletingIds.value, tag.id]
  try {
    await api.delete(`/api/v1/admin/tags/${tag.id}`)
    ElMessage.success('已删除标签')
    load()
  } finally {
    deletingIds.value = deletingIds.value.filter((id) => id !== tag.id)
  }
}

onMounted(load)
</script>

<template>
  <div class="tag-list">
    <PageHeader
      title="标签管理"
      :desc="`共 ${tags.length} 个标签 · 文章引用合计 ${totalRefs} 次`"
    >
      <template #actions>
        <el-button :loading="loading" @click="load">
          <el-icon><Refresh /></el-icon>&nbsp;刷新
        </el-button>
        <el-button type="primary" @click="openCreate">
          <el-icon><Plus /></el-icon>&nbsp;新建标签
        </el-button>
      </template>
    </PageHeader>

    <!-- 新建标签弹窗 -->
    <el-dialog
      v-model="createVisible"
      title="新建标签"
      width="420px"
      align-center
      @closed="newTagName = ''"
    >
      <el-input
        v-model="newTagName"
        maxlength="64"
        show-word-limit
        placeholder="输入标签名称，如：Rust"
        @keyup.enter="submitCreate"
      />
      <template #footer>
        <el-button @click="createVisible = false">取消</el-button>
        <el-button type="primary" :loading="creating" @click="submitCreate">创建</el-button>
      </template>
    </el-dialog>

    <div v-loading="loading" class="grid-wrap">
      <div v-if="tags.length" class="tag-grid">
        <div v-for="t in tags" :key="t.id" class="tag-card glass-panel">
          <div class="tc-head">
            <span class="tc-icon"><el-icon><PriceTag /></el-icon></span>
            <div class="tc-name-wrap">
              <h3 class="tc-name">{{ t.name }}</h3>
              <span class="tc-slug mono">/{{ t.slug }}</span>
            </div>
          </div>

          <div class="tc-count">
            <span class="tc-num num">{{ t.post_count ?? 0 }}</span>
            <span class="tc-label">篇文章引用</span>
          </div>

          <div class="tc-foot">
            <router-link :to="`/posts?tag=${encodeURIComponent(t.name)}`" class="tc-link">
              查看文章 →
            </router-link>
            <button
              class="tc-del"
              title="删除标签"
              :disabled="deletingIds.includes(t.id)"
              @click="remove(t)"
            >
              <el-icon><Delete /></el-icon>
            </button>
          </div>
        </div>
      </div>

      <el-empty
        v-else-if="!loading"
        description="还没有标签——点击右上角「新建标签」或直接在文章编辑器里输入"
        :image-size="96"
      />
    </div>
  </div>
</template>

<style scoped>
.tag-list {
  max-width: 1180px;
  margin: 0 auto;
}

.grid-wrap {
  min-height: 200px;
}

.tag-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(240px, 1fr));
  gap: var(--admin-gap);
}

.tag-card {
  display: flex;
  flex-direction: column;
  padding: 18px;
  transition: border-color 0.2s, transform 0.2s var(--admin-ease);
}

.tag-card:hover {
  border-color: var(--accent-a32);
  transform: translateY(-2px);
}

.tc-head {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 16px;
}

.tc-icon {
  flex: 0 0 38px;
  width: 38px;
  height: 38px;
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
  background: var(--accent-a12);
  border: 1px solid var(--accent-a32);
  color: var(--accent);
  font-size: 18px;
}

.tc-name-wrap {
  min-width: 0;
}

.tc-name {
  margin: 0;
  font-size: 15.5px;
  font-weight: 650;
  color: var(--fg);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.tc-slug {
  display: block;
  margin-top: 3px;
  font-size: 11px;
  color: var(--faint);
  letter-spacing: 0.04em;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.tc-count {
  display: flex;
  align-items: baseline;
  gap: 8px;
  padding: 10px 12px;
  margin-bottom: 14px;
  border-radius: 0;
  background: var(--ghost-bg);
  border: 1px solid var(--border);
}

.tc-num {
  font-size: 22px;
  font-weight: 750;
  color: var(--aqua);
  line-height: 1;
}

.tc-label {
  font-size: 12px;
  color: var(--muted);
}

.tc-foot {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-top: auto;
}

.tc-link {
  font-size: 12.5px;
  color: var(--muted);
  transition: color 0.2s;
}

.tc-link:hover {
  color: var(--accent);
}

.tc-del {
  width: 30px;
  height: 30px;
  display: grid;
  place-items: center;
  border-radius: 0;
  border: 1px solid var(--border-strong);
  background: var(--ghost-bg);
  color: var(--fg-dim);
  cursor: pointer;
  font-size: 14px;
  transition: all 0.2s var(--admin-ease);
}

.tc-del:hover:not(:disabled) {
  color: var(--danger);
  border-color: var(--danger);
  background: color-mix(in srgb, var(--danger) 12%, transparent);
}

.tc-del:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}
</style>