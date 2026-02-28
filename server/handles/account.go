package handles

import (
	"context"
	"encoding/json"
	"log"
	"strconv"
	"time"

	"github.com/OpenListTeam/CloudLink/internal/crypto"
	"github.com/OpenListTeam/CloudLink/internal/db"
	"github.com/OpenListTeam/CloudLink/internal/model"
	"github.com/OpenListTeam/CloudLink/internal/provider"
	"github.com/OpenListTeam/CloudLink/server/common"
	"github.com/gin-gonic/gin"
)

// createAccountReq 添加帐号请求
type createAccountReq struct {
	ProviderType string            `json:"provider_type" binding:"required"`
	Name         string            `json:"name" binding:"required"`
	Credentials  map[string]string `json:"credentials" binding:"required"`
}

// updateAccountReq 更新帐号请求
type updateAccountReq struct {
	Name        string            `json:"name"`
	Credentials map[string]string `json:"credentials"`
	Status      string            `json:"status"`
}

// accountResp 帐号响应（脱敏）
type accountResp struct {
	ID           uint      `json:"id"`
	ProviderType string    `json:"provider_type"`
	Name         string    `json:"name"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// toResp 将 Account 模型转换为脱敏响应
func toResp(a *model.Account) accountResp {
	return accountResp{
		ID:           a.ID,
		ProviderType: a.ProviderType,
		Name:         a.Name,
		Status:       a.Status,
		CreatedAt:    a.CreatedAt,
		UpdatedAt:    a.UpdatedAt,
	}
}

// CreateAccount 添加网盘帐号
// @Summary 添加网盘帐号
// @Description 添加一个新的网盘帐号，需要提供 provider 类型、名称和凭据
// @Tags 帐号管理
// @Accept json
// @Produce json
// @Param account body createAccountReq true "帐号信息"
// @Success 200 {object} map[string]interface{} "成功返回帐号信息"
// @Failure 400 {object} map[string]interface{} "请求参数错误"
// @Failure 500 {object} map[string]interface{} "服务器内部错误"
// @Security ApiKeyAuth
// @Router /api/v1/accounts [post]
func CreateAccount(c *gin.Context) {
	var req createAccountReq
	if err := c.ShouldBindJSON(&req); err != nil {
		common.ErrorStrResp(c, 400, "请求参数错误: "+err.Error())
		return
	}

	// 验证 provider 是否存在
	if !provider.Exists(req.ProviderType) {
		common.ErrorStrResp(c, 400, "不支持的 provider 类型: "+req.ProviderType)
		return
	}

	// 序列化凭据为 JSON
	credJSON, err := json.Marshal(req.Credentials)
	if err != nil {
		common.ErrorStrResp(c, 500, "凭据序列化失败")
		return
	}

	// 加密凭据
	cipher, err := crypto.New()
	if err != nil {
		common.ErrorStrResp(c, 500, "加密初始化失败")
		return
	}
	encrypted, err := cipher.Encrypt(credJSON)
	if err != nil {
		common.ErrorStrResp(c, 500, "凭据加密失败")
		return
	}

	account := model.Account{
		ProviderType: req.ProviderType,
		Name:         req.Name,
		Credentials:  encrypted,
		Status:       "active",
	}

	if err := db.GetDB().Create(&account).Error; err != nil {
		common.ErrorStrResp(c, 500, "创建帐号失败: "+err.Error())
		return
	}

	common.SuccessResp(c, toResp(&account))
}

// ListAccounts 列出所有帐号（脱敏，不返回 credentials）
// GET /api/v1/accounts
func ListAccounts(c *gin.Context) {
	var accounts []model.Account
	if err := db.GetDB().Find(&accounts).Error; err != nil {
		common.ErrorStrResp(c, 500, "查询帐号列表失败: "+err.Error())
		return
	}

	resp := make([]accountResp, len(accounts))
	for i := range accounts {
		resp[i] = toResp(&accounts[i])
	}
	common.SuccessResp(c, resp)
}
// GetAccount 查看单个帐号详情
// @Summary 查看单个帐号详情
// @Description 根据 ID 获取单个帐号的详细信息（凭据已脱敏）
// @Tags 帐号管理
// @Produce json
// @Param id path int true "帐号 ID"
// @Success 200 {object} map[string]interface{} "成功返回帐号信息"
// @Failure 400 {object} map[string]interface{} "无效的帐号 ID"
// @Failure 404 {object} map[string]interface{} "帐号不存在"
// @Security ApiKeyAuth
// @Router /api/v1/accounts/{id} [get]
func GetAccount(c *gin.Context) {
	account, ok := getAccountByID(c)
	if !ok {
		return
	}
	common.SuccessResp(c, toResp(account))

}

// UpdateAccount 更新帐号
// PUT /api/v1/accounts/:id
func UpdateAccount(c *gin.Context) {
	account, ok := getAccountByID(c)
	if !ok {
		return
	}
// UpdateAccount 更新帐号信息
// @Summary 更新帐号信息
// @Description 更新指定帐号的名称、凭据或状态
// @Tags 帐号管理
// @Accept json
// @Produce json
// @Param id path int true "帐号 ID"
// @Param account body updateAccountReq true "更新信息"
// @Success 200 {object} map[string]interface{} "成功返回更新后的帐号信息"
// @Failure 400 {object} map[string]interface{} "请求参数错误"
// @Failure 404 {object} map[string]interface{} "帐号不存在"
// @Failure 500 {object} map[string]interface{} "服务器内部错误"
// @Security ApiKeyAuth
// @Router /api/v1/accounts/{id} [put]

	var req updateAccountReq
	if err := c.ShouldBindJSON(&req); err != nil {
		common.ErrorStrResp(c, 400, "请求参数错误: "+err.Error())
		return
	}

	// 更新字段
	if req.Name != "" {
		account.Name = req.Name
	}
	if req.Status != "" {
		account.Status = req.Status
	}

	// 如果提供了新凭据，加密后更新
	if req.Credentials != nil {
		credJSON, err := json.Marshal(req.Credentials)
		if err != nil {
			common.ErrorStrResp(c, 500, "凭据序列化失败")
			return
		}

		cipher, err := crypto.New()
		if err != nil {
			common.ErrorStrResp(c, 500, "加密初始化失败")
			return
		}
		encrypted, err := cipher.Encrypt(credJSON)
		if err != nil {
			common.ErrorStrResp(c, 500, "凭据加密失败")
			return
		}
		account.Credentials = encrypted
	}

	if err := db.GetDB().Save(account).Error; err != nil {
		common.ErrorStrResp(c, 500, "更新帐号失败: "+err.Error())
		return
	}

	common.SuccessResp(c, toResp(account))
}

// DeleteAccount 删除帐号
// DELETE /api/v1/accounts/:id
func DeleteAccount(c *gin.Context) {
	account, ok := getAccountByID(c)
	if !ok {
		return
	}

	if err := db.GetDB().Delete(account).Error; err != nil {
		common.ErrorStrResp(c, 500, "删除帐号失败: "+err.Error())
		return
	}

	common.SuccessResp(c, nil)
}

// TestConnection 测试帐号连接
// POST /api/v1/accounts/:id/test
func TestConnection(c *gin.Context) {
	account, ok := getAccountByID(c)
	if !ok {
		return
	}

	// 获取 provider
	p, err := provider.Get(account.ProviderType)
	if err != nil {
		common.ErrorStrResp(c, 400, "provider 不可用: "+err.Error())
		return
// DeleteAccount 删除帐号
// @Summary 删除帐号
// @Description 根据 ID 删除指定的网盘帐号
// @Tags 帐号管理
// @Produce json
// @Param id path int true "帐号 ID"
// @Success 200 {object} map[string]interface{} "删除成功"
// @Failure 400 {object} map[string]interface{} "无效的帐号 ID"
// @Failure 404 {object} map[string]interface{} "帐号不存在"
// @Failure 500 {object} map[string]interface{} "服务器内部错误"
// @Security ApiKeyAuth
// @Router /api/v1/accounts/{id} [delete]
	}

	// 解密凭据
	cipher, err := crypto.New()
	if err != nil {
		common.ErrorStrResp(c, 500, "解密初始化失败")
		return
	}
	plaintext, err := cipher.Decrypt(account.Credentials)
	if err != nil {
		common.ErrorStrResp(c, 500, "凭据解密失败")
		return
	}

	var creds map[string]string
	if err := json.Unmarshal(plaintext, &creds); err != nil {
		common.ErrorStrResp(c, 500, "凭据格式错误")
		return
	}
// TestConnection 测试帐号连接
// @Summary 测试帐号连接
// @Description 测试指定帐号的网盘连接是否正常
// @Tags 帐号管理
// @Produce json
// @Param id path int true "帐号 ID"
// @Success 200 {object} map[string]interface{} "连接测试成功"
// @Failure 400 {object} map[string]interface{} "无效的帐号 ID"
// @Failure 404 {object} map[string]interface{} "帐号不存在"
// @Failure 500 {object} map[string]interface{} "连接测试失败"
// @Security ApiKeyAuth
// @Router /api/v1/accounts/{id}/test [post]

	// 认证
	ctx, cancel := context.WithTimeout(c.Request.Context(), 30*time.Second)
	defer cancel()

	if err := p.Auth(ctx, creds); err != nil {
		log.Printf("[TestConnection] account=%d auth failed: %v", account.ID, err)
		common.ErrorStrResp(c, 400, "认证失败: "+err.Error())
		return
	}

	// 测试连接
	if err := p.TestConnection(ctx); err != nil {
		log.Printf("[TestConnection] account=%d test failed: %v", account.ID, err)
		common.ErrorStrResp(c, 400, "连接测试失败: "+err.Error())
		return
	}

	common.SuccessResp(c, gin.H{"message": "连接成功"})
}

// ListProviders 列出所有可用 provider 及其认证方式
// GET /api/v1/providers
func ListProviders(c *gin.Context) {
	names := provider.List()
// ListProviders 获取支持的 Provider 列表
// @Summary 获取支持的 Provider 列表
// @Description 获取所有支持的云存储 Provider 及其认证方式
// @Tags Provider
// @Produce json
// @Success 200 {object} map[string]interface{} "成功返回 Provider 列表"
// @Security ApiKeyAuth
// @Router /api/v1/providers [get]
	result := make([]ProviderMeta, 0, len(names))

	for _, name := range names {
		p, err := provider.Get(name)
		if err != nil {
			continue
		}
		meta := p.Meta()
		result = append(result, ProviderMeta{
			Name:        meta.Name,
			Type:        meta.Type,
			DisplayName: meta.DisplayName,
			Icon:        meta.Icon,
			AuthMethods: meta.AuthMethods,
			Description: meta.Description,
		})
	}

	common.SuccessResp(c, result)
}

// ProviderMeta provider 响应结构（避免直接暴露内部类型）
type ProviderMeta struct {
	Name        string                `json:"name"`
	Type        string                `json:"type"`
	DisplayName string                `json:"display_name"`
	Icon        string                `json:"icon"`
	AuthMethods []provider.AuthMethod `json:"auth_methods"`
	Description string                `json:"description"`
}

// getAccountByID 从 URL 参数获取帐号，失败时写入错误响应
func getAccountByID(c *gin.Context) (*model.Account, bool) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		common.ErrorStrResp(c, 400, "无效的帐号 ID")
		return nil, false
	}

	var account model.Account
	if err := db.GetDB().First(&account, uint(id)).Error; err != nil {
		common.ErrorStrResp(c, 404, "帐号不存在")
		return nil, false
	}

	return &account, true
}
