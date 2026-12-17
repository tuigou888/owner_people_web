<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { MdEditor } from 'md-editor-v3'
import 'md-editor-v3/lib/style.css'
import api from '../api'
import { useTheme } from '../composables/useTheme'

const route = useRoute()
const { theme } = useTheme()
const router = useRouter()
const editId = ref<number | null>(route.params.id ? Number(route.params.id) : null)
const loading = ref(false)
const saving = ref(false)

const form = reactive({
  title: '',
  slug: '',
  summary: '',
  content_md: '',
  cover_url: '',
  tags: [] as string[],
  publish: false,
})
// 编辑器实时产出的 HTML，保存时一并提交（服务端会做白名单净化）
const html = ref('')
// slug 是否被手动改过（未改过则跟随标题自动生成）
const slugTouched = ref(false)
// 是否有未保存到服务器的更改
const dirty = ref(false)
// 首屏加载/恢复完成前不触发自动保存，避免误标脏
const ready = ref(false)

/* ---------------- 编辑器外观（代码/预览主题，本地持久化） ---------------- */
const PREFS_KEY = 'admin-editor-prefs'
// md-editor-v3 内置的代码高亮主题（暗色编辑器下自动取 dark 变体）
const CODE_THEMES = ['atom', 'github', 'a11y', 'gradient', 'kimbie', 'paraiso', 'qtcreator', 'stackoverflow']
const PREVIEW_THEMES = [
  { value: 'default', label: '默认' },
  { value: 'github', label: 'GitHub' },
  { value: 'vuepress', label: 'VuePress' },
  { value: 'mk-cute', label: '可爱' },
  { value: 'smart-blue', label: 'Smart Blue' },
  { value: 'cyanosis', label: '青紫' },
]
const codeTheme = ref('atom')
const previewTheme = ref('default')

function loadPrefs() {
  try {
    const raw = localStorage.getItem(PREFS_KEY)
    if (!raw) return
    const p = JSON.parse(raw)
    if (p.codeTheme) codeTheme.value = p.codeTheme
    if (p.previewTheme) previewTheme.value = p.previewTheme
  } catch {
    /* 忽略损坏的本地配置 */
  }
}
function savePrefs() {
  localStorage.setItem(PREFS_KEY, JSON.stringify({ codeTheme: codeTheme.value, previewTheme: previewTheme.value }))
}
watch([codeTheme, previewTheme], savePrefs)

/* ---------------- 工具栏（参考常见开源编辑器分组排布） ----------------
 * 注意：刻意不启用 pageFullscreen（含工具栏按钮）。md-editor-v3 5.8.5 中该开关会给
 * 根节点加上 md-editor-fullscreen（position:fixed + height:auto!important），导致编辑器
 * 高度塌陷、无法编辑。浏览器级 fullscreen 不受影响，故保留。 */
const toolbars = [
  'bold', 'italic', 'strikeThrough', 'underline', '-',
  'title', 'quote', 'unorderedList', 'orderedList', 'task', '-',
  'codeRow', 'code', 'link', 'image', 'table', 'mermaid', 'katex', '-',
  'revoke', 'next', 'prettier', '=',
  'catalog', 'preview', 'previewOnly', 'htmlPreview', 'fullscreen',
]

/* ---------------- 字数 / 阅读时长统计 ---------------- */
const stats = computed(() => {
  const text = form.content_md
  const cjk = (text.match(/[\u4e00-\u9fa5]/g) || []).length
  const latin = (text.replace(/[\u4e00-\u9fa5]/g, ' ').match(/[A-Za-z0-9]+/g) || []).length
  const words = cjk + latin
  const chars = text.replace(/\s/g, '').length
  // 中文约 400 字/分钟，取整、至少 1 分钟
  const minutes = words === 0 ? 0 : Math.max(1, Math.round(words / 400))
  return { words, chars, minutes }
})

