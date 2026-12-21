import axios from 'axios'
import { ElMessage } from 'element-plus'

const api = axios.create({
  baseURL: import.meta.env.VITE_API_BASE || 'http://localhost:8080',
  timeout: 30000,
})

// 请求：自动带上 JWT
api.interceptors.request.use((cfg) => {
  const token = localStorage.getItem('token')
  if (token) cfg.headers.Authorization = `Bearer ${token}`
  return cfg
})

// 响应：直接返回 data；401 踢回登录页；其余错误统一弹提示
api.interceptors.response.use(
  (r) => r.data,
  (err) => {
    if (err.response?.status === 401) {
      localStorage.removeItem('token')
      // 已在登录页时不要整页刷新（会把刚弹出的错误提示一起销毁，导致登录失败无反馈）
      const onLogin = window.location.pathname.endsWith('/login')
      if (!onLogin) {
        window.location.href = `${import.meta.env.BASE_URL}login`
      }
    }
    ElMessage.error(err.response?.data?.error || err.message)
    return Promise.reject(err)
  },
)

export default api
