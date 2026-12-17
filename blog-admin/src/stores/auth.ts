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
      this.token = res.token
      this.username = username
      localStorage.setItem('token', res.token)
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