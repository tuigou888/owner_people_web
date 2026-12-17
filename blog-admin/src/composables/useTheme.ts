import { ref } from 'vue'

/**
 * 管理端主题：与读者端共用 localStorage 的 blog-theme 键与 data-theme 属性，
 * 深浅主题各自使用 tokens.css 中同名变量（深色赛博朋克 / 浅色朱砂宣纸）。
 */
export type Theme = 'dark' | 'light'

const STORAGE_KEY = 'blog-theme'
const theme = ref<Theme>('dark')
let initialized = false

function apply(next: Theme) {
  theme.value = next
  const el = document.documentElement
  el.dataset.theme = next
  // Element Plus 暗色变量挂在 html.dark 上，切浅色时移除
  el.classList.toggle('dark', next === 'dark')
  try {
    localStorage.setItem(STORAGE_KEY, next)
  } catch {
    // 隐私模式下忽略
  }
}

export function useTheme() {
  if (!initialized) {
    initialized = true
    const stored = document.documentElement.dataset.theme
    theme.value = stored === 'light' ? 'light' : 'dark'
  }
  const toggle = () => apply(theme.value === 'dark' ? 'light' : 'dark')
  return { theme, toggle }
}