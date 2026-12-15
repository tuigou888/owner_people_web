export function useApi() {
  const cfg = useRuntimeConfig()
  // SSR 在服务端执行，用 NUXT_API_BASE；浏览器端用 NUXT_PUBLIC_API_BASE
  const baseURL = import.meta.server ? cfg.apiBase : cfg.public.apiBase
  return $fetch.create({ baseURL })
}
