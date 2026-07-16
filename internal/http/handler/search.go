package handler

import (
	"net/http"

	"tbk/internal/http/middleware"
	"tbk/internal/http/response"
	"tbk/internal/service"

	"github.com/gin-gonic/gin"
)

type SearchHandler struct {
	search *service.SearchService
}

func NewSearchHandler(search *service.SearchService) *SearchHandler {
	return &SearchHandler{search: search}
}

func (h *SearchHandler) Search(c *gin.Context) {
	var input service.SearchInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	var userID *uint64
	if value, exists := c.Get(middleware.ContextUserID); exists {
		if id, ok := value.(uint64); ok {
			userID = &id
		}
	}
	result, err := h.search.Search(c.Request.Context(), input, userID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.OK(c, result)
}
