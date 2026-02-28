package handles

import (
	"context"
	"encoding/json"
	"log"
	"strconv"
	"strings"

	"github.com/OpenListTeam/CloudLink/internal/crypto"
	"github.com/OpenListTeam/CloudLink/internal/db"
	"github.com/OpenListTeam/CloudLink/internal/model"
	"github.com/OpenListTeam/CloudLink/internal/provider"
	"github.com/OpenListTeam/CloudLink/server/common"
	"github.com/gin-gonic/gin"
)

// createShareReq 创建分享请求
type createShareReq struct {
	AccountID       uint     `json:"account_id" binding:"required"`
	FileIDs         []string `json:"file_ids" binding:"required,min=1"`
	Password        string   `json:"password"`
	ExpireDays      int      `json:"expire_days"`
	Description     string   `json:"description"`
	DisablePreview  bool     `json:"disable_preview"`
	DisableSave     bool     `json:"disable_save"`
	DisableDownload bool     `json:"disable_download"`
}

// listSharesReq 分享列表查询参数
type listSharesReq struct {
	Page         int    `form:"page,default=1"`
	PageSize     int    `form:"page_size,default=20"`
	ProviderType string `form:"provider_type"`
	AccountID    uint   `form:"account_id"`
}

// CreateShare 创建分享链接
// @Summary 创建分享链接
// @Description 为指定帐号的文件创建分享链接
// @Tags 分享管理
// @Accept json
// @Produce json
// @Param share body createShareReq true "分享信息"
// @Success 200 {object} map[string]interface{} "成功返回分享链接信息"
// @Failure 400 {object} map[string]interface{} "请求参数错误"
// @Failure 404 {object} map[string]interface{} "帐号不存在"
// @Failure 500 {object} map[string]interface{} "服务器内部错误"
// @Security ApiKeyAuth
// @Router /api/v1/shares [post]
// CreateShare 创建分享链接
// POST /api/v1/shares
func CreateShare(c *gin.Context) {
	var req createShareReq
	if err := c.ShouldBindJSON(&req); err != nil {
		common.ErrorStrResp(c, 400, "请求参数错误: "+err.Error())
		return
	}

	// 查找帐号
	var account model.Account
	if err := db.GetDB().First(&account, req.AccountID).Error; err != nil {
		common.ErrorStrResp(c, 404, "帐号不存在")
		return
	}

	// 解密凭据
	cipher, err := crypto.New()
	if err != nil {
		log.Printf("[Share] 初始化加密模块失败: %v", err)
		common.ErrorStrResp(c, 500, "服务内部错误")
		return
	}

	plaintext, err := cipher.Decrypt(account.Credentials)
	if err != nil {
		log.Printf("[Share] 解密凭据失败: account_id=%d, err=%v", account.ID, err)
		common.ErrorStrResp(c, 500, "凭据解密失败")
		return
	}

	var creds map[string]string
	if err := json.Unmarshal(plaintext, &creds); err != nil {
		log.Printf("[Share] 凭据反序列化失败: account_id=%d, err=%v", account.ID, err)
		common.ErrorStrResp(c, 500, "凭据格式错误")
		return
	}

	// 获取 provider 并认证
	p, err := provider.Get(account.ProviderType)
	if err != nil {
		common.ErrorStrResp(c, 400, "不支持的 provider 类型: "+account.ProviderType)
		return
	}

	ctx := context.Background()
	if err := p.Auth(ctx, creds); err != nil {
		log.Printf("[Share] 认证失败: account_id=%d, provider=%s, err=%v", account.ID, account.ProviderType, err)
		common.ErrorStrResp(c, 500, "帐号认证失败: "+err.Error())
		return
	}

	// 创建分享
	shareReq := &provider.CreateShareRequest{
		FileIDs:         req.FileIDs,
		Password:        req.Password,
		ExpireDays:      req.ExpireDays,
		Description:     req.Description,
		DisablePreview:  req.DisablePreview,
		DisableSave:     req.DisableSave,
		DisableDownload: req.DisableDownload,
	}

	result, err := p.CreateShare(ctx, shareReq)
	if err != nil {
		log.Printf("[Share] 创建分享失败: account_id=%d, err=%v", account.ID, err)
		common.ErrorStrResp(c, 500, "创建分享失败: "+err.Error())
		return
	}

	// 存入数据库
	share := model.Share{
		AccountID:    account.ID,
		ProviderType: account.ProviderType,
		FileIDs:      strings.Join(req.FileIDs, ","),
		ShareURL:     result.ShareURL,
		SharePwd:     result.SharePwd,
	}
	if !result.Expiration.IsZero() {
		share.Expiration.Valid = true
		share.Expiration.Time = result.Expiration
	}

	if err := db.GetDB().Create(&share).Error; err != nil {
		log.Printf("[Share] 保存分享记录失败: %v", err)
		common.ErrorStrResp(c, 500, "保存分享记录失败")
		return
	}

	common.SuccessResp(c, share)
}

