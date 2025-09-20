package utils

import (
	"math"
	"strconv"

	"github.com/gin-gonic/gin"
	"sysu-question-platform/internal/config"
)

// PaginationParams 分页参数
type PaginationParams struct {
	Page     int `json:"page"`
	PageSize int `json:"page_size"`
	Offset   int `json:"offset"`
}

// PaginationResult 分页结果
type PaginationResult struct {
	Page       int         `json:"page"`
	PageSize   int         `json:"page_size"`
	Total      int64       `json:"total"`
	TotalPages int         `json:"total_pages"`
	HasNext    bool        `json:"has_next"`
	HasPrev    bool        `json:"has_prev"`
	Data       interface{} `json:"data"`
}

// GetPaginationParams 从请求中获取分页参数
func GetPaginationParams(c *gin.Context) PaginationParams {
	pageStr := c.DefaultQuery("page", "1")
	pageSizeStr := c.DefaultQuery("page_size", strconv.Itoa(config.AppConfig.System.DefaultPageSize))

	page, err := strconv.Atoi(pageStr)
	if err != nil || page < 1 {
		page = 1
	}

	pageSize, err := strconv.Atoi(pageSizeStr)
	if err != nil || pageSize < 1 {
		pageSize = config.AppConfig.System.DefaultPageSize
	}

	// 限制最大页面大小
	if pageSize > config.AppConfig.System.MaxPageSize {
		pageSize = config.AppConfig.System.MaxPageSize
	}

	return PaginationParams{
		Page:     page,
		PageSize: pageSize,
		Offset:   (page - 1) * pageSize,
	}
}

// NewPaginationResult 创建分页结果
func NewPaginationResult(params PaginationParams, total int64, data interface{}) PaginationResult {
	totalPages := int(math.Ceil(float64(total) / float64(params.PageSize)))
	
	return PaginationResult{
		Page:       params.Page,
		PageSize:   params.PageSize,
		Total:      total,
		TotalPages: totalPages,
		HasNext:    params.Page < totalPages,
		HasPrev:    params.Page > 1,
		Data:       data,
	}
}

// GetPaginationFromJSON 从JSON请求体中获取分页参数
func GetPaginationFromJSON(c *gin.Context) PaginationParams {
	var request struct {
		Page     int `json:"page"`
		PageSize int `json:"page_size"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		return PaginationParams{
			Page:     1,
			PageSize: config.AppConfig.System.DefaultPageSize,
			Offset:   0,
		}
	}

	if request.Page < 1 {
		request.Page = 1
	}
	if request.PageSize < 1 {
		request.PageSize = config.AppConfig.System.DefaultPageSize
	}
	if request.PageSize > config.AppConfig.System.MaxPageSize {
		request.PageSize = config.AppConfig.System.MaxPageSize
	}

	return PaginationParams{
		Page:     request.Page,
		PageSize: request.PageSize,
		Offset:   (request.Page - 1) * request.PageSize,
	}
}