/* ---------------- Slug 自动生成 ---------------- */
function generateSlug(title: string) {
  const s = title
    .trim()
    .toLowerCase()
    .replace(/[\s_]+/g, '-')
    .replace(/[^\w\u4e00-\u9fa5-]/g, '')
    .replace(/-+/g, '-')
    .replace(/^-+|-+$/g, '')
  return s || `post-${Date.now().toString(36)}`
}
function regenSlug() {
  if (!form.title.trim()) {
    ElMessage.warning('请先填写标题')
    return
  }
  form.slug = generateSlug(form.title)
  slugTouched.value = true
}
// 标题变化时，若 slug 未被手动修改则跟随标题
watch(
  () => form.title,
  (t) => {
    if (!slugTouched.value) form.slug = generateSlug(t)
  },
)

/* ---------------- 标签候选：拉取已有标签供下拉选择（仍可输入新建） ---------------- */
const tagOptions = ref<string[]>([])
async function loadTagOptions() {
  try {
    const res: any = await api.get('/api/v1/admin/tags')
    tagOptions.value = (res.data ?? []).map((t: any) => t.name)
  } catch {
    /* 候选加载失败不影响手动输入 */
  }
}

/* ---------------- 图片上传：预签名 URL 直传 MinIO ---------------- */
async function onUploadImg(files: File[], callback: (urls: string[]) => void) {
  const urls: string[] = []
  try {
    for (const f of files) {
      const res: any = await api.post('/api/v1/admin/upload/presign', {
        filename: f.name,
        content_type: f.type,
      })
      await api.put(res.upload_url, f)
      urls.push(res.public_url)
    }
    callback(urls)
  } catch {
    ElMessage.error('图片上传失败')
  }
}

/* ---------------- 封面上传 ---------------- */
const coverInput = ref<HTMLInputElement | null>(null)
const coverUploading = ref(false)

async function onCoverPicked(e: Event) {
  const input = e.target as HTMLInputElement
  const file = input.files?.[0]
  if (!file) return
  coverUploading.value = true
  try {
    const res: any = await api.post('/api/v1/admin/upload/presign', {
      filename: file.name,
      content_type: file.type,
    })
    await api.put(res.upload_url, file)
    form.cover_url = res.public_url
    ElMessage.success('封面已上传')
  } catch {
    ElMessage.error('封面上传失败')
  } finally {
    coverUploading.value = false
    input.value = ''
  }
}

/* ---------------- 本地草稿自动保存（防丢失，参考开源编辑器的草稿箱） ---------------- */
const draftKey = computed(() => `admin-post-draft:${editId.value ?? 'new'}`)
const lastSavedAt = ref<Date | null>(null)
let autosaveTimer: number | undefined

function writeDraft() {
  try {
    localStorage.setItem(
      draftKey.value,
      JSON.stringify({
        title: form.title,
        slug: form.slug,
        summary: form.summary,
        content_md: form.content_md,
        cover_url: form.cover_url,
        tags: form.tags,
        publish: form.publish,
        savedAt: Date.now(),
      }),
    )
    lastSavedAt.value = new Date()
  } catch {
    /* localStorage 写满等异常时静默降级 */
  }
}
function scheduleAutosave() {
  if (!ready.value) return
  dirty.value = true
  window.clearTimeout(autosaveTimer)
  autosaveTimer = window.setTimeout(writeDraft, 1200)
}
function clearDraft() {
  localStorage.removeItem(draftKey.value)
}
function readDraft(): any | null {
  try {
    const raw = localStorage.getItem(draftKey.value)
    return raw ? JSON.parse(raw) : null
  } catch {
    return null
  }
}
function applyDraft(d: any) {
  form.title = d.title ?? ''
  form.slug = d.slug ?? ''
  form.summary = d.summary ?? ''
  form.content_md = d.content_md ?? ''
  form.cover_url = d.cover_url ?? ''
  form.tags = d.tags ?? []
  form.publish = !!d.publish
  slugTouched.value = true
}

// 监听整个表单（内容在 form.content_md 中），防抖自动保存
watch(form, scheduleAutosave, { deep: true })

const saveStateText = computed(() => {
  if (dirty.value) return '有未保存更改'
  if (lastSavedAt.value) {
    const t = lastSavedAt.value
    const p = (n: number) => String(n).padStart(2, '0')
    return `已自动保存 ${p(t.getHours())}:${p(t.getMinutes())}:${p(t.getSeconds())}`
  }
  return ''
})

