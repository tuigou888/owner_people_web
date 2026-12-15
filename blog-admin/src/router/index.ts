import { createRouter, createWebHistory } from 'vue-router'

const router = createRouter({
  // 路由前缀跟随构建时的 base（部署在 /admin/ 子路径时自动生效）
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    { path: '/', redirect: '/dashboard' },
    { path: '/login', component: () => import('../views/Login.vue') },
    { path: '/dashboard', component: () => import('../views/Dashboard.vue') },
    { path: '/posts', component: () => import('../views/PostList.vue') },
    { path: '/posts/new', component: () => import('../views/PostEdit.vue') },
    { path: '/posts/:id/edit', component: () => import('../views/PostEdit.vue') },
    { path: '/comments', component: () => import('../views/CommentList.vue') },
  ],
})

// 未登录一律先去登录页
router.beforeEach((to) => {
  const token = localStorage.getItem('token')
  if (to.path !== '/login' && !token) return '/login'
})

export default router
