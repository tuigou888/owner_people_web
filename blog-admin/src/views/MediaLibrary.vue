<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import api from '../api'
import PageHeader from '../components/PageHeader.vue'

const objects = ref<any[]>([])
const loading = ref(false)
const uploading = ref(false)
// 正在删除的对象 key
const deletingKeys = ref<string[]>([])
// 客户端「加载更多」：后端一次最多返回 200 条，这里分批渲染
const PAGE_SIZE = 60
const visibleCount = ref(PAGE_SIZE)
// 加载失败的图片 key（损坏/被删文件），退化为文件图标
const brokenKeys = ref<string[]>([])

function onImgError(key: string) {
  if (!brokenKeys.value.includes(key)) brokenKeys.value = [...brokenKeys.value, key]
}

const visible = computed(() => objects.value.slice(0, visibleCount.value))
const hasMore = computed(() => objects.value.length > visibleCount.value)

const IMAGE_EXTS = ['png', 'jpg', 'jpeg', 'gif', 'webp', 'svg', 'avif', 'bmp', 'ico']

function extOf(key: string) {
  return (key.split('.').pop() || '').toLowerCase()
}
function isImage(key: string) {
  return IMAGE_EXTS.includes(extOf(key))
}
function fileName(key: string) {
  return key.split('/').pop() || key
}
function fmtSize(bytes: number) {
  if (bytes < 1024) return `${bytes} B`
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`
  return `${(bytes / 1024 / 1024).toFixed(2)} MB`
}
function fmtDate(s?: string) {
  return (s || '').slice(0, 10)
}

async function load() {
  loading.value = true
  try {
    const res: any = await api.get('/api/v1/admin/uploads', { params: { limit: 200 } })
    objects.value = res.data ?? []
    visibleCount.value = PAGE_SIZE
  } finally {
    loading.value = false
  }
}

function loadMore() {
  visibleCount.value += PAGE_SIZE
}

/* ---------------- 复制 / 打开 ---------------- */
async function copyUrl(obj: any) {
  try {
    await navigator.clipboard.writeText(obj.url)
    ElMessage.success('链接已复制')
  } catch {
    ElMessage.error('复制失败，请手动选择链接')
  }
}

function openUrl(obj: any) {
  window.open(obj.url, '_blank')
}

/* ---------------- 删除 ---------------- */
async function remove(obj: any) {
  try {
    await ElMessageBox.confirm(`确认删除「${fileName(obj.key)}」？引用它的文章将显示破图。`, '删除文件', {
      type: 'warning',
      confirmButtonText: '删除',
      confirmButtonClass: 'el-button--danger',
    })
  } catch {
    return
  }
  deletingKeys.value = [...deletingKeys.value, obj.key]
  try {
    await api.delete('/api/v1/admin/uploads', { params: { key: obj.key } })
    objects.value = objects.value.filter((o) => o.key !== obj.key)
    ElMessage.success('已删除')
  } finally {
    deletingKeys.value = deletingKeys.value.filter((k) => k !== obj.key)
  }
}

/* ---------------- 上传（预签名直传，支持多选） ---------------- */
const fileInput = ref<HTMLInputElement | null>(null)

async function onFilesPicked(e: Event) {
  const input = e.target as HTMLInputElement
  const files = Array.from(input.files || [])
  if (!files.length) return
  uploading.value = true
  let ok = 0
  try {
    for (const f of files) {
      try {
        const res: any = await api.post('/api/v1/admin/upload/presign', {
          filename: f.name,
          content_type: f.type,
        })
        await api.put(res.upload_url, f)
        ok++
      } catch {
        // 单个失败不中断其余文件，错误提示由拦截器统一弹出
      }
    }
    if (ok > 0) {
      ElMessage.success(`已上传 ${ok} 个文件`)
      load()
    }
  } finally {
    uploading.value = false
    input.value = ''
  }
}

onMounted(load)
</script>

<template>
  <div class="media-library">
    <PageHeader title="媒体库" :desc="`已上传 ${objects.length} 个文件（最多展示最近 200 个）`">
      <template #actions>
        <el-button :loading="loading" @click="load">
          <el-icon><Refresh /></el-icon>&nbsp;刷新
        </el-button>
        <el-button type="primary" :loading="uploading" @click="fileInput?.click()">
          <el-icon><Upload /></el-icon>&nbsp;上传图片
        </el-button>
        <input
          ref="fileInput"
          type="file"
          accept="image/*"
          multiple
          hidden
          @change="onFilesPicked"
        />
      </template>
    </PageHeader>

    <div v-loading="loading" class="grid-wrap">
      <div v-if="objects.length" class="media-grid">
        <div v-for="obj in visible" :key="obj.key" class="media-card glass-panel">
          <div class="mc-thumb" :class="{ empty: !isImage(obj.key) || brokenKeys.includes(obj.key) }">
            <img
              v-if="isImage(obj.key) && !brokenKeys.includes(obj.key)"
              :src="obj.url"
              :alt="fileName(obj.key)"
              loading="lazy"
              @click="openUrl(obj)"
              @error="onImgError(obj.key)"
            />
            <el-icon v-else><Document /></el-icon>

            <!-- 悬停操作层 -->
            <div class="mc-overlay">
              <button class="mc-act" title="复制链接" @click="copyUrl(obj)">
                <el-icon><CopyDocument /></el-icon>
              </button>
              <button class="mc-act" title="新窗口打开" @click="openUrl(obj)">
                <el-icon><Top /></el-icon>
              </button>
              <button
                class="mc-act danger"
                title="删除"
                :disabled="deletingKeys.includes(obj.key)"
                @click="remove(obj)"
              >
                <el-icon><Delete /></el-icon>
              </button>
            </div>
          </div>

          <div class="mc-foot">
            <span class="mc-name" :title="obj.key">{{ fileName(obj.key) }}</span>
            <span class="mc-meta num">
              {{ fmtSize(obj.size) }} · {{ fmtDate(obj.last_modified) }}
            </span>
          </div>
        </div>
      </div>

      <el-empty v-else-if="!loading" description="媒体库暂无文件——在文章编辑器或上方按钮上传" :image-size="96" />
    </div>

    <div v-if="hasMore" class="load-more">
      <el-button plain @click="loadMore">
        加载更多（剩余 {{ objects.length - visibleCount.length }} 个）
      </el-button>
    </div>
  </div>
</template>

<style scoped>
.media-library {
  max-width: 1180px;
  margin: 0 auto;
}

.grid-wrap {
  min-height: 200px;
}

.media-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(200px, 1fr));
  gap: var(--admin-gap);
}

.media-card {
  overflow: hidden;
  transition: border-color 0.2s, transform 0.2s var(--admin-ease);
}

.media-card:hover {
  border-color: var(--accent-a32);
  transform: translateY(-2px);
}

/* 缩略图 */
.mc-thumb {
  position: relative;
  aspect-ratio: 4 / 3;
  display: grid;
  place-items: center;
  background: var(--chip-bg);
  color: var(--faint);
  font-size: 30px;
  overflow: hidden;
}

.mc-thumb img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  display: block;
  cursor: zoom-in;
  transition: transform 0.3s var(--admin-ease);
}

.media-card:hover .mc-thumb img {
  transform: scale(1.04);
}

/* 悬停操作层 */
.mc-overlay {
  position: absolute;
  inset: 0;
  display: flex;
  align-items: flex-start;
  justify-content: flex-end;
  gap: 6px;
  padding: 8px;
  background: linear-gradient(180deg, var(--vignette), transparent 55%);
  opacity: 0;
  transition: opacity 0.2s;
}

.mc-thumb.empty .mc-overlay {
  background: var(--vignette);
}

.media-card:hover .mc-overlay {
  opacity: 1;
}

.mc-act {
  width: 30px;
  height: 30px;
  display: grid;
  place-items: center;
  border-radius: 0;
  border: 1px solid var(--ghost-border);
  background: var(--glass-bg);
  color: var(--fg-dim);
  cursor: pointer;
  font-size: 14px;
  transition: all 0.18s var(--admin-ease);
}

.mc-act:hover:not(:disabled) {
  color: var(--accent);
  border-color: var(--accent-a40);
  background: var(--accent-a10);
}

.mc-act.danger:hover:not(:disabled) {
  color: var(--danger);
  border-color: var(--danger);
  background: color-mix(in srgb, var(--danger) 14%, transparent);
}

.mc-act:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

/* 文件信息 */
.mc-foot {
  padding: 10px 12px;
  border-top: 1px solid var(--border);
}

.mc-name {
  display: block;
  font-size: 12px;
  color: var(--fg-dim);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  font-family: var(--mono);
}

.mc-meta {
  display: block;
  margin-top: 4px;
  font-size: 11px;
  color: var(--faint);
}

.load-more {
  display: flex;
  justify-content: center;
  padding: 20px 0 4px;
}
</style>