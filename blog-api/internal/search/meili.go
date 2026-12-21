package search

import (
	"context"
	"fmt"
	"log"

	"github.com/meilisearch/meilisearch-go"

	"blog-api/internal/model"
)

const indexName = "posts"

type Client struct {
	index meilisearch.IndexManager
}

func New(host, masterKey string) (*Client, error) {
	svc := meilisearch.New(host, meilisearch.WithAPIKey(masterKey))
	index := svc.Index(indexName)
	// 可搜索字段：标题 / 摘要 / 正文；中文分词由 Meilisearch 内置
	if _, err := index.UpdateSearchableAttributes(context.Background(), &[]string{"title", "summary", "content"}); err != nil {
		return nil, err
	}
	return &Client{index: index}, nil
}

type postDoc struct {
	ID      uint64 `json:"id"`
	Title   string `json:"title"`
	Slug    string `json:"slug"`
	Summary string `json:"summary"`
	Content string `json:"content"`
}

func toDoc(p *model.Post) postDoc {
	return postDoc{ID: p.ID, Title: p.Title, Slug: p.Slug, Summary: p.Summary, Content: p.ContentMD}
}

// IndexPost 单篇写入索引（异步任务；失败仅记日志，不阻塞发文主流程）
func (c *Client) IndexPost(p *model.Post) {
	if _, err := c.index.AddDocuments(context.Background(), []postDoc{toDoc(p)}, &meilisearch.DocumentOptions{}); err != nil {
		log.Printf("搜索索引写入失败 id=%d: %v", p.ID, err)
	}
}

// IndexPosts 启动时存量回填（按 id 覆盖，幂等）
func (c *Client) IndexPosts(posts []model.Post) {
	if len(posts) == 0 {
		return
	}
	docs := make([]postDoc, 0, len(posts))
	for i := range posts {
		docs = append(docs, toDoc(&posts[i]))
	}
	if _, err := c.index.AddDocuments(context.Background(), docs, &meilisearch.DocumentOptions{}); err != nil {
		log.Printf("搜索索引回填失败: %v", err)
	}
}

func (c *Client) DeletePost(id uint64) {
	if _, err := c.index.DeleteDocument(context.Background(), fmt.Sprintf("%d", id), &meilisearch.DocumentOptions{}); err != nil {
		log.Printf("搜索索引删除失败 id=%d: %v", id, err)
	}
}

// SearchPosts 返回原始 Hit（map[string]json.RawMessage，含 _formatted 高亮片段）
func (c *Client) SearchPosts(q string, limit int64) ([]meilisearch.Hit, int64, error) {
	// 仅返回列表展示所需字段，避免把索引里的完整正文 content（即原始 Markdown）带给客户端
	resp, err := c.index.Search(context.Background(), q, &meilisearch.SearchRequest{
		Limit:                 limit,
		AttributesToRetrieve:  []string{"id", "slug", "title", "summary"},
		AttributesToHighlight: []string{"title", "summary"},
		HighlightPreTag:       "<mark>",
		HighlightPostTag:      "</mark>",
	})
	if err != nil {
		return nil, 0, err
	}
	return resp.Hits, resp.EstimatedTotalHits, nil
}
