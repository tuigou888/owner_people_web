<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRoute } from 'vue-router'
import { useAuthStore } from '../stores/auth'
import { useTheme } from '../composables/useTheme'
import { siteUrl } from '../site'

const route = useRoute()
const auth = useAuthStore()
const { theme, toggle } = useTheme()

// 侧边栏折叠状态持久化，刷新后保持
const collapsed = ref(localStorage.getItem('admin-sidebar-collapsed') === '1')
function toggleSidebar() {
  collapsed.value = !collapsed.value
  localStorage.setItem('admin-sidebar-collapsed', collapsed.value ? '1' : '0')
}

// 主导航：icon 名称对应全局注册的 Element Plus 图标组件
const nav = [
  { path: '/dashboard', label: '数据看板', icon: 'Odometer', no: '01' },
  { path: '/posts', label: '文章管理', icon: 'Document', no: '02' },
  { path: '/capabilities', label: '能力线', icon: 'TrendCharts', no: '03' },
  { path: '/projects', label: '在做的系统', icon: 'Grid', no: '04' },
  { path: '/tags', label: '标签管理', icon: 'PriceTag', no: '05' },
  { path: '/comments', label: '评论管理', icon: 'ChatDotRound', no: '06' },
  { path: '/media', label: '媒体库', icon: 'Picture', no: '07' },
  { path: '/trash', label: '回收站', icon: 'Delete', no: '08' },
  { path: '/settings', label: '站点设置', icon: 'Setting', no: '09' },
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
</script>

<template>
  <div class="admin-root" :class="{ 'is-collapsed': collapsed }">
    <!-- 网格氛围层：与读者端 AppBackground 的静态底纹保持一致 -->
    <div class="bg-grid" aria-hidden="true" />

    <!-- ===== 侧边栏 ===== -->
    <aside class="sidebar">
      <div class="sidebar-brand">
        <router-link to="/dashboard" class="brand-mark">
          <span class="brand-word">
            <template v-if="!collapsed">
              贾晓宸<span class="brand-dot">.</span>
            </template>
            <template v-else>贾<span class="brand-dot">.</span></template>
          </span>
          <span v-show="!collapsed" class="brand-sub">ADMIN_CONSOLE</span>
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
          <span class="nav-no" v-show="!collapsed">{{ item.no }}</span>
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
          <button class="icon-btn" :title="collapsed ? '展开侧栏' : '收起侧栏'" @click="toggleSidebar">
            <el-icon><Expand v-if="collapsed" /><Fold v-else /></el-icon>
          </button>
          <el-breadcrumb separator="/" class="crumbs">
            <el-breadcrumb-item v-for="(c, i) in crumbs" :key="i" :to="c.to">
              {{ c.label }}
            </el-breadcrumb-item>
          </el-breadcrumb>
        </div>

        <div class="topbar-right">
          <button
            class="icon-btn theme-toggle"
            :title="theme === 'dark' ? '切换到浅色主题' : '切换到深色主题'"
            :aria-label="theme === 'dark' ? '切换到浅色主题' : '切换到深色主题'"
            @click="toggle"
          >
            <!-- 与读者端一致的日/月图标 -->
            <svg v-if="theme === 'dark'" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round">
              <circle cx="12" cy="12" r="4.2" />
              <path d="M12 2.6v2.2M12 19.2v2.2M2.6 12h2.2M19.2 12h2.2M5.4 5.4l1.6 1.6M17 17l1.6 1.6M18.6 5.4L17 7M7 17l-1.6 1.6" />
            </svg>
            <svg v-else viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
              <path d="M20.5 14.2A8.6 8.6 0 1 1 9.8 3.5a7 7 0 0 0 10.7 10.7Z" />
            </svg>
          </button>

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
  position: relative;
  display: flex;
  height: 100vh;
  overflow: hidden;
  background: var(--bg);
  color: var(--fg);
}