/* ---------------- 保存 ---------------- */
async function save() {
  if (!form.title.trim()) {
    ElMessage.warning('请填写标题')
    return
  }
  // 后端要求 slug 非空：留空时兜底用标题生成
  if (!form.slug.trim()) form.slug = generateSlug(form.title)
  saving.value = true
  try {
    const body = {
      title: form.title,
      slug: form.slug,
      summary: form.summary,
      content_md: form.content_md,
      content_html: html.value,
      cover_url: form.cover_url,
      tags: form.tags,
      publish: form.publish,
    }
    if (editId.value !== null) {
      await api.put(`/api/v1/admin/posts/${editId.value}`, body)
    } else {
      await api.post('/api/v1/admin/posts', body)
    }
    clearDraft()
    dirty.value = false
    ElMessage.success(form.publish ? '已保存并发布' : '草稿已保存')
    router.push('/posts')
  } catch {
    // 错误提示由拦截器统一处理
  } finally {
    saving.value = false
  }
}

/* ---------------- Ctrl/Cmd + S 保存 ---------------- */
function onKeydown(e: KeyboardEvent) {
  if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 's') {
    e.preventDefault()
    if (!saving.value && ready.value) save()
  }
}

/* ---------------- 导出 Markdown / HTML ---------------- */
function download(filename: string, content: string, mime: string) {
  const blob = new Blob([content], { type: mime })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = filename
  document.body.appendChild(a)
  a.click()
  document.body.removeChild(a)
  URL.revokeObjectURL(url)
}
function exportMd() {
  if (!form.content_md.trim()) {
    ElMessage.warning('暂无可导出的内容')
    return
  }
  download(`${form.slug || form.title || 'draft'}.md`, form.content_md, 'text/markdown;charset=utf-8')
  ElMessage.success('已导出 Markdown')
}
function exportHtml() {
  if (!html.value) {
    ElMessage.warning('暂无可导出的内容')
    return
  }
  const doc = `<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="utf-8" />
<meta name="viewport" content="width=device-width, initial-scale=1" />
<title>${form.title || '未命名文章'}</title>
<style>
  body { max-width: 760px; margin: 40px auto; padding: 0 20px; line-height: 1.75; color: #24292f; font-family: -apple-system, "Segoe UI", "PingFang SC", "Microsoft YaHei", sans-serif; }
  pre { background: #f6f8fa; padding: 14px 16px; border-radius: 8px; overflow: auto; }
  code { font-family: ui-monospace, SFMono-Regular, Consolas, monospace; }
  img { max-width: 100%; }
  blockquote { margin: 0; padding: 0 1em; color: #57606a; border-left: 0.25em solid #d0d7de; }
  table { border-collapse: collapse; } td, th { border: 1px solid #d0d7de; padding: 6px 12px; }
</style>
</head>
<body>
${html.value}
</body>
</html>`
  download(`${form.slug || form.title || 'draft'}.html`, doc, 'text/html;charset=utf-8')
  ElMessage.success('已导出 HTML')
}
function onExportCommand(cmd: string) {
  if (cmd === 'md') exportMd()
  else if (cmd === 'html') exportHtml()
}

