type Theme = 'dark' | 'light'

const STORAGE_KEY = 'blog-theme'

// 模块级共享状态：所有调用方拿到同一个 ref
const theme = ref<Theme>('dark')
let initialized = false

function apply(next: Theme) {
  theme.value = next
  if (import.meta.client) {
    document.documentElement.dataset.theme = next
    try {
      localStorage.setItem(STORAGE_KEY, next)
    } catch {
      // 隐私模式下 localStorage 不可写，忽略即可
    }
  }
}

export function useTheme() {
  // 首屏由 nuxt.config 的内联脚本提前写入 data-theme，此处直接读回，
  // 避免按钮图标先渲染成深色态再跳变
  if (import.meta.client && !initialized) {
    initialized = true
    theme.value = document.documentElement.dataset.theme === 'light' ? 'light' : 'dark'
  }

  const toggle = () => apply(theme.value === 'dark' ? 'light' : 'dark')

  return { theme, toggle }
}
