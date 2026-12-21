package handler

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"

	"blog-api/internal/middleware"
	"blog-api/internal/service"
)

type CommentHandler struct {
	Svc *service.CommentService
	RDB *redis.Client
}

// 读者端：已通过审核的评论列表
func (h *CommentHandler) List(c *gin.Context) {
	cs, err := h.Svc.ListApproved(c.Param("slug"))
	if err != nil {
		respondServiceError(c, err, "文章不存在", "")
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": cs})
}

// 读者端：提交评论（进入待审核队列）
func (h *CommentHandler) Submit(c *gin.Context) {
	var in service.SubmitCommentInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数格式不正确"})
		return
	}
	// 限流放在校验通过之后消费：输错昵称/邮箱的请求不占用每 IP 配额
	consumeLimit := func() bool {
		return middleware.Allow(h.RDB, "comment", 1, time.Minute, c.ClientIP())
	}
	cm, err := h.Svc.Submit(c.Param("slug"), in, consumeLimit)
	if err != nil {
		// 蜜罐命中：静默丢弃，返回与成功一致的响应，不告诉机器人被拦截
		if errors.Is(err, service.ErrCommentHoneypot) {
			c.JSON(http.StatusCreated, gin.H{"message": "已提交，审核通过后展示"})
			return
		}
		respondServiceError(c, err, "文章不存在", "")
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": cm, "message": "已提交，审核通过后展示"})
}

// 管理端：全量列表，status=-1 全部，q 关键词搜索
func (h *CommentHandler) AdminList(c *gin.Context) {
	page, size := parsePagination(c)
	status, _ := strconv.Atoi(c.DefaultQuery("status", "-1"))
	if status < 0 {
		status = -1
	}
	cs, total, err := h.Svc.AdminList(page, size, int16(status), c.Query("q"))
	if err != nil {
		respondServiceError(c, err, "", "")
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": cs, "total": total, "page": page, "page_size": size})
}

// 管理端：各状态评论计数（页签角标）
func (h *CommentHandler) AdminCounts(c *gin.Context) {
	counts, err := h.Svc.AdminCounts()
	if err != nil {
		respondServiceError(c, err, "", "")
		return
	}
	var total int64
	for _, n := range counts {
		total += n
	}
	c.JSON(http.StatusOK, gin.H{"data": map[string]int64{
		"pending":  counts[0],
		"approved": counts[1],
		"rejected": counts[2],
		"total":    total,
	}})
}

type reviewReq struct {
	Status int16 `json:"status" binding:"required,oneof=1 2"`
}

// 管理端：审核（1 通过 / 2 拒绝）
func (h *CommentHandler) Review(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "非法 ID"})
		return
	}
	var req reviewReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "status 只能为 1（通过）或 2（拒绝）"})
		return
	}
	if err := h.Svc.Review(id, req.Status); err != nil {
		respondServiceError(c, err, "评论不存在", "")
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

type batchIDsReq struct {
	IDs []uint64 `json:"ids" binding:"required"`
}

type batchReviewReq struct {
	IDs    []uint64 `json:"ids" binding:"required"`
	Status int16    `json:"status" binding:"required,oneof=1 2"`
}

// 管理端：批量审核（通过 / 拒绝）
func (h *CommentHandler) BatchReview(c *gin.Context) {
	var req batchReviewReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}
	n, err := h.Svc.ReviewMany(req.IDs, req.Status)
	if err != nil {
		respondServiceError(c, err, "", "")
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true, "affected": n})
}

// 管理端：批量删除
func (h *CommentHandler) BatchDelete(c *gin.Context) {
	var req batchIDsReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}
	n, err := h.Svc.DeleteMany(req.IDs)
	if err != nil {
		respondServiceError(c, err, "", "")
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true, "affected": n})
}

func (h *CommentHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "非法 ID"})
		return
	}
	if err := h.Svc.Delete(id); err != nil {
		respondServiceError(c, err, "评论不存在", "")
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}