/* ---------------- 生命周期 ---------------- */
onMounted(async () => {
  loadPrefs()
  loadTagOptions()
  window.addEventListener('keydown', onKeydown)

  if (editId.value === null) {
    // 新建文章：尝试恢复本地草稿
    const d = readDraft()
    if (d && (d.content_md || d.title)) {
      applyDraft(d)
      dirty.value = true
      ElMessage.info('已恢复本地草稿')
    }
    ready.value = true
    return
  }

  loading.value = true
  try {
    const res: any = await api.get(`/api/v1/admin/posts/${editId.value}`)
    const p = res.data
    form.title = p.title
    form.slug = p.slug
    form.summary = p.summary
    form.content_md = p.content_md
    form.cover_url = p.cover_url
    form.publish = p.status === 1
    form.tags = (p.tags || []).map((t: any) => t.name)
    slugTouched.value = true

    // 若存在与服务器内容不一致的本地草稿，询问是否恢复（崩溃/误关保护）
    const d = readDraft()
    if (d && d.content_md && d.content_md !== form.content_md) {
      try {
        await ElMessageBox.confirm('检测到与服务器内容不同的本地草稿，是否恢复？', '存在未保存草稿', {
          confirmButtonText: '恢复草稿',
          cancelButtonText: '丢弃',
          type: 'warning',
        })
        applyDraft(d)
        dirty.value = true
      } catch {
        clearDraft()
      }
    } else if (d) {
      clearDraft()
    }
  } finally {
    // 首屏加载/恢复会触发 deep watcher，先等它消费完再置 ready，避免把已加载内容误标为"未保存"
    await nextTick()
    ready.value = true
    loading.value = false
  }
})

onBeforeUnmount(() => {
  window.removeEventListener('keydown', onKeydown)
  window.clearTimeout(autosaveTimer)
})
</script>

<template>
  <div class="post-edit">
    <!-- 顶部操作条 -->
    <div class="edit-bar glass-panel">
      <div class="bar-left">
        <button class="back-btn" title="返回" @click="router.back()">
          <el-icon><ArrowLeft /></el-icon>
        </button>
        <div class="bar-title">
          <h2>{{ editId !== null ? '编辑文章' : '写文章' }}</h2>
          <span class="status-pill" :class="form.publish ? 'pub' : 'draft'">
            {{ form.publish ? '已发布' : '草稿' }}
          </span>
          <span v-if="saveStateText" class="save-state" :class="{ dirty }">
            <i class="state-dot"></i>{{ saveStateText }}
          </span>
        </div>
      </div>
      <div class="bar-right">
        <el-dropdown trigger="click" @command="onExportCommand">
          <el-button class="export-btn">
            <el-icon><Download /></el-icon>&nbsp;导出
          </el-button>
          <template #dropdown>
            <el-dropdown-menu>
              <el-dropdown-item command="md">
                <el-icon><Document /></el-icon>&nbsp;Markdown (.md)
              </el-dropdown-item>
              <el-dropdown-item command="html">
                <el-icon><Files /></el-icon>&nbsp;HTML (.html)
              </el-dropdown-item>
            </el-dropdown-menu>
          </template>
        </el-dropdown>
        <el-switch
          v-model="form.publish"
          active-text="发布"
          inline-prompt
          style="--el-switch-on-color: var(--accent); --el-switch-off-color: var(--border-strong)"
        />
        <el-button :loading="saving" type="primary" @click="save">
          <el-icon><Check /></el-icon>&nbsp;保存
        </el-button>
      </div>
    </div>

    <div v-loading="loading" class="edit-body">
      <!-- 左：Markdown 编辑器 -->
      <div class="editor-col glass-panel">
        <MdEditor
          v-model="form.content_md"
          :theme="theme === 'dark' ? 'dark' : 'light'"
          :toolbars="toolbars"
          :code-theme="codeTheme"
          :preview-theme="previewTheme"
          :auto-detect-code="true"
          :scroll-auto="true"
          placeholder="开始撰写你的文章…（支持 Markdown / 公式 / 图表，图片可拖拽或粘贴上传，Ctrl+S 保存）"
          style="height: calc(100vh - 190px)"
          @onHtmlChanged="(h: string) => (html = h)"
          @onUploadImg="onUploadImg"
        />
      </div>

      <!-- 右：设置面板 -->
      <aside class="settings-col">
        <section class="set-panel glass-panel">
          <h3 class="set-title"><el-icon><Setting /></el-icon> 文章设置</h3>

          <label class="field">
            <span class="field-label">标题</span>
            <el-input v-model="form.title" placeholder="一个响亮的标题" />
          </label>

          <div class="field">
            <span class="field-label">Slug</span>
            <div class="slug-row">
              <el-input v-model="form.slug" placeholder="hello-world（URL 路径）" @input="slugTouched = true" />
              <el-button class="slug-btn" title="根据标题重新生成" @click="regenSlug">
                <el-icon><Refresh /></el-icon>
              </el-button>
            </div>
            <span class="field-hint">留空保存时将按标题自动生成</span>
          </div>

          <label class="field">
            <span class="field-label">摘要</span>
            <el-input
              v-model="form.summary"
              type="textarea"
              :rows="3"
              maxlength="512"
              show-word-limit
              placeholder="一句话介绍这篇文章（可选）"
            />
          </label>
        </section>

        <section class="set-panel glass-panel">
          <h3 class="set-title"><el-icon><DataLine /></el-icon> 统计</h3>
          <div class="stats-grid">
            <div class="stat">
              <span class="stat-num">{{ stats.words }}</span>
              <span class="stat-label">字数</span>
            </div>
            <div class="stat">
              <span class="stat-num">{{ stats.chars }}</span>
              <span class="stat-label">字符</span>
            </div>
            <div class="stat">
              <span class="stat-num">{{ stats.minutes }}'</span>
              <span class="stat-label">阅读</span>
            </div>
          </div>
        </section>

        <section class="set-panel glass-panel">
          <h3 class="set-title"><el-icon><Brush /></el-icon> 外观</h3>
          <label class="field">
            <span class="field-label">代码主题</span>
            <el-select v-model="codeTheme" style="width: 100%">
              <el-option v-for="t in CODE_THEMES" :key="t" :label="t" :value="t" />
            </el-select>
          </label>
          <label class="field">
            <span class="field-label">预览主题</span>
            <el-select v-model="previewTheme" style="width: 100%">
              <el-option v-for="t in PREVIEW_THEMES" :key="t.value" :label="t.label" :value="t.value" />
            </el-select>
          </label>
        </section>

        <section class="set-panel glass-panel">
          <h3 class="set-title"><el-icon><PriceTag /></el-icon> 标签</h3>
          <el-select
            v-model="form.tags"
            multiple
            filterable
            allow-create
            default-first-option
            placeholder="选择已有标签或输入新建"
            style="width: 100%"
          >
            <el-option v-for="t in tagOptions" :key="t" :label="t" :value="t" />
          </el-select>
        </section>

        <section class="set-panel glass-panel">
          <h3 class="set-title"><el-icon><Picture /></el-icon> 封面</h3>
          <div v-if="form.cover_url" class="cover-preview">
            <img :src="form.cover_url" alt="封面预览" />
            <button class="cover-clear" title="移除封面" @click="form.cover_url = ''">
              <el-icon><Close /></el-icon>
            </button>
          </div>
          <el-input v-model="form.cover_url" placeholder="封面图片 URL（可选）" />
          <input
            ref="coverInput"
            type="file"
            accept="image/*"
            hidden
            @change="onCoverPicked"
          />
          <el-button
            class="cover-btn"
            :loading="coverUploading"
            @click="coverInput?.click()"
          >
            <el-icon><Upload /></el-icon>&nbsp;上传封面
          </el-button>
        </section>
      </aside>
    </div>
  </div>