/* 与读者端同款全屏细网格，径向渐隐 */
.bg-grid {
  position: absolute;
  inset: 0;
  pointer-events: none;
  z-index: 0;
  background-image:
    linear-gradient(var(--grid-line) 1px, transparent 1px),
    linear-gradient(90deg, var(--grid-line) 1px, transparent 1px);
  background-size: 56px 56px;
  -webkit-mask-image: radial-gradient(ellipse 95% 85% at 50% 40%, #000 25%, transparent 78%);
  mask-image: radial-gradient(ellipse 95% 85% at 50% 40%, #000 25%, transparent 78%);
}

/* ---------- 侧边栏 ---------- */
.sidebar {
  position: relative;
  z-index: 20;
  flex: 0 0 var(--admin-sidebar-w);
  width: var(--admin-sidebar-w);
  display: flex;
  flex-direction: column;
  background: var(--bg-elev);
  border-right: 1px solid var(--border);
  transition: width 0.28s var(--admin-ease), flex-basis 0.28s var(--admin-ease),
    background-color 0.3s, border-color 0.3s;
}

.is-collapsed .sidebar {
  flex-basis: var(--admin-sidebar-w-collapsed);
  width: var(--admin-sidebar-w-collapsed);
}

.sidebar-brand {
  height: var(--admin-header-h);
  display: flex;
  align-items: center;
  padding: 0 18px;
  border-bottom: 1px solid var(--border);
}

.brand-mark {
  display: flex;
  align-items: baseline;
  gap: 9px;
  color: var(--fg);
  overflow: hidden;
  white-space: nowrap;
}

.brand-mark:hover {
  color: var(--fg);
}

.brand-word {
  font-weight: 700;
  font-size: 17px;
  letter-spacing: -0.01em;
}

/* 与读者端字标一致的小圆点 */
.brand-dot {
  color: var(--accent);
}

.brand-sub {
  font-family: var(--mono);
  font-size: 9.5px;
  letter-spacing: 0.18em;
  color: var(--faint);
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
  gap: 10px;
  height: 44px;
  padding: 0 12px;
  border-radius: 0;
  color: var(--fg-dim);
  font-size: 14px;
  font-weight: 500;
  white-space: nowrap;
  transition: all 0.2s var(--admin-ease);
}

.nav-item:hover {
  color: var(--fg);
  background: var(--chip-bg);
  text-decoration: none;
}

.nav-item.active {
  color: var(--accent);
  background: var(--accent-soft);
  font-weight: 600;
}

/* 菜单编号：等宽粉色，与读者端 sec-label 一致 */
.nav-no {
  font-family: var(--mono);
  font-size: 10px;
  letter-spacing: 0.08em;
  color: var(--pink);
  opacity: 0.85;
}

.nav-item.active .nav-no {
  opacity: 1;
}

.nav-icon {
  flex: 0 0 20px;
  display: grid;
  place-items: center;
  font-size: 17px;
}

.nav-glow {
  position: absolute;
  left: -12px;
  top: 50%;
  transform: translateY(-50%);
  width: 2px;
  height: 22px;
  border-radius: 0;
  background: var(--accent);
  box-shadow: 0 0 12px 1px var(--accent-a60);
}

/* 折叠时隐藏文字、图标居中 */
.is-collapsed .nav-item {
  justify-content: center;
  padding: 0;
}

.sidebar-foot {
  padding: 14px 12px;
  border-top: 1px solid var(--border);
  display: flex;
  flex-direction: column;
  gap: 10px;
}

/* 主按钮：读者端同款胶囊 + 发光 */
.new-post-btn {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  height: 42px;
  border-radius: 999px;
  font-size: 14px;
  font-weight: 600;
  color: var(--accent-ink);
  background: var(--accent);
  box-shadow: 0 10px 26px -10px var(--accent-a70);
  transition: all 0.22s var(--admin-ease);
}

.new-post-btn:hover {
  color: var(--accent-ink);
  transform: translateY(-1px);
  box-shadow: 0 14px 32px -10px var(--accent-a95);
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
  border-radius: 999px;
  font-size: 13px;
  color: var(--fg-dim);
  border: 1px solid var(--ghost-border);
  background: var(--ghost-bg);
  transition: all 0.2s var(--admin-ease);
}

.site-link:hover {
  color: var(--accent);
  border-color: var(--accent-a60);
  background: var(--accent-a08);
  text-decoration: none;
}

/* ---------- 主区域 ---------- */
.admin-main {
  position: relative;
  z-index: 1;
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
  background: var(--header-bg);
  backdrop-filter: blur(14px);
  border-bottom: 1px solid var(--border);
  transition: background-color 0.3s, border-color 0.3s;
  z-index: 10;
}

.topbar-left {
  display: flex;
  align-items: center;
  gap: 14px;
}

.topbar-right {
  display: flex;
  align-items: center;
  gap: 10px;
}

.icon-btn {
  display: grid;
  place-items: center;
  width: 34px;
  height: 34px;
  border: 1px solid var(--ghost-border);
  border-radius: 50%;
  background: var(--ghost-bg);
  color: var(--fg-dim);
  cursor: pointer;
  font-size: 16px;
  transition: all 0.22s var(--admin-ease);
}

.icon-btn:hover {
  color: var(--accent);
  border-color: var(--accent);
  background: var(--accent-a08);
}

.theme-toggle svg {
  width: 17px;
  height: 17px;
  display: block;
}

.crumbs {
  font-size: 13.5px;
}

.crumbs :deep(.el-breadcrumb__inner) {
  color: var(--muted);
}

.crumbs :deep(.el-breadcrumb__inner:hover) {
  color: var(--accent);
}

.crumbs :deep(.el-breadcrumb__separator) {
  color: var(--faint);
}

.crumbs :deep(.el-breadcrumb__item:last-child .el-breadcrumb__inner) {
  color: var(--fg);
  font-weight: 600;
}

.user-chip {
  display: flex;
  align-items: center;
  gap: 9px;
  padding: 4px 10px 4px 5px;
  border-radius: 999px;
  border: 1px solid var(--ghost-border);
  background: var(--ghost-bg);
  cursor: pointer;
  transition: all 0.22s var(--admin-ease);
  outline: none;
}

.user-chip:hover {
  border-color: var(--accent-a60);
  background: var(--accent-a08);
}

.avatar {
  width: 27px;
  height: 27px;
  display: grid;
  place-items: center;
  border-radius: 50%;
  font-size: 12px;
  font-weight: 700;
  color: var(--accent-ink);
  background: var(--accent);
}

.user-name {
  font-size: 13.5px;
  color: var(--fg);
  font-weight: 500;
}

.caret {
  font-size: 12px;
  color: var(--muted);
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

  .sidebar .brand-sub,
  .sidebar .nav-label,
  .sidebar .nav-no,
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