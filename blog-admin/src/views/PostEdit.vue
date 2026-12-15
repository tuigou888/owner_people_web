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
const saving = ref(false)

onMounted(async () => {
  if (editId.value !== null) {
    const res: any = await api.get(`/api/v1/admin/posts/${editId.value}`)
    const p = res.data
    form.title = p.title
    form.slug = p.slug
    form.summary = p.summary
    form.content_md = p.content_md
    form.cover_url = p.cover_url
    form.publish = p.status === 1
    form.tags = (p.tags || []).map((t: any) => t.name)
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

async function save() {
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
    ElMessage.success('已保存')
    router.push('/posts')
  } catch {
    // 错误提示由拦截器统一处理
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <div class="page">
    <header class="bar">
      <h2>{{ editId !== null ? '编辑文章' : '写文章' }}</h2>
      <div>
        <el-button @click="router.back()">返回</el-button>
        <el-button type="primary" :loading="saving" @click="save">保存</el-button>
      </div>
    </header>

    <el-form label-width="90px">
      <el-form-item label="标题">
        <el-input v-model="form.title" />
      </el-form-item>
      <el-form-item label="Slug">
        <el-input v-model="form.slug" placeholder="如 hello-world（URL 路径）" />
      </el-form-item>
      <el-form-item label="摘要">
        <el-input v-model="form.summary" type="textarea" :rows="2" />
      </el-form-item>
      <el-form-item label="标签">
        <el-select
          v-model="form.tags"
          multiple
          filterable
          allow-create
          default-first-option
          placeholder="输入后回车创建"
          style="width: 100%"
        />
      </el-form-item>
      <el-form-item label="封面 URL">
        <el-input v-model="form.cover_url" placeholder="可选；上传图片后可粘贴其地址" />
      </el-form-item>
      <el-form-item label="正文">
        <MdEditor
          v-model="form.content_md"
          style="height: 480px"
          @onHtmlChanged="(h: string) => (html = h)"
          @onUploadImg="onUploadImg"
        />
      </el-form-item>
      <el-form-item label="发布">
        <el-switch v-model="form.publish" active-text="保存后立即发布" />
      </el-form-item>
    </el-form>
  </div>
</template>

<style scoped>
.page {
  max-width: 900px;
  margin: 0 auto;
  padding: 24px;
  background: #fff;
  border-radius: 8px;
}
.bar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 16px;
}
.bar h2 {
  margin: 0;
}
</style>