</template>

<style scoped>
.post-edit {
  max-width: 1320px;
  margin: 0 auto;
}

/* 顶部操作条 */
.edit-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  padding: 12px 18px;
  margin-bottom: var(--admin-gap);
  position: sticky;
  top: 0;
  z-index: 15;
}

.bar-left {
  display: flex;
  align-items: center;
  gap: 14px;
}

.back-btn {
  width: 36px;
  height: 36px;
  display: grid;
  place-items: center;
  border-radius: 0;
  border: 1px solid var(--border-strong);
  background: var(--ghost-bg);
  color: var(--fg-dim);
  cursor: pointer;
  font-size: 17px;
  transition: all 0.2s var(--admin-ease);
}

.back-btn:hover {
  color: var(--accent);
  border-color: var(--accent-a40);
  background: var(--accent-a08);
}

.bar-title {
  display: flex;
  align-items: center;
  gap: 11px;
}

.bar-title h2 {
  margin: 0;
  font-size: 17px;
  font-weight: 650;
  color: var(--fg-strong);
}

.status-pill {
  font-size: 11.5px;
  font-weight: 600;
  padding: 3px 10px;
  border-radius: 0;
  font-family: var(--mono);
  letter-spacing: 0.04em;
}

.status-pill.pub {
  color: var(--accent);
  background: var(--accent-a12);
}

