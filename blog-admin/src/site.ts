/**
 * 读者端地址：管理端「查看站点」按钮的跳转目标。
 *
 * 取值顺序：
 * 1. VITE_SITE_URL —— 显式配置，管理端与读者端不同域时必填（如 admin.example.com 场景）
 * 2. 管理端部署在子路径（如 /admin/）时，读者端位于同源根路径
 * 3. 本地开发默认读者端跑在 3000 端口（见仓库根目录 dev.sh）
 */
export const siteUrl = resolveSiteUrl()

function resolveSiteUrl(): string {
  const explicit = (import.meta.env.VITE_SITE_URL as string | undefined)?.trim()
  if (explicit) return explicit

  // 与读者端共用域名：管理端挂 /admin/，读者端在根路径
  if (import.meta.env.BASE_URL !== '/') return '/'

  // 本地开发：管理端 5173、读者端 3000
  if (import.meta.env.DEV) return 'http://localhost:3000'

  // 兜底：同源根路径（独立域名部署时应配置 VITE_SITE_URL）
  return '/'
}
