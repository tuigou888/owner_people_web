import { createRouter, createWebHistory } from 'vue-router'

const router = createRouter({
  history: createWebHistory(),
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
