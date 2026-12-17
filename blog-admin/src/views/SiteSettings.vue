<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'
import api from '../api'
import PageHeader from '../components/PageHeader.vue'

const loading = ref(false)
const saving = ref(false)
const loaded = ref(false)

const form = reactive({
  site_title: '',
  site_tagline: '',
  site_description: '',
  site_footer: '',
  icp: '',
  site_started_at: '',
  comments_enabled: true,
})

async function load() {
  loading.value = true
  try {
    const res: any = await api.get('/api/v1/admin/settings')
    const d = res.data ?? {}
    form.site_title = d.site_title ?? ''
    form.site_tagline = d.site_tagline ?? ''
    form.site_description = d.site_description ?? ''
    form.site_footer = d.site_footer ?? ''
    form.icp = d.icp ?? ''
    form.site_started_at = d.site_started_at ?? ''
    form.comments_enabled = d.comments_enabled !== '0'
    loaded.value = true
  } finally {
    loading.value = false
  }
}

async function save() {
  saving.value = true
  try {
    await api.put('/api/v1/admin/settings', {
      site_title: form.site_title,
      site_tagline: form.site_tagline,
      site_description: form.site_description,
      site_footer: form.site_footer,
      icp: form.icp,
      site_started_at: form.site_started_at,
      comments_enabled: form.comments_enabled ? '1' : '0',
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
    <PageHeader title="站点设置" desc="站点基本信息、SEO 描述与评论开关（对读者端即时生效）">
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

        <label class="field">
          <span class="field-label">页脚文案</span>
          <el-input v-model="form.site_footer" maxlength="120" show-word-limit placeholder="版权与技术支持信息" />
          <span class="field-hint">显示在读者端页面底部</span>
        </label>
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