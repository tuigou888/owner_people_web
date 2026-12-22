<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'
import api from '../api'
import PageHeader from '../components/PageHeader.vue'

interface HeaderNavItem {
  label: string
  href: string
}

const defaultHeaderNav: HeaderNavItem[] = [
  { label: '文章', href: '/posts' },
  { label: '归档', href: '/posts' },
  { label: '关于', href: '/#about' },
  { label: '联系', href: '/#contact' },
]

const loading = ref(false)
const saving = ref(false)
const loaded = ref(false)

const form = reactive({
  site_title: '',
  site_tagline: '',
  site_description: '',
  site_footer: '',
  site_footer_prefix: '',
  site_footer_quote: '',
  icp: '',
  site_started_at: '',
  comments_enabled: true,
  header_nav: [...defaultHeaderNav],
})

function parseHeaderNav(raw: unknown): HeaderNavItem[] {
  if (typeof raw !== 'string' || !raw) return defaultHeaderNav.map((item) => ({ ...item }))
  try {
    const value = JSON.parse(raw)
    if (!Array.isArray(value)) return defaultHeaderNav.map((item) => ({ ...item }))
    return value
      .filter((item) => item && typeof item === 'object')
      .map((item) => ({ label: String(item.label ?? ''), href: String(item.href ?? '') }))
  } catch {
    return defaultHeaderNav.map((item) => ({ ...item }))
  }
}

async function load() {
  loading.value = true
  try {
    const res: any = await api.get('/api/v1/admin/settings')
    const d = res.data ?? {}
    form.site_title = d.site_title ?? ''
    form.site_tagline = d.site_tagline ?? ''
    form.site_description = d.site_description ?? ''
    form.site_footer = d.site_footer ?? ''
    form.site_footer_prefix = d.site_footer_prefix ?? ''
    form.site_footer_quote = d.site_footer_quote ?? ''
    form.icp = d.icp ?? ''
    form.site_started_at = d.site_started_at ?? ''
    form.comments_enabled = d.comments_enabled !== '0'
    form.header_nav = parseHeaderNav(d.header_nav)
    loaded.value = true
  } finally {
    loading.value = false
  }
}

function addHeaderNav() {
  if (form.header_nav.length >= 10) return
  form.header_nav.push({ label: '', href: '' })
}

function removeHeaderNav(index: number) {
  form.header_nav.splice(index, 1)
}

function moveHeaderNav(index: number, direction: -1 | 1) {
  const next = index + direction
  if (next < 0 || next >= form.header_nav.length) return
  const [item] = form.header_nav.splice(index, 1)
  form.header_nav.splice(next, 0, item)
}

async function save() {
  for (let i = 0; i < form.header_nav.length; i++) {
    if (!form.header_nav[i].label.trim() || !form.header_nav[i].href.trim()) {
      ElMessage.warning(`第 ${i + 1} 个头部导航需要填写标签和跳转地址`)
      return
    }
  }
  saving.value = true
  try {
    await api.put('/api/v1/admin/settings', {
      site_title: form.site_title,
      site_tagline: form.site_tagline,
      site_description: form.site_description,
      site_footer: form.site_footer,
      site_footer_prefix: form.site_footer_prefix,
      site_footer_quote: form.site_footer_quote,
      icp: form.icp,
      site_started_at: form.site_started_at,
      comments_enabled: form.comments_enabled ? '1' : '0',
      header_nav: JSON.stringify(form.header_nav),
    })
    ElMessage.success('站点设置已保存')
  } finally {
    saving.value = false
  }
}

function reset() {
  load().then(() => ElMessage.info('已还原为上次保存的设置'))
}

onMounted(load)
</script>

