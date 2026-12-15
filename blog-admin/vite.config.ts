import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

export default defineConfig({
  plugins: [vue()],
  // 部署到子路径（如 https://blog.example.com/admin/）时用 VITE_BASE=/admin/ 构建；
  // 本地开发与独立域名部署保持默认根路径
  base: process.env.VITE_BASE || '/',
  server: { port: 5173 },
})
