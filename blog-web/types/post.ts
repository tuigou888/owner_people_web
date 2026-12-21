export interface Tag {
  id: number
  name: string
  slug: string
}

export interface Post {
  id: number
  title: string
  slug: string
  summary: string
  /** 列表/概览接口不再返回正文；仅文章详情返回 content_html（html 为空时可能返回 content_md 兜底） */
  content_md?: string
  content_html?: string
  cover_url?: string
  views: number
  published_at: string | null
  tags: Tag[]
  created_at?: string
}

export interface PostListResp {
  data: Post[]
  total: number
  page: number
  page_size: number
}

/** 主页概览里的最新文章（精简字段，无正文） */
export interface SiteLatestPost {
  id: number
  title: string
  slug: string
  summary: string
  views: number
  published_at: string | null
}

/** 主页概览，接口 /api/v1/site/overview 的真实统计 */
export interface SiteOverview {
  posts_total: number
  views_total: number
  tags_total: number
  latest: SiteLatestPost[]
}