<template>
  <div class="site-settings">
    <PageHeader title="站点设置" desc="站点基本信息、头部导航、SEO 描述与评论开关（对读者端即时生效）">
      <template #actions>
        <el-button :disabled="saving || !loaded" @click="reset">还原</el-button>
        <el-button type="primary" :loading="saving" :disabled="!loaded" @click="save">
          <el-icon><Check /></el-icon>&nbsp;保存设置
        </el-button>
      </template>
    </PageHeader>

    <div v-loading="loading" class="settings-body">
      <!-- 站点信息 -->
      <section class="set-panel glass-panel">
        <h3 class="set-title"><el-icon><Monitor /></el-icon> 站点信息</h3>

        <label class="field">
          <span class="field-label">站点标题</span>
          <el-input v-model="form.site_title" maxlength="80" show-word-limit placeholder="站点名称" />
          <span class="field-hint">显示在浏览器标题栏与 SEO 标题中</span>
        </label>

        <label class="field">
          <span class="field-label">副标题 / 一句话简介</span>
          <el-input v-model="form.site_tagline" maxlength="120" show-word-limit placeholder="例如：AI 工程与安全研究" />
          <span class="field-hint">显示在站点描述与首页</span>
        </label>
      </section>

      <!-- 页脚内容：独立于「备案与运行时间」，修改页脚文字不会影响备案号 -->
      <section class="set-panel glass-panel">
        <h3 class="set-title"><el-icon><Postcard /></el-icon> 页脚内容</h3>
        <p class="field-hint nav-hint">以下三项只控制读者端页脚的文字内容，保存时不会改动「备案号」与「建站日期」。</p>

        <label class="field">
          <span class="field-label">页脚版权前缀</span>
          <el-input
            v-model="form.site_footer_prefix"
            maxlength="120"
            show-word-limit
            placeholder="例如：© {year} 贾晓宸:// —"
          />
          <span class="field-hint">显示在页脚第一行开头，支持 {year} 占位符（自动替换为当前年份）；留空使用默认前缀</span>
        </label>

        <label class="field">
          <span class="field-label">页脚主文案</span>
          <el-input
            v-model="form.site_footer"
            maxlength="120"
            show-word-limit
            placeholder="例如：用 ♥ 和过量的咖啡因构建于夜之城"
          />
          <span class="field-hint">接在版权前缀之后显示；其中的 ♥ 或 💗 会渲染为粉色爱心，留空使用默认文案</span>
        </label>

        <label class="field">
          <span class="field-label">页脚箴言</span>
          <el-input
            v-model="form.site_footer_quote"
            maxlength="160"
            show-word-limit
            placeholder="例如：未来已来，只是分布不均。"
          />
          <span class="field-hint">显示在页脚第二行（自动加「」）；留空使用默认箴言</span>
        </label>
      </section>

      <!-- 头部导航 -->
      <section class="set-panel glass-panel">
        <h3 class="set-title"><el-icon><Menu /></el-icon> 头部导航</h3>
        <p class="field-hint nav-hint">配置读者端顶部导航的显示标签与跳转地址。支持站内路径（如 /posts、/#about）及 HTTP(S) 外链，顺序即显示顺序。</p>
        <div class="nav-items">
          <div v-for="(item, i) in form.header_nav" :key="i" class="nav-item">
            <span class="nav-index mono">NAV / {{ String(i + 1).padStart(2, '0') }}</span>
            <label class="field">
              <span class="field-label">显示标签</span>
              <el-input v-model="item.label" maxlength="32" placeholder="例如：文章" />
            </label>
            <label class="field">
              <span class="field-label">跳转地址</span>
              <el-input v-model="item.href" maxlength="300" placeholder="例如：/posts 或 https://example.com" />
            </label>
            <div class="nav-actions">
              <el-button text :disabled="i === 0" @click="moveHeaderNav(i, -1)">上移</el-button>
              <el-button text :disabled="i === form.header_nav.length - 1" @click="moveHeaderNav(i, 1)">下移</el-button>
              <el-button text type="danger" @click="removeHeaderNav(i)">删除</el-button>
            </div>
          </div>
        </div>
        <el-button class="add-nav-btn" plain :disabled="form.header_nav.length >= 10" @click="addHeaderNav">
          <el-icon><Plus /></el-icon>&nbsp;添加导航项
        </el-button>
      </section>

      <!-- 备案与运行时间 -->
      <section class="set-panel glass-panel">
        <h3 class="set-title"><el-icon><Stamp /></el-icon> 备案与运行时间</h3>

        <label class="field">
          <span class="field-label">备案号</span>
          <el-input v-model="form.icp" maxlength="64" show-word-limit placeholder="例如：京ICP备XXXXXXXX号-1（可选）" />
          <span class="field-hint">填写后显示在读者端页脚；留空则不显示</span>
        </label>

        <label class="field">
          <span class="field-label">建站日期</span>
          <el-date-picker
            v-model="form.site_started_at"
            type="date"
            value-format="YYYY-MM-DD"
            format="YYYY-MM-DD"
            placeholder="选择建站日期"
            style="width: 100%"
          />
          <span class="field-hint">默认取系统首次运行日期（自动记录），可手动修改；页脚据此展示「本站已运行 X 年 X 天」，留空则不显示</span>
        </label>
      </section>

      <!-- SEO -->
      <section class="set-panel glass-panel">
        <h3 class="set-title"><el-icon><Search /></el-icon> SEO 描述</h3>
        <label class="field">
          <span class="field-label">站点描述</span>
          <el-input
            v-model="form.site_description"
            type="textarea"
            :rows="4"
            maxlength="300"
            show-word-limit
            placeholder="一句话说明站点内容，会被搜索引擎摘要采用"
          />
        </label>
      </section>

      <!-- 评论 -->
      <section class="set-panel glass-panel">
        <h3 class="set-title"><el-icon><ChatDotRound /></el-icon> 评论设置</h3>
        <div class="switch-row">
          <div class="switch-text">
            <span class="field-label">开放评论</span>
            <span class="field-hint">关闭后读者端隐藏评论表单并拒绝新评论，已有评论仍会展示</span>
          </div>
          <el-switch
            v-model="form.comments_enabled"
            inline-prompt
            active-text="开"
            inactive-text="关"
            style="--el-switch-on-color: var(--accent); --el-switch-off-color: var(--border-strong)"
          />
        </div>
      </section>
    </div>
  </div>
