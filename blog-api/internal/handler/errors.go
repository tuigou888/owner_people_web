package handler

import (
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"

	"blog-api/internal/repository"
	"blog-api/internal/service"
)

// parsePagination 解析并钳制分页参数：page >= 1，1 <= page_size <= 50；
// 非法/缺省值回退默认值，返回值即真实生效值，用于响应中回显。
func parsePagination(c *gin.Context) (page, size int) {
	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
	if err != nil || page < 1 {
		page = 1
	}
	size, err = strconv.Atoi(c.DefaultQuery("page_size", "10"))
	if err != nil || size < 1 || size > 50 {
		size = 10
	}
	return page, size
}

// isUniqueViolation 判断是否为 PostgreSQL 唯一约束冲突（23505）
func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

// respondServiceError 统一把 service 层错误映射为 HTTP 响应：
//   - BizError：按自身状态码/文案返回；
//   - gorm.ErrRecordNotFound：notFoundMsg（默认「资源不存在」）；
//   - repository.ErrTagExists：409；
//   - 唯一约束冲突：conflictMsg（默认「数据已存在」）；
//   - 其余未知错误：记录日志并返回通用 500，不向客户端泄漏内部实现细节。
func respondServiceError(c *gin.Context, err error, notFoundMsg, conflictMsg string) {
	if err == nil {
		return
	}
	var be *service.BizError
	if errors.As(err, &be) {
		status := be.Status
		if status == 0 {
			status = http.StatusBadRequest
		}
		c.JSON(status, gin.H{"error": be.Msg})
		return
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		if notFoundMsg == "" {
			notFoundMsg = "资源不存在"
		}
		c.JSON(http.StatusNotFound, gin.H{"error": notFoundMsg})
		return
	}
	if errors.Is(err, repository.ErrTagExists) || errors.Is(err, repository.ErrTagNotFound) {
		status := http.StatusConflict
		if errors.Is(err, repository.ErrTagNotFound) {
			status = http.StatusNotFound
		}
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}
	if isUniqueViolation(err) {
		if conflictMsg == "" {
			conflictMsg = "数据已存在"
		}
		c.JSON(http.StatusConflict, gin.H{"error": conflictMsg})
		return
	}
	log.Printf("[handler] unexpected error: %v", err)
	c.JSON(http.StatusInternalServerError, gin.H{"error": "服务器内部错误，请稍后重试"})
}