.status-pill.draft {
  color: var(--muted);
  background: var(--chip-bg);
}

/* 自动保存 / 未保存状态 */
.save-state {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 11.5px;
  color: var(--faint);
}

.save-state .state-dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: var(--aqua);
}

.save-state.dirty {
  color: #e3b341;
}

.save-state.dirty .state-dot {
  background: #e3b341;
}

.bar-right {
  display: flex;
  align-items: center;
  gap: 16px;
}

.export-btn {
  border-color: var(--scroll-thumb);
  background: var(--ghost-bg);
  color: var(--fg-dim);
}

.export-btn:hover {
  color: var(--accent);
  border-color: var(--accent-a40);
  background: var(--accent-a08);
}

/* 主体双栏 */
.edit-body {
  display: grid;
  grid-template-columns: 1fr 320px;
  gap: var(--admin-gap);
  align-items: start;
}

.editor-col {
  padding: 8px;
  overflow: hidden;
}

/* 让 md-editor 融入暗色面板 */
.editor-col :deep(.md-editor) {
  border: none;
  border-radius: 0;
}

.settings-col {
  display: flex;
  flex-direction: column;
  gap: var(--admin-gap);
  position: sticky;
  top: 84px;
}

.set-panel {
  padding: 18px;
}

.set-title {
  display: flex;
  align-items: center;
  gap: 8px;
  margin: 0 0 16px;
  font-size: 13.5px;
  font-weight: 650;
  color: var(--fg);
  letter-spacing: 0.02em;
}

.set-title .el-icon {
  color: var(--accent);
  font-size: 16px;
}

.field {
  display: block;
  margin-bottom: 15px;
}

.field:last-child {
  margin-bottom: 0;
}

.field-label {
  display: block;
  font-size: 12.5px;
  color: var(--muted);
  margin-bottom: 7px;
  font-weight: 500;
}

.field-hint {
  display: block;
  font-size: 11.5px;
  color: var(--faint);
  margin-top: 6px;
}

/* Slug 行 */
.slug-row {
  display: flex;
  gap: 8px;
}

.slug-btn {
  flex-shrink: 0;
  border-color: var(--scroll-thumb);
  background: var(--ghost-bg);
  color: var(--fg-dim);
}

.slug-btn:hover {
  color: var(--accent);
  border-color: var(--accent-a40);
  background: var(--accent-a08);
}

/* 统计 */
.stats-grid {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 10px;
}

.stat {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 4px;
  padding: 10px 4px;
  border-radius: 0;
  background: var(--ghost-bg);
  border: 1px solid var(--border);
}

.stat-num {
  font-size: 17px;
  font-weight: 700;
  color: var(--accent);
  font-variant-numeric: tabular-nums;
}

.stat-label {
  font-size: 11px;
  color: var(--muted);
}

/* 封面 */
.cover-preview {
  position: relative;
  margin-bottom: 12px;
  border-radius: 0;
  overflow: hidden;
  border: 1px solid var(--border-strong);
}

.cover-preview img {
  width: 100%;
  height: 132px;
  object-fit: cover;
  display: block;
}

.cover-clear {
  position: absolute;
  top: 8px;
  right: 8px;
  width: 26px;
  height: 26px;
  display: grid;
  place-items: center;
  border-radius: 50%;
  border: none;
  background: var(--vignette);
  color: var(--fg);
  cursor: pointer;
  font-size: 14px;
  transition: all 0.2s;
}

.cover-clear:hover {
  background: var(--danger);
  color: var(--accent-ink);
}

.cover-btn {
  width: 100%;
  margin-top: 12px;
}

@media (max-width: 980px) {
  .edit-body {
    grid-template-columns: 1fr;
  }
  .settings-col {
    position: static;
  }
  .editor-col :deep(.md-editor) {
    height: 460px !important;
  }
}
</style>