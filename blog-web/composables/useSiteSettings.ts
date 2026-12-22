export interface SiteSettings {
  site_title: string
  site_tagline: string
  site_description: string
  site_footer: string
  site_footer_prefix?: string
  site_footer_quote?: string
  comments_enabled: string
  icp?: string
  site_started_at?: string
  // 首页「能力线」「在做的系统」板块（JSON 字符串）
  skills_title?: string
  skills_desc?: string
  capabilities?: string
  projects_title?: string
  projects_desc?: string
  projects?: string
  header_nav?: string
}

/**
 * 站点设置：来自管理端「站点设置」页，通过 /api/v1/site/settings 公开读取。
 * 使用固定 key 的 useAsyncData，SSR 期间请求一次后随 payload 复用。
 */
export function useSiteSettings() {
  const api = useApi()
  const { data } = useAsyncData(
    'site-settings',
    () => api<{ data: SiteSettings }>('/api/v1/site/settings'),
    { default: () => null },
  )
  const settings = computed<SiteSettings | null>(() => data.value?.data ?? null)
  const commentsEnabled = computed(() => settings.value?.comments_enabled !== '0')
  return { settings, commentsEnabled }
}