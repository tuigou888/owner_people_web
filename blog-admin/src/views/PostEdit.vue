<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { MdEditor } from 'md-editor-v3'
import 'md-editor-v3/lib/style.css'
import api from '../api'

const route = useRoute()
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

onMounted(async () => {
  if (editId.value === null) return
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
  } finally {
    loading.value = false
  }
})

// 编辑器图片上传：先向后端拿预签名 URL，浏览器直传 MinIO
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

// 封面上传：复用预签名直传逻辑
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

async function save() {
  if (!form.title.trim()) {
    ElMessage.warning('请填写标题')
    return
  }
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
    ElMessage.success(form.publish ? '已保存并发布' : '草稿已保存')
    router.push('/posts')
  } catch {
    // 错误提示由拦截器统一处理
  } finally {
    saving.value = false
  }
}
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
        </div>
      </div>
      <div class="bar-right">
        <el-switch
          v-model="form.publish"
          active-text="发布"
          inline-prompt
          style="--el-switch-on-color: #c6f24e; --el-switch-off-color: rgba(255,255,255,0.14)"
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
          theme="dark"
          :toolbars-exclude="['github', 'save']"
          placeholder="开始撰写你的文章…（支持 Markdown，图片可直接拖拽上传）"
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

          <label class="field">
            <span class="field-label">Slug</span>
            <el-input v-model="form.slug" placeholder="hello-world（URL 路径）" />
            <span class="field-hint">留空则由标题自动生成</span>
          </label>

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
          <h3 class="set-title"><el-icon><PriceTag /></el-icon> 标签</h3>
          <el-select
            v-model="form.tags"
            multiple
            filterable
            allow-create
            default-first-option
            placeholder="输入后回车创建"
            style="width: 100%"
          />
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
  border-radius: 10px;
  border: 1px solid rgba(255, 255, 255, 0.1);
  background: rgba(255, 255, 255, 0.03);
  color: #b9c0ce;
  cursor: pointer;
  font-size: 17px;
  transition: all 0.2s var(--admin-ease);
}

.back-btn:hover {
  color: #c6f24e;
  border-color: rgba(198, 242, 78, 0.4);
  background: rgba(198, 242, 78, 0.08);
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
  color: #f4f6fa;
}

.status-pill {
  font-size: 11.5px;
  font-weight: 600;
  padding: 3px 10px;
  border-radius: 999px;
}

.status-pill.pub {
  color: #c6f24e;
  background: rgba(198, 242, 78, 0.12);
}

.status-pill.draft {
  color: #8b93a5;
  background: rgba(255, 255, 255, 0.06);
}

.bar-right {
  display: flex;
  align-items: center;
  gap: 16px;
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
  border-radius: var(--admin-radius-sm);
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
  color: #eef1f6;
  letter-spacing: 0.02em;
}

.set-title .el-icon {
  color: #c6f24e;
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
  color: #8b93a5;
  margin-bottom: 7px;
  font-weight: 500;
}

.field-hint {
  display: block;
  font-size: 11.5px;
  color: #565d6d;
  margin-top: 6px;
}

/* 封面 */
.cover-preview {
  position: relative;
  margin-bottom: 12px;
  border-radius: var(--admin-radius-sm);
  overflow: hidden;
  border: 1px solid rgba(255, 255, 255, 0.1);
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
  background: rgba(5, 6, 10, 0.72);
  color: #eef1f6;
  cursor: pointer;
  font-size: 14px;
  transition: all 0.2s;
}

.cover-clear:hover {
  background: #ff6b6b;
  color: #fff;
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