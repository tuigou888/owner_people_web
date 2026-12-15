import { defineStore } from 'pinia'
import api from '../api'

export const useAuthStore = defineStore('auth', {
  state: () => ({ token: localStorage.getItem('token') || '' }),
  actions: {
    async login(username: string, password: string) {
      const res: any = await api.post('/api/v1/admin/login', { username, password })
      this.token = res.token
      localStorage.setItem('token', res.token)
    },
    logout() {
      this.token = ''
      localStorage.removeItem('token')
      window.location.href = `${import.meta.env.BASE_URL}login`
    },
  },
})
