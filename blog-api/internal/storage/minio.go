package storage

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"path"
	"sort"
	"strings"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

// 桶级匿名只读策略：图片可经 public_url 直接访问
const publicReadPolicy = `{"Version":"2012-10-17","Statement":[{"Effect":"Allow","Principal":{"AWS":["*"]},"Action":["s3:GetObject"],"Resource":["arn:aws:s3:::%s/*"]}]}`

type Client struct {
	ops        *minio.Client // 内网地址：建桶、设策略
	sign       *minio.Client // 公网地址：预签名（签名串包含 host，浏览器直传必须用公网地址签）
	bucket     string
	publicBase string
}

func New(endpoint, publicBaseURL, bucket, accessKey, secretKey string) (*Client, error) {
	ops, err := minio.New(endpoint, &minio.Options{
		Secure: false,
		Creds:  credentials.NewStaticV4(accessKey, secretKey, ""),
	})
	if err != nil {
		return nil, err
	}
	ctx := context.Background()
	exists, err := ops.BucketExists(ctx, bucket)
	if err != nil {
		return nil, err
	}
	if !exists {
		if err := ops.MakeBucket(ctx, bucket, minio.MakeBucketOptions{}); err != nil {
			return nil, err
		}
	}
	if err := ops.SetBucketPolicy(ctx, bucket, fmt.Sprintf(publicReadPolicy, bucket)); err != nil {
		return nil, err
	}

	// 预签名只需知道公网 host，签名在本地算即可；固定 region 可避免它先向公网
	// 域名查一次 bucket 位置（CDN 未开 HTTPS 或只允许容器内网访问时会失败）
	region, err := ops.GetBucketLocation(ctx, bucket)
	if err != nil || region == "" {
		region = "us-east-1"
	}
	// 预签名 URL 的协议必须与公开地址一致：https 图片域名下用 http 签名会被浏览器
	// 当作混合内容拦截，导致上传失败
	sign, err := minio.New(stripScheme(publicBaseURL), &minio.Options{
		Secure: strings.HasPrefix(publicBaseURL, "https://"),
		Region: region,
		Creds:  credentials.NewStaticV4(accessKey, secretKey, ""),
	})
	if err != nil {
		return nil, err
	}
	return &Client{ops: ops, sign: sign, bucket: bucket, publicBase: publicBaseURL}, nil
}

func stripScheme(u string) string {
	for _, p := range []string{"http://", "https://"} {
		if len(u) > len(p) && u[:len(p)] == p {
			return u[len(p):]
		}
	}
	return u
}

// PresignPut 生成浏览器直传用的预签名 PUT URL，key 形如 posts/2026/01/<rand>.<ext>
func (c *Client) PresignPut(ctx context.Context, filename string) (key, uploadURL, publicURL string, err error) {
	buf := make([]byte, 16)
	if _, err = rand.Read(buf); err != nil {
		return "", "", "", err
	}
	key = fmt.Sprintf("posts/%s/%s%s", time.Now().Format("2006/01"), hex.EncodeToString(buf), path.Ext(filename))
	u, err := c.sign.PresignedPutObject(ctx, c.bucket, key, 10*time.Minute)
	if err != nil {
		return "", "", "", err
	}
	return key, u.String(), c.PublicURL(key), nil
}

func (c *Client) PublicURL(key string) string {
	return fmt.Sprintf("%s/%s/%s", c.publicBase, c.bucket, key)
}

// ObjectInfo 媒体库对象元数据
type ObjectInfo struct {
	Key          string    `json:"key"`
	URL          string    `json:"url"`
	Size         int64     `json:"size"`
	LastModified time.Time `json:"last_modified"`
}

// ListObjects 列举 posts/ 前缀下的全部对象，按上传时间倒序返回最新的 limit 个。
// MinIO 只能按 key 字典序枚举，这里枚举后在内存排序，保证媒体库「最新的在前」。
func (c *Client) ListObjects(ctx context.Context, limit int) ([]ObjectInfo, error) {
	if limit <= 0 || limit > 1000 {
		limit = 200
	}
	listCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	var objs []ObjectInfo
	ch := c.ops.ListObjects(listCtx, c.bucket, minio.ListObjectsOptions{
		Prefix:    "posts/",
		Recursive: true,
	})
	for object := range ch {
		if object.Err != nil {
			return nil, object.Err
		}
		objs = append(objs, ObjectInfo{
			Key:          object.Key,
			URL:          c.PublicURL(object.Key),
			Size:         object.Size,
			LastModified: object.LastModified,
		})
	}
	sort.Slice(objs, func(i, j int) bool {
		return objs[i].LastModified.After(objs[j].LastModified)
	})
	if len(objs) > limit {
		objs = objs[:limit]
	}
	return objs, nil
}

// RemoveObject 删除对象；只允许删除 posts/ 前缀下的 key，防止路径穿越误删桶内其他内容
func (c *Client) RemoveObject(ctx context.Context, key string) error {
	if !strings.HasPrefix(key, "posts/") || strings.Contains(key, "..") {
		return fmt.Errorf("非法对象 key")
	}
	return c.ops.RemoveObject(ctx, c.bucket, key, minio.RemoveObjectOptions{})
}
