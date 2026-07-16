package handler

import (
	"net/http"
	"strconv"

	"tbk/internal/http/response"
	"tbk/internal/model"
	"tbk/internal/repository"

	"github.com/gin-gonic/gin"
)

type AdminHandler struct {
	users       *repository.UserRepository
	commissions *repository.CommissionRepository
	platforms   *repository.PlatformRepository
}

func NewAdminHandler(users *repository.UserRepository, commissions *repository.CommissionRepository, platforms *repository.PlatformRepository) *AdminHandler {
	return &AdminHandler{users: users, commissions: commissions, platforms: platforms}
}

func (h *AdminHandler) ListUsers(c *gin.Context) {
	limit, offset := pagination(c)
	users, err := h.users.List(c.Request.Context(), limit, offset)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.OK(c, gin.H{"items": users, "limit": limit, "offset": offset})
}

func (h *AdminHandler) ListUserCommissions(c *gin.Context) {
	userID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid user id")
		return
	}
	limit, offset := pagination(c)
	details, err := h.commissions.ListByUser(c.Request.Context(), userID, limit, offset)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.OK(c, gin.H{"items": details, "limit": limit, "offset": offset})
}

func (h *AdminHandler) ListPlatforms(c *gin.Context) {
	accounts, err := h.platforms.List(c.Request.Context())
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.OK(c, accounts)
}

type platformUpdateRequest struct {
	AppKey   string `json:"app_key"`
	AdzoneID string `json:"adzone_id"`
	Endpoint string `json:"endpoint"`
	Enabled  bool   `json:"enabled"`
	Mock     bool   `json:"mock"`
}

func (h *AdminHandler) UpdatePlatform(c *gin.Context) {
	var req platformUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	account := &model.PlatformAccount{
		Platform: c.Param("platform"),
		AppKey:   req.AppKey,
		AdzoneID: req.AdzoneID,
		Endpoint: req.Endpoint,
		Enabled:  req.Enabled,
		Mock:     req.Mock,
	}
	if err := h.platforms.Upsert(c.Request.Context(), account); err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.OK(c, account)
}

func pagination(c *gin.Context) (int, int) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}
	return limit, offset
}
