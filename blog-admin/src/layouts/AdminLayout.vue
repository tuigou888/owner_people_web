<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth'

const route = useRoute()
const router = useRouter()
const auth = useAuthStore()

// 侧边栏折叠状态持久化，刷新后保持
const collapsed = ref(localStorage.getItem('admin-sidebar-collapsed') === '1')
function toggleSidebar() {
  collapsed.value = !collapsed.value
  localStorage.setItem('admin-sidebar-collapsed', collapsed.value ? '1' : '0')
}

// 主导航：icon 名称对应全局注册的 Element Plus 图标组件
const nav = [
  { path: '/dashboard', label: '数据看板', icon: 'Odometer' },
  { path: '/posts', label: '文章管理', icon: 'Document' },
  { path: '/comments', label: '评论管理', icon: 'ChatDotRound' },
]

// 当前高亮的菜单：编辑页通过 activeMenu 归到「文章管理」
const activePath = computed(() => (route.meta.activeMenu as string) || route.path)

// 面包屑：首页 / 当前页标题
const crumbs = computed(() => {
  const list: { label: string; to?: string }[] = [{ label: '首页', to: '/dashboard' }]
  if (route.meta.title && route.path !== '/dashboard') {
    list.push({ label: route.meta.title as string })
  }
  return list
})

function handleCommand(cmd: string) {
  if (cmd === 'logout') auth.logout()
  else if (cmd === 'site') window.open(siteUrl, '_blank')
}

// 读者端地址：管理端部署在 /admin/ 子路径时，读者端在同源根路径
const siteUrl = import.meta.env.VITE_SITE_URL || '/'
</script>

<template>
  <div class="admin-root" :class="{ 'is-collapsed': collapsed }">
    <!-- ===== 侧边栏 ===== -->
    <aside class="sidebar">
      <div class="sidebar-brand">
        <router-link to="/dashboard" class="brand-mark">
          <span class="brand-logo">JC</span>
          <span v-show="!collapsed" class="brand-text">
            <strong>贾晓宸</strong>
            <em>管理后台</em>
          </span>
        </router-link>
      </div>

      <nav class="sidebar-nav">
        <router-link
          v-for="item in nav"
          :key="item.path"
          :to="item.path"
          class="nav-item"
          :class="{ active: activePath === item.path }"
          :title="collapsed ? item.label : undefined"
        >
          <span class="nav-icon">
            <el-icon><component :is="item.icon" /></el-icon>
          </span>
          <span v-show="!collapsed" class="nav-label">{{ item.label }}</span>
          <span v-if="activePath === item.path" class="nav-glow" />
        </router-link>
      </nav>

      <div class="sidebar-foot">
        <router-link to="/posts/new" class="new-post-btn" :class="{ 'is-icon': collapsed }">
          <el-icon><EditPen /></el-icon>
          <span v-show="!collapsed">写文章</span>
        </router-link>
        <a
          v-show="!collapsed"
          class="site-link"
          :href="siteUrl"
          target="_blank"
          rel="noopener"
        >
          <el-icon><Top /></el-icon>
          查看站点
        </a>
      </div>
    </aside>

    <!-- ===== 主区域 ===== -->
    <div class="admin-main">
      <header class="topbar">
        <div class="topbar-left">
          <button class="collapse-btn" :title="collapsed ? '展开侧栏' : '收起侧栏'" @click="toggleSidebar">
            <el-icon><Expand v-if="collapsed" /><Fold v-else /></el-icon>
          </button>
          <el-breadcrumb separator="/" class="crumbs">
            <el-breadcrumb-item v-for="(c, i) in crumbs" :key="i" :to="c.to">
              {{ c.label }}
            </el-breadcrumb-item>
          </el-breadcrumb>
        </div>

        <div class="topbar-right">
          <el-dropdown trigger="click" @command="handleCommand">
            <div class="user-chip">
              <span class="avatar">J</span>
              <span class="user-name">{{ auth.username || 'admin' }}</span>
              <el-icon class="caret"><ArrowDown /></el-icon>
            </div>
            <template #dropdown>
              <el-dropdown-menu>
                <el-dropdown-item command="site">
                  <el-icon><Top /></el-icon> 查看站点
                </el-dropdown-item>
                <el-dropdown-item command="logout" divided>
                  <el-icon><SwitchButton /></el-icon> 退出登录
                </el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>
        </div>
      </header>

      <main class="content">
        <router-view />
      </main>
    </div>
  </div>
