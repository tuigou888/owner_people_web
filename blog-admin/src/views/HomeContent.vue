<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'
import api from '../api'
import PageHeader from '../components/PageHeader.vue'

interface Capability {
  title: string
  desc: string
  tags: string[]
}

interface Project {
  name: string
  kicker: string
  desc: string
  tags: string[]
  span: 'wide' | 'narrow'
  github: string
}

const loading = ref(false)
const saving = ref(false)
const loaded = ref(false)

const form = reactive({
  skills_title: '',
  skills_desc: '',
  projects_title: '',
  projects_desc: '',
  capabilities: [] as Capability[],
  projects: [] as Project[],
})

// 标签候选：两表里已经用过的标签去重后作为下拉建议
const tagSuggestions = computed(() => {
  const set = new Set<string>()
  for (const c of form.capabilities) c.tags.forEach((t) => t && set.add(t))
  for (const p of form.projects) p.tags.forEach((t) => t && set.add(t))
  return [...set]
})

function parseArray<T>(raw: unknown, fallback: T[]): T[] {
  if (typeof raw !== 'string' || !raw) return fallback
  try {
    const v = JSON.parse(raw)
    return Array.isArray(v) ? (v as T[]) : fallback
  } catch {
    return fallback
  }
}

async function load() {
  loading.value = true
  try {
    const res: any = await api.get('/api/v1/admin/settings')
    const d = res.data ?? {}
    form.skills_title = d.skills_title ?? ''
    form.skills_desc = d.skills_desc ?? ''
    form.projects_title = d.projects_title ?? ''
    form.projects_desc = d.projects_desc ?? ''
    form.capabilities = parseArray<Capability>(d.capabilities, []).map((c) => ({
      title: c.title ?? '',
      desc: c.desc ?? '',
      tags: Array.isArray(c.tags) ? [...c.tags] : [],
    }))
    form.projects = parseArray<Project>(d.projects, []).map((p) => ({
      name: p.name ?? '',
      kicker: p.kicker ?? '',
      desc: p.desc ?? '',
      tags: Array.isArray(p.tags) ? [...p.tags] : [],
      span: p.span === 'wide' ? 'wide' : 'narrow',
      github: p.github ?? '',
    }))
    loaded.value = true
  } finally {
    loading.value = false
  }
}

/* ---------------- 能力线增删与排序 ---------------- */
function addCapability() {
  form.capabilities.push({ title: '', desc: '', tags: [] })
}

function removeCapability(i: number) {
  form.capabilities.splice(i, 1)
}

function moveCapability(i: number, dir: -1 | 1) {
  const j = i + dir
  if (j < 0 || j >= form.capabilities.length) return
  const [item] = form.capabilities.splice(i, 1)
  form.capabilities.splice(j, 0, item)
}

/* ---------------- 项目增删与排序 ---------------- */
function addProject() {
  form.projects.push({ name: '', kicker: '', desc: '', tags: [], span: 'narrow', github: '' })
}

function removeProject(i: number) {
  form.projects.splice(i, 1)
}

function moveProject(i: number, dir: -1 | 1) {
  const j = i + dir
  if (j < 0 || j >= form.projects.length) return
  const [item] = form.projects.splice(i, 1)
  form.projects.splice(j, 0, item)
}

function pad(i: number) {
  return String(i + 1).padStart(2, '0')
}

