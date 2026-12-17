<script setup lang="ts">
import { reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth'

const router = useRouter()
const auth = useAuthStore()
const form = reactive({ username: 'admin', password: '' })
const loading = ref(false)

async function submit() {
  if (!form.username || !form.password) return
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
    <!-- 背景：网格 + 光晕，呼应读者端赛博视觉 -->
    <div class="bg-grid" />
    <div class="bg-glow glow-a" />
    <div class="bg-glow glow-b" />

    <div class="login-card glass-panel">
      <div class="card-head">
        <span class="logo">JC</span>
        <h1>博客管理后台</h1>
        <p>贾晓宸 · 内容控制台</p>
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
        <a href="/" target="_blank" rel="noopener">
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
  background: #05060a;
}

/* 网格背景 */
.bg-grid {
  position: absolute;
  inset: 0;
  background-image:
    linear-gradient(rgba(255, 255, 255, 0.045) 1px, transparent 1px),
    linear-gradient(90deg, rgba(255, 255, 255, 0.045) 1px, transparent 1px);
  background-size: 46px 46px;
  mask-image: radial-gradient(circle at 50% 42%, #000 0%, transparent 72%);
  -webkit-mask-image: radial-gradient(circle at 50% 42%, #000 0%, transparent 72%);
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
  background: radial-gradient(circle, rgba(198, 242, 78, 0.4), transparent 70%);
}

.glow-b {
  width: 420px;
  height: 420px;
  bottom: -140px;
  left: -100px;
  background: radial-gradient(circle, rgba(79, 240, 208, 0.34), transparent 70%);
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
  margin-bottom: 30px;
}

.logo {
  display: inline-grid;
  place-items: center;
  width: 56px;
  height: 56px;
  border-radius: 16px;
  font-size: 20px;
  font-weight: 800;
  color: #0a0d05;
  background: linear-gradient(135deg, #c6f24e, #4ff0d0);
  box-shadow: 0 12px 30px -10px rgba(198, 242, 78, 0.6);
  margin-bottom: 16px;
}

.card-head h1 {
  margin: 0;
  font-size: 21px;
  font-weight: 700;
  color: #f4f6fa;
  letter-spacing: 0.01em;
}

.card-head p {
  margin: 7px 0 0;
  font-size: 12.5px;
  letter-spacing: 0.16em;
  color: #8b93a5;
}

.form :deep(.el-form-item) {
  margin-bottom: 18px;
}

.form :deep(.el-input__wrapper) {
  height: 46px;
}

.submit-btn {
  width: 100%;
  height: 46px;
  font-size: 15px;
  letter-spacing: 0.24em;
  margin-top: 4px;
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
  color: #8b93a5;
  transition: color 0.2s;
}

.card-foot a:hover {
  color: #4ff0d0;
}

.copyright {
  position: relative;
  z-index: 2;
  margin: 26px 0 0;
  font-size: 12px;
  color: #565d6d;
  letter-spacing: 0.04em;
}
</style>