</template>

<style scoped>
.admin-root {
  display: flex;
  height: 100vh;
  overflow: hidden;
  background:
    radial-gradient(1100px 520px at 82% -10%, rgba(198, 242, 78, 0.07), transparent 60%),
    radial-gradient(900px 480px at -8% 108%, rgba(79, 240, 208, 0.06), transparent 55%),
    #05060a;
}

/* ---------- 侧边栏 ---------- */
.sidebar {
  flex: 0 0 var(--admin-sidebar-w);
  width: var(--admin-sidebar-w);
  display: flex;
  flex-direction: column;
  background: linear-gradient(180deg, #0a0c12, #07090e);
  border-right: 1px solid rgba(255, 255, 255, 0.07);
  transition: width 0.28s var(--admin-ease), flex-basis 0.28s var(--admin-ease);
  z-index: 20;
}

.is-collapsed .sidebar {
  flex-basis: var(--admin-sidebar-w-collapsed);
  width: var(--admin-sidebar-w-collapsed);
}

.sidebar-brand {
  height: var(--admin-header-h);
  display: flex;
  align-items: center;
  padding: 0 16px;
  border-bottom: 1px solid rgba(255, 255, 255, 0.06);
}

.brand-mark {
  display: flex;
  align-items: center;
  gap: 11px;
  color: inherit;
  overflow: hidden;
}

.brand-logo {
  flex: 0 0 34px;
  width: 34px;
  height: 34px;
  display: grid;
  place-items: center;
  border-radius: 10px;
  font-weight: 800;
  font-size: 14px;
  letter-spacing: 0.02em;
  color: #0a0d05;
  background: linear-gradient(135deg, #c6f24e, #4ff0d0);
  box-shadow: 0 6px 18px -6px rgba(198, 242, 78, 0.55);
}

.brand-text {
  display: flex;
  flex-direction: column;
  line-height: 1.15;
  white-space: nowrap;
}

.brand-text strong {
  font-size: 15px;
  color: #f4f6fa;
}

.brand-text em {
  font-style: normal;
  font-size: 11px;
  letter-spacing: 0.14em;
  color: #8b93a5;
}

.sidebar-nav {
  flex: 1;
  padding: 14px 12px;
  display: flex;
  flex-direction: column;
  gap: 4px;
  overflow-y: auto;
}

.nav-item {
  position: relative;
  display: flex;
  align-items: center;
  gap: 12px;
  height: 44px;
  padding: 0 12px;
  border-radius: 11px;
  color: #b9c0ce;
  font-size: 14px;
  font-weight: 500;
  white-space: nowrap;
  transition: all 0.2s var(--admin-ease);
}

.nav-item:hover {
  color: #eef1f6;
  background: rgba(255, 255, 255, 0.045);
}

.nav-item.active {
  color: #c6f24e;
  background: rgba(198, 242, 78, 0.1);
  font-weight: 600;
}

.nav-icon {
  flex: 0 0 20px;
  display: grid;
  place-items: center;
  font-size: 18px;
}

.nav-glow {
  position: absolute;
  left: -12px;
  top: 50%;
  transform: translateY(-50%);
  width: 3px;
  height: 20px;
  border-radius: 0 3px 3px 0;
  background: #c6f24e;
  box-shadow: 0 0 12px 1px rgba(198, 242, 78, 0.7);
}

/* 折叠时隐藏文字、图标居中 */
.is-collapsed .nav-item {
  justify-content: center;
  padding: 0;
}

.is-collapsed .nav-glow {
  left: -12px;
}

.sidebar-foot {
  padding: 14px 12px;
  border-top: 1px solid rgba(255, 255, 255, 0.06);
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.new-post-btn {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  height: 42px;
  border-radius: 11px;
  font-size: 14px;
  font-weight: 600;
  color: #0a0d05;
  background: linear-gradient(135deg, #c6f24e, #aee03f);
  box-shadow: 0 8px 22px -10px rgba(198, 242, 78, 0.7);
  transition: all 0.2s var(--admin-ease);
}

.new-post-btn:hover {
  color: #0a0d05;
  transform: translateY(-1px);
  box-shadow: 0 12px 26px -10px rgba(198, 242, 78, 0.85);
}

.new-post-btn.is-icon {
  width: 42px;
  margin: 0 auto;
  padding: 0;
}

.site-link {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 7px;
  height: 36px;
  border-radius: 10px;
  font-size: 13px;
  color: #8b93a5;
  border: 1px solid rgba(255, 255, 255, 0.09);
  transition: all 0.2s var(--admin-ease);
}

.site-link:hover {
  color: #4ff0d0;
  border-color: rgba(79, 240, 208, 0.4);
  background: rgba(79, 240, 208, 0.07);
}

/* ---------- 主区域 ---------- */
.admin-main {
  flex: 1;
  display: flex;
  flex-direction: column;
  min-width: 0;
}

.topbar {
  flex: 0 0 var(--admin-header-h);
  height: var(--admin-header-h);
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 22px;
  background: rgba(8, 10, 15, 0.72);
  backdrop-filter: blur(14px);
  border-bottom: 1px solid rgba(255, 255, 255, 0.07);
  z-index: 10;
}

.topbar-left {
  display: flex;
  align-items: center;
  gap: 14px;
}

.collapse-btn {
  display: grid;
  place-items: center;
  width: 34px;
  height: 34px;
  border: 1px solid rgba(255, 255, 255, 0.1);
  border-radius: 9px;
  background: rgba(255, 255, 255, 0.03);
  color: #b9c0ce;
  cursor: pointer;
  font-size: 17px;
  transition: all 0.2s var(--admin-ease);
}

.collapse-btn:hover {
  color: #c6f24e;
  border-color: rgba(198, 242, 78, 0.4);
  background: rgba(198, 242, 78, 0.08);
}

.crumbs {
  font-size: 13.5px;
}

.crumbs :deep(.el-breadcrumb__inner) {
  color: #8b93a5;
}

.crumbs :deep(.el-breadcrumb__item:last-child .el-breadcrumb__inner) {
  color: #eef1f6;
  font-weight: 600;
}

.user-chip {
  display: flex;
  align-items: center;
  gap: 9px;
  padding: 5px 10px 5px 6px;
  border-radius: 999px;
  border: 1px solid rgba(255, 255, 255, 0.1);
  background: rgba(255, 255, 255, 0.03);
  cursor: pointer;
  transition: all 0.2s var(--admin-ease);
  outline: none;
}

.user-chip:hover {
  border-color: rgba(198, 242, 78, 0.4);
  background: rgba(198, 242, 78, 0.07);
}

.avatar {
  width: 28px;
  height: 28px;
  display: grid;
  place-items: center;
  border-radius: 50%;
  font-size: 13px;
  font-weight: 700;
  color: #0a0d05;
  background: linear-gradient(135deg, #c6f24e, #4ff0d0);
}

.user-name {
  font-size: 13.5px;
  color: #eef1f6;
  font-weight: 500;
}

.caret {
  font-size: 12px;
  color: #8b93a5;
}

.content {
  flex: 1;
  overflow-y: auto;
  padding: 24px;
}

/* 窄屏：侧边栏默认收起为图标条 */
@media (max-width: 860px) {
  .sidebar {
    flex-basis: var(--admin-sidebar-w-collapsed);
    width: var(--admin-sidebar-w-collapsed);
  }

  .sidebar .brand-text,
  .sidebar .nav-label,
  .sidebar .site-link,
  .sidebar .new-post-btn span {
    display: none;
  }

  .sidebar .nav-item {
    justify-content: center;
    padding: 0;
  }

  .content {
    padding: 16px;
  }
}
</style>