</template>

<style scoped>
.site-settings {
  max-width: 860px;
  margin: 0 auto;
}

.settings-body {
  display: flex;
  flex-direction: column;
  gap: var(--admin-gap);
}

.set-panel {
  padding: 20px 22px;
}

.set-title {
  display: flex;
  align-items: center;
  gap: 8px;
  margin: 0 0 18px;
  font-size: 14.5px;
  font-weight: 650;
  color: var(--fg);
  letter-spacing: 0.02em;
}

.set-title .el-icon {
  color: var(--accent);
  font-size: 17px;
}

.field {
  display: block;
  margin-bottom: 16px;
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

.nav-hint {
  margin: -8px 0 16px;
}

.nav-items {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.nav-item {
  display: grid;
  grid-template-columns: 90px minmax(0, 0.8fr) minmax(0, 1.2fr) auto;
  align-items: end;
  gap: 12px;
  padding: 12px;
  border: 1px solid var(--border);
  background: var(--ghost-bg);
}

.nav-index {
  align-self: center;
  color: var(--pink);
  font-size: 10px;
  letter-spacing: 0.1em;
}

.nav-item .field {
  min-width: 0;
  margin: 0;
}

.nav-actions {
  display: flex;
  align-items: center;
  gap: 0;
  white-space: nowrap;
}

.add-nav-btn {
  width: 100%;
  margin-top: 12px;
  border-style: dashed;
  border-color: var(--border-strong);
  background: transparent;
  color: var(--fg-dim);
}

.add-nav-btn:hover:not(:disabled) {
  color: var(--accent);
  border-color: var(--accent-a40);
  background: var(--accent-a08);
}

@media (max-width: 760px) {
  .nav-item {
    grid-template-columns: 1fr;
    gap: 8px;
  }

  .nav-index {
    align-self: auto;
  }

  .nav-actions {
    justify-content: flex-end;
  }
}

.switch-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
}

.switch-text {
  min-width: 0;
}

.switch-text .field-label {
  margin-bottom: 4px;
}

.switch-text .field-hint {
  margin-top: 0;
}
</style>