/* ---------------- 保存 ---------------- */
async function save() {
  for (let i = 0; i < form.capabilities.length; i++) {
    if (!form.capabilities[i].title.trim()) {
      ElMessage.warning(`第 ${i + 1} 条能力线标题不能为空`)
      return
    }
  }
  for (let i = 0; i < form.projects.length; i++) {
    if (!form.projects[i].name.trim()) {
      ElMessage.warning(`第 ${i + 1} 个系统名称不能为空`)
      return
    }
  }
  saving.value = true
  try {
    await api.put('/api/v1/admin/settings', {
      skills_title: form.skills_title,
      skills_desc: form.skills_desc,
      projects_title: form.projects_title,
      projects_desc: form.projects_desc,
      capabilities: JSON.stringify(form.capabilities),
      projects: JSON.stringify(form.projects),
    })
    ElMessage.success('首页内容已保存')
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
  <div class="home-content">
    <PageHeader title="首页内容" desc="配置首页「能力线」与「在做的系统」板块，保存后读者端即时生效">
      <template #actions>
        <el-button :disabled="saving || !loaded" @click="reset">还原</el-button>
        <el-button type="primary" :loading="saving" :disabled="!loaded" @click="save">
          <el-icon><Check /></el-icon>&nbsp;保存配置
        </el-button>
      </template>
    </PageHeader>

    <div v-loading="loading" class="settings-body">
      <!-- 能力线 -->
      <section class="set-panel glass-panel">
        <h3 class="set-title"><el-icon><TrendCharts /></el-icon> 能力线板块</h3>

        <div class="head-fields">
          <label class="field">
            <span class="field-label">板块标题</span>
            <el-input v-model="form.skills_title" maxlength="80" placeholder="例如：四条能力线" />
          </label>
          <label class="field">
            <span class="field-label">板块描述</span>
            <el-input v-model="form.skills_desc" maxlength="500" placeholder="显示在板块标题下方的一句话" />
          </label>
        </div>

        <div class="item-list">
          <div v-for="(item, i) in form.capabilities" :key="i" class="item-card">
            <div class="item-head">
              <span class="item-no mono">CAPABILITY / {{ pad(i) }}</span>
              <div class="item-actions">
                <button class="mini-btn" title="上移" :disabled="i === 0" @click="moveCapability(i, -1)">
                  <el-icon><ArrowUp /></el-icon>
                </button>
                <button
                  class="mini-btn"
                  title="下移"
                  :disabled="i === form.capabilities.length - 1"
                  @click="moveCapability(i, 1)"
                >
                  <el-icon><ArrowDown /></el-icon>
                </button>
                <button class="mini-btn danger" title="删除能力线" @click="removeCapability(i)">
                  <el-icon><Delete /></el-icon>
                </button>
              </div>
            </div>

            <div class="item-fields">
              <label class="field">
                <span class="field-label">标题</span>
                <el-input v-model="item.title" maxlength="60" placeholder="例如：AI 工程" />
              </label>
              <label class="field">
                <span class="field-label">标签</span>
                <el-select
                  v-model="item.tags"
                  multiple
                  filterable
                  allow-create
                  default-first-option
                  placeholder="输入后回车添加"
                  style="width: 100%"
                >
                  <el-option v-for="t in tagSuggestions" :key="t" :label="t" :value="t" />
                </el-select>
              </label>
            </div>

            <label class="field desc-field">
              <span class="field-label">描述</span>
              <el-input
                v-model="item.desc"
                type="textarea"
                :rows="2"
                maxlength="600"
                show-word-limit
                placeholder="这个方向在做什么、能交付什么"
              />
            </label>
          </div>
        </div>

        <el-button
          class="add-btn"
          plain
          :disabled="form.capabilities.length >= 12"
          @click="addCapability"
        >
          <el-icon><Plus /></el-icon>&nbsp;添加能力线
        </el-button>
      </section>

      <!-- 在做的系统 -->
      <section class="set-panel glass-panel">
        <h3 class="set-title"><el-icon><Grid /></el-icon> 在做的系统板块</h3>

        <div class="head-fields">
          <label class="field">
            <span class="field-label">板块标题</span>
            <el-input v-model="form.projects_title" maxlength="80" placeholder="例如：在做的系统" />
          </label>
          <label class="field">
            <span class="field-label">板块描述</span>
            <el-input v-model="form.projects_desc" maxlength="500" placeholder="显示在板块标题下方的一句话" />
          </label>
        </div>

        <div class="item-list">
          <div v-for="(item, i) in form.projects" :key="i" class="item-card">
            <div class="item-head">
              <span class="item-no mono">SYSTEM / {{ pad(i) }}</span>
              <div class="item-actions">
                <button class="mini-btn" title="上移" :disabled="i === 0" @click="moveProject(i, -1)">
                  <el-icon><ArrowUp /></el-icon>
                </button>
                <button
                  class="mini-btn"
                  title="下移"
                  :disabled="i === form.projects.length - 1"
                  @click="moveProject(i, 1)"
                >
                  <el-icon><ArrowDown /></el-icon>
                </button>
                <button class="mini-btn danger" title="删除系统" @click="removeProject(i)">
                  <el-icon><Delete /></el-icon>
                </button>
              </div>
            </div>

            <div class="item-fields">
              <label class="field">
                <span class="field-label">名称</span>
                <el-input v-model="item.name" maxlength="100" placeholder="例如：公考 AI 分析平台" />
              </label>
              <label class="field">
                <span class="field-label">卡片宽度</span>
                <el-select v-model="item.span" style="width: 100%">
                  <el-option label="宽卡片（占两列）" value="wide" />
                  <el-option label="窄卡片（占一列）" value="narrow" />
                </el-select>
              </label>
            </div>

            <label class="field">
              <span class="field-label">副标题（技术栈 / 关键词）</span>
              <el-input v-model="item.kicker" maxlength="160" placeholder="例如：Go · 数据采集 · 岗位匹配 · LLM 解读" />
            </label>

            <label class="field">
              <span class="field-label">GitHub 链接</span>
              <el-input
                v-model="item.github"
                clearable
                placeholder="https://github.com/yourname/repo（可选，填写后卡片可点击跳转）"
              />
            </label>

            <label class="field">
              <span class="field-label">标签</span>
              <el-select
                v-model="item.tags"
                multiple
                filterable
                allow-create
                default-first-option
                placeholder="输入后回车添加"
                style="width: 100%"
              >
                <el-option v-for="t in tagSuggestions" :key="t" :label="t" :value="t" />
              </el-select>
            </label>

            <label class="field desc-field">
              <span class="field-label">描述</span>
              <el-input
                v-model="item.desc"
                type="textarea"
                :rows="2"
                maxlength="600"
                show-word-limit
                placeholder="一句话介绍这个系统做了什么"
              />
            </label>
          </div>
        </div>

        <el-button class="add-btn" plain :disabled="form.projects.length >= 20" @click="addProject">
          <el-icon><Plus /></el-icon>&nbsp;添加系统
        </el-button>
      </section>
    </div>
  </div>
</template>

<style scoped>
.home-content {
  max-width: 900px;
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

.head-fields {
  display: grid;
  grid-template-columns: 1fr;
  gap: 0;
}

.field {
  display: block;
  margin-bottom: 14px;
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

/* 条目卡片 */
.item-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
  margin-top: 6px;
}

.item-card {
  padding: 14px 16px 16px;
  border: 1px solid var(--border);
  background: var(--ghost-bg);
}

.item-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 12px;
}

.item-no {
  font-size: 10.5px;
  letter-spacing: 0.14em;
  color: var(--pink);
}

.item-actions {
  display: inline-flex;
  gap: 6px;
}

.mini-btn {
  width: 28px;
  height: 28px;
  display: grid;
  place-items: center;
  border-radius: 0;
  border: 1px solid var(--border-strong);
  background: var(--ghost-bg);
  color: var(--fg-dim);
  cursor: pointer;
  font-size: 13px;
  transition: all 0.2s var(--admin-ease);
}

.mini-btn:hover:not(:disabled) {
  color: var(--accent);
  border-color: var(--accent-a40);
  background: var(--accent-a08);
}

.mini-btn.danger:hover:not(:disabled) {
  color: var(--danger);
  border-color: var(--danger);
  background: color-mix(in srgb, var(--danger) 12%, transparent);
}

.mini-btn:disabled {
  opacity: 0.35;
  cursor: not-allowed;
}

.item-fields {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 0 14px;
}

.desc-field {
  margin-bottom: 0;
}

.add-btn {
  width: 100%;
  margin-top: 14px;
  border-style: dashed;
  border-color: var(--border-strong);
  background: transparent;
  color: var(--fg-dim);
}

.add-btn:hover:not(:disabled) {
  color: var(--accent);
  border-color: var(--accent-a40);
  background: var(--accent-a08);
}

@media (max-width: 640px) {
  .item-fields {
    grid-template-columns: 1fr;
  }
}
</style>