import { defineStore } from 'pinia'
import api from '../api'

export const useAuthStore = defineStore('auth', {
  state: () => ({
    token: localStorage.getItem('token') || '',
    username: localStorage.getItem('admin-username') || '',
  }),
  actions: {
    async login(username: string, password: string) {
      const res: any = await api.post('/api/v1/admin/login', { username, password })
      // 后端已统一使用 { data: { token, expires_in } } 包装
      const token = res?.data?.token
      if (!token) throw new Error('登录响应格式异常')
      this.token = token
      this.username = username
      localStorage.setItem('token', token)
      localStorage.setItem('admin-username', username)
    },
    logout() {
      this.token = ''
      this.username = ''
      localStorage.removeItem('token')
      localStorage.removeItem('admin-username')
      window.location.href = `${import.meta.env.BASE_URL}login`
    },
  },
})