/**
 * 读者端富内容增强：在 SSR 渲染的 content_html 之上做客户端增强。
 *
 * 管理端编辑器会把 Mermaid 渲染为 <div class="mermaid">源码</div> 占位、
 * 把 KaTeX 公式以原始 $...$ 形式保留在 HTML 中；两者都需要浏览器端 JS 才能成像。
 * 本模块在客户端按需加载 mermaid / katex 并成像，若标记不存在则安全空跑，
 * 不影响 SSR 与 SEO。
 */
import 'katex/dist/katex.min.css'

export function useRichRender() {
  async function render(el: HTMLElement | null | undefined) {
    if (!el || typeof window === 'undefined') return

    // KaTeX：把正文中未渲染的 $...$ / $$...$$ 成像
    try {
      const { default: renderMathInElement } = await import('katex/contrib/auto-render')
      renderMathInElement(el, {
        delimiters: [
          { left: '$$', right: '$$', display: true },
          { left: '$', right: '$', display: false },
        ],
        throwOnError: false,
      })
    } catch {
      /* KaTeX 不可用时保持纯文本 */
    }

    // Mermaid：把 .mermaid 占位节点渲染为 SVG
    const nodes = Array.from(el.querySelectorAll<HTMLElement>('.mermaid'))
    if (nodes.length) {
      try {
        const mermaid = (await import('mermaid')).default
        mermaid.initialize({ startOnLoad: false, theme: 'neutral', securityLevel: 'loose' })
        await mermaid.run({ nodes })
      } catch {
        /* Mermaid 不可用时保留占位文本 */
      }
    }
  }

  return { render }
}