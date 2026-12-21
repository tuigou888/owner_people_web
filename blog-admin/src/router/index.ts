import { createRouter, createWebHistory } from 'vue-router'

const router = createRouter({
  // 路由前缀跟随构建时的 base（部署在 /admin/ 子路径时自动生效）
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    { path: '/', redirect: '/dashboard' },
    { path: '/login', component: () => import('../views/Login.vue'), meta: { public: true } },
    {
      path: '/',
      component: () => import('../layouts/AdminLayout.vue'),
      children: [
        { path: 'dashboard', component: () => import('../views/Dashboard.vue'), meta: { title: '数据看板', icon: 'Odometer' } },
        { path: 'posts', component: () => import('../views/PostList.vue'), meta: { title: '文章管理', icon: 'Document' } },
        { path: 'posts/new', component: () => import('../views/PostEdit.vue'), meta: { title: '写文章', activeMenu: '/posts' } },
        { path: 'posts/:id/edit', component: () => import('../views/PostEdit.vue'), meta: { title: '编辑文章', activeMenu: '/posts' } },
        { path: 'capabilities', component: () => import('../views/CapabilityConfig.vue'), meta: { title: '能力线', icon: 'TrendCharts' } },
        { path: 'projects', component: () => import('../views/ProjectConfig.vue'), meta: { title: '在做的系统', icon: 'Grid' } },
        { path: 'home-content', redirect: '/capabilities' },
        { path: 'tags', component: () => import('../views/TagList.vue'), meta: { title: '标签管理', icon: 'PriceTag' } },
        { path: 'comments', component: () => import('../views/CommentList.vue'), meta: { title: '评论管理', icon: 'ChatDotRound' } },
        { path: 'media', component: () => import('../views/MediaLibrary.vue'), meta: { title: '媒体库', icon: 'Picture' } },
        { path: 'trash', component: () => import('../views/TrashList.vue'), meta: { title: '回收站', icon: 'Delete' } },
        { path: 'settings', component: () => import('../views/SiteSettings.vue'), meta: { title: '站点设置', icon: 'Setting' } },
        // 未知路径兜底：在管理端布局内展示 404，而不是白屏
        { path: ':pathMatch(.*)*', component: () => import('../views/NotFound.vue'), meta: { title: '页面不存在' } },
      ],
    },
  ],
})

// 未登录一律先去登录页
router.beforeEach((to) => {
  const token = localStorage.getItem('token')
  if (!to.meta.public && !token) return '/login'
  if (to.path === '/login' && token) return '/dashboard'
})

export default router