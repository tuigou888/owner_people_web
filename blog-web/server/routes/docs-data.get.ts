import { marked } from 'marked'

/**
 * 文档中心数据源。
 *
 * 文档放在 blog-web/server/assets/docs/*.md，按 Nitro 的约定自动打包进服务端产物
 * （storage 名 `assets:server`），因此这里读的是镜像内资源，不依赖宿主机文件路径。
 *
 * 接口约定：
 *   GET /docs-data                → { docs: 元信息列表 }（不含正文 HTML）
 *   GET /docs-data?slug=02-xxx    → { docs: 元信息列表, doc: 单篇正文 + 目录 }
 */
type TocItem = { id: string; text: string; level: number }

type DocMeta = {
  slug: string
  title: string
  description: string
  order: number
  words: number
  sections: number
}

type DocDetail = {
  slug: string
  title: string
  description: string
  html: string
  toc: TocItem[]
  words: number
}

/** 与 GitHub 一致的标题锚点算法：小写、去标点、空格转 -，保留中文与下划线 */
function slugify(text: string): string {
  return text
    .trim()
    .toLowerCase()
    .replace(/[^\p{L}\p{N}\s_-]/gu, '')
    .replace(/\s/g, '-')
}

function stripTags(html: string): string {
  return html
    .replace(/<[^>]+>/g, '')
    .replace(/&amp;/g, '&')
    .replace(/&lt;/g, '<')
    .replace(/&gt;/g, '>')
    .replace(/&quot;/g, '"')
    .replace(/&#39;/g, "'")
}

/** 极简 front matter 解析：只支持 key: value 单行 */
function splitFrontMatter(raw: string): { data: Record<string, string>; body: string } {
  if (!raw.startsWith('---')) return { data: {}, body: raw }
  const end = raw.indexOf('\n---', 3)
  if (end === -1) return { data: {}, body: raw }

  const data: Record<string, string> = {}
  for (const line of raw.slice(3, end).split('\n')) {
    const m = line.match(/^(\w+):\s*(.*)$/)
    if (m) data[m[1]] = m[2].trim()
  }
  return { data, body: raw.slice(end + 4).replace(/^\s*\n/, '') }
}

/** 为 h2/h3 生成锚点，并顺带产出目录，供左侧大纲使用 */
function renderBody(md: string): { html: string; toc: TocItem[] } {
  let html = marked.parse(md, { async: false }) as string

  // 文档内部互链写的是 xxx.md，站内改为 /docs/xxx
  html = html.replace(/href="(?:\.\/)?([\w-]+)\.md"/g, 'href="/docs/$1"')

  const toc: TocItem[] = []
  html = html.replace(/<h([23])>([\s\S]*?)<\/h\1>/g, (_all, level: string, inner: string) => {
    const text = stripTags(inner).trim()
    const id = slugify(text)
    toc.push({ id, text, level: Number(level) })
    return `<h${level} id="${id}">${inner}</h${level}>`
  })

  return { html, toc }
}

/** 中文按字符、英文按词粗略估算字数 */
function countWords(md: string): number {
  const cjk = (md.match(/[\u4e00-\u9fa5]/g) || []).length
  const en = (md.match(/[a-zA-Z]+/g) || []).length
  return cjk + en
}

export default defineEventHandler(async (event) => {
  const { slug } = getQuery(event)
  const storage = useStorage('assets:server')
  const keys = (await storage.getKeys('docs')).filter((k) => k.endsWith('.md')).sort()

  const docs: DocMeta[] = []
  let detail: DocDetail | null = null

  for (const key of keys) {
    const raw = (await storage.getItem<string>(key)) ?? ''
    const { data, body } = splitFrontMatter(raw)
    const docSlug = key.replace(/^docs[:/]/, '').replace(/\.md$/, '')
    const words = countWords(body)
    const sections = (body.match(/^#{2,3}\s/gm) || []).length

    docs.push({
      slug: docSlug,
      title: data.title || docSlug,
      description: data.description || '',
      order: Number(data.order ?? 999),
      words,
      sections,
    })

    if (typeof slug === 'string' && slug === docSlug) {
      const { html, toc } = renderBody(body)
      detail = {
        slug: docSlug,
        title: data.title || docSlug,
        description: data.description || '',
        html,
        toc,
        words,
      }
    }
  }

  docs.sort((a, b) => a.order - b.order)

  if (typeof slug === 'string' && !detail) {
    throw createError({ statusCode: 404, statusMessage: '文档不存在' })
  }

  return detail ? { docs, doc: detail } : { docs }
})
