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
