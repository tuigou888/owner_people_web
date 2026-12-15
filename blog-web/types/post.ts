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
  content_md: string
  content_html: string
  cover_url: string
  status: number
  views: number
  published_at: string | null
  tags: Tag[]
  created_at: string
  updated_at: string
}

export interface PostListResp {
  data: Post[]
  total: number
  page: number
  page_size: number
}

/** 主页概览，接口 /api/v1/site/overview 的真实统计 */
export interface SiteOverview {
  posts_total: number
  views_total: number
  tags_total: number
  latest: Post[]
}
