<script setup lang="ts">
import { reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { useAuthStore } from '../stores/auth'
import { useTheme } from '../composables/useTheme'
import { siteUrl } from '../site'

const router = useRouter()
const auth = useAuthStore()
const { theme, toggle } = useTheme()
const form = reactive({ username: 'admin', password: '' })
const loading = ref(false)

async function submit() {
  if (!form.username.trim() || !form.password.trim()) {
    ElMessage.warning('请输入用户名和密码')
    return
  }
  loading.value = true
  try {
    await auth.login(form.username, form.password)
    router.push('/dashboard')
  } catch {
    // 错误提示由 axios 拦截器统一弹出
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="login-page">
    <!-- 背景：网格 + 光晕，与读者端全站背景同一套视觉 -->
    <div class="bg-grid" />
    <div class="bg-glow glow-a" />
    <div class="bg-glow glow-b" />

    <!-- 右上角主题切换：与读者端顶栏按钮完全一致 -->
    <button
      type="button"
      class="theme-toggle"
      :title="theme === 'dark' ? '切换到浅色主题' : '切换到深色主题'"
      :aria-label="theme === 'dark' ? '切换到浅色主题' : '切换到深色主题'"
      @click="toggle"
    >
      <svg v-if="theme === 'dark'" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round">
        <circle cx="12" cy="12" r="4.2" />
        <path d="M12 2.6v2.2M12 19.2v2.2M2.6 12h2.2M19.2 12h2.2M5.4 5.4l1.6 1.6M17 17l1.6 1.6M18.6 5.4L17 7M7 17l-1.6 1.6" />
      </svg>
      <svg v-else viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
        <path d="M20.5 14.2A8.6 8.6 0 1 1 9.8 3.5a7 7 0 0 0 10.7 10.7Z" />
      </svg>
    </button>

    <div class="login-card glass-panel">
      <div class="card-head">
        <p class="sys-label"><i class="pulse" /> SYSTEM ONLINE · ADMIN_CONSOLE</p>
        <h1>贾晓宸<span class="brand-dot">.</span></h1>
        <p class="sub">博客管理后台</p>
      </div>

      <el-form class="form" @submit.prevent="submit">
        <el-form-item>
          <el-input
            v-model="form.username"
            placeholder="用户名"
            size="large"
            clearable
          >
            <template #prefix><el-icon><User /></el-icon></template>
          </el-input>
        </el-form-item>
        <el-form-item>
          <el-input
            v-model="form.password"
            type="password"
            placeholder="密码"
            size="large"
            show-password
            @keyup.enter="submit"
          >
            <template #prefix><el-icon><Lock /></el-icon></template>
          </el-input>
        </el-form-item>

        <el-button
          type="primary"
          size="large"
          class="submit-btn"
          :loading="loading"
          @click="submit"
        >
          {{ loading ? '登录中…' : '登 录' }}
        </el-button>
      </el-form>

      <div class="card-foot">
        <a :href="siteUrl" target="_blank" rel="noopener">
          <el-icon><Top /></el-icon> 返回站点首页
        </a>
      </div>
    </div>

    <p class="copyright">© {{ new Date().getFullYear() }} 贾晓宸 · Admin Console</p>
  </div>
</template>

<style scoped>
.login-page {
  position: relative;
  min-height: 100vh;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 24px;
  overflow: hidden;
  background: var(--bg);
  color: var(--fg);
}

/* 与读者端 AppBackground 同款网格底纹 */
.bg-grid {
  position: absolute;
  inset: 0;
  background-image:
    linear-gradient(var(--grid-line) 1px, transparent 1px),
    linear-gradient(90deg, var(--grid-line) 1px, transparent 1px);
  background-size: 56px 56px;
  mask-image: radial-gradient(ellipse 95% 85% at 50% 40%, #000 25%, transparent 78%);
  -webkit-mask-image: radial-gradient(ellipse 95% 85% at 50% 40%, #000 25%, transparent 78%);
}

/* 光晕 */
.bg-glow {
  position: absolute;
  border-radius: 50%;
  filter: blur(90px);
  opacity: 0.5;
  pointer-events: none;
}

.glow-a {
  width: 460px;
  height: 460px;
  top: -120px;
  right: -80px;
  background: radial-gradient(circle, var(--blob-a), transparent 70%);
}

.glow-b {
  width: 420px;
  height: 420px;
  bottom: -140px;
  left: -100px;
  background: radial-gradient(circle, var(--blob-b), transparent 70%);
}

/* 主题切换：读者端同款圆形幽灵按钮 */
.theme-toggle {
  position: absolute;
  top: 22px;
  right: 26px;
  z-index: 3;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 34px;
  height: 34px;
  padding: 0;
  border: 1px solid var(--ghost-border);
  border-radius: 50%;
  background: var(--ghost-bg);
  color: var(--fg-dim);
  cursor: pointer;
  transition: color 0.25s, border-color 0.25s, transform 0.35s, background 0.25s;
}

.theme-toggle:hover {
  color: var(--accent);
  border-color: var(--accent);
  transform: rotate(-18deg);
}

.theme-toggle svg {
  width: 17px;
  height: 17px;
  display: block;
}

.login-card {
  position: relative;
  z-index: 2;
  width: 100%;
  max-width: 384px;
  padding: 40px 34px 30px;
}

.card-head {
  text-align: center;
  margin-bottom: 28px;
}

/* 系统状态标签：与首页 eyebrow 一致的等宽字母 + 呼吸点 */
.sys-label {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  margin: 0 0 14px;
  font-family: var(--mono);
  font-size: 10.5px;
  letter-spacing: 0.2em;
  color: var(--muted);
}

.pulse {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: var(--accent);
  box-shadow: 0 0 0 0 var(--accent-a55);
  animation: pulse 2.1s ease-out infinite;
}

@keyframes pulse {
  0% { box-shadow: 0 0 0 0 var(--accent-a55); }
  70% { box-shadow: 0 0 0 7px transparent; }
  100% { box-shadow: 0 0 0 0 transparent; }
}

.card-head h1 {
  margin: 0;
  font-size: 28px;
  font-weight: 800;
  letter-spacing: -0.02em;
  color: var(--fg-strong);
}

.brand-dot {
  color: var(--accent);
}

.card-head .sub {
  margin: 6px 0 0;
  font-size: 13px;
  letter-spacing: 0.08em;
  color: var(--muted);
}

.form :deep(.el-form-item) {
  margin-bottom: 18px;
}

.form :deep(.el-input__wrapper) {
  height: 46px;
}

/* 胶囊主按钮：与读者端 .btn.solid 一致 */
.submit-btn {
  width: 100%;
  height: 46px;
  border-radius: 999px;
  font-size: 15px;
  letter-spacing: 0.24em;
  margin-top: 4px;
  box-shadow: 0 10px 30px -10px var(--accent-a70);
}

.card-foot {
  margin-top: 22px;
  text-align: center;
}

.card-foot a {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 13px;
  color: var(--muted);
  transition: color 0.2s;
}

.card-foot a:hover {
  color: var(--aqua);
}

.copyright {
  position: relative;
  z-index: 2;
  margin: 26px 0 0;
  font-size: 12px;
  color: var(--faint);
  letter-spacing: 0.04em;
}
</style>