// ListShares 查看分享历史记录（分页 + 筛选）
// @Summary 查看分享历史记录
// @Description 获取分享历史记录列表，支持分页和按 provider 类型、帐号 ID 筛选
// @Tags 分享管理
// @Produce json
// @Param page query int false "页码" default(1)
// @Param page_size query int false "每页数量" default(20)
// @Param provider_type query string false "Provider 类型"
// @Param account_id query int false "帐号 ID"
// @Success 200 {object} map[string]interface{} "成功返回分享列表"
// @Failure 400 {object} map[string]interface{} "请求参数错误"
// @Failure 500 {object} map[string]interface{} "服务器内部错误"
// @Security ApiKeyAuth
// @Router /api/v1/shares [get]
// ListShares 查看分享历史记录（分页 + 筛选）
// GET /api/v1/shares
func ListShares(c *gin.Context) {
	var req listSharesReq
	if err := c.ShouldBindQuery(&req); err != nil {
		common.ErrorStrResp(c, 400, "请求参数错误: "+err.Error())
		return
	}

	if req.Page < 1 {
		req.Page = 1
	}
	if req.PageSize < 1 || req.PageSize > 100 {
		req.PageSize = 20
	}

	query := db.GetDB().Model(&model.Share{})

	// 筛选条件
	if req.ProviderType != "" {
		query = query.Where("provider_type = ?", req.ProviderType)
	}
	if req.AccountID > 0 {
		query = query.Where("account_id = ?", req.AccountID)
	}

	// 总数
	var total int64
	if err := query.Count(&total).Error; err != nil {
		log.Printf("[Share] 查询分享总数失败: %v", err)
		common.ErrorStrResp(c, 500, "查询失败")
		return
	}

	// 分页查询
	var shares []model.Share
	offset := (req.Page - 1) * req.PageSize
	if err := query.Order("created_at DESC").Limit(req.PageSize).Offset(offset).Find(&shares).Error; err != nil {
		log.Printf("[Share] 查询分享列表失败: %v", err)
		common.ErrorStrResp(c, 500, "查询失败")
		return
	}

	common.SuccessResp(c, gin.H{
		"items":     shares,
		"total":     total,
		"page":      req.Page,
		"page_size": req.PageSize,
	})
}

// GetShare 获取单条分享详情
// @Summary 获取单条分享详情
// @Description 根据 ID 获取单条分享记录的详细信息
// @Tags 分享管理
// @Produce json
// @Param id path int true "分享 ID"
// @Success 200 {object} map[string]interface{} "成功返回分享详情"
// @Failure 400 {object} map[string]interface{} "无效的分享 ID"
// @Failure 404 {object} map[string]interface{} "分享记录不存在"
// @Security ApiKeyAuth
// @Router /api/v1/shares/{id} [get]
// GetShare 获取单条分享详情
// GET /api/v1/shares/:id
func GetShare(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		common.ErrorStrResp(c, 400, "无效的分享 ID")
		return
	}

	var share model.Share
	if err := db.GetDB().First(&share, uint(id)).Error; err != nil {
		common.ErrorStrResp(c, 404, "分享记录不存在")
		return
	}

	common.SuccessResp(c, share)
}
