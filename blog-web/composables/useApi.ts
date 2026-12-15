export function useApi() {
  const cfg = useRuntimeConfig()
  // 服务端用容器内地址；浏览器端用同源相对路径，部署地址不会出现在页面里
  const baseURL = import.meta.server ? cfg.apiBase : ''
  return $fetch.create({ baseURL })
}
