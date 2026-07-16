package handler

import (
	"net/http"

	"tbk/internal/http/response"
	"tbk/internal/service"

	"github.com/gin-gonic/gin"
)

type ProductHandler struct {
	search *service.SearchService
}

func NewProductHandler(search *service.SearchService) *ProductHandler {
	return &ProductHandler{search: search}
}

func (h *ProductHandler) Detail(c *gin.Context) {
	platformName := c.Param("platform")
	itemID := c.Param("item_id")
	result, err := h.search.Search(c.Request.Context(), service.SearchInput{Query: itemID, Limit: 5}, nil)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	for _, product := range result.Products {
		if product.Platform == platformName && product.ItemID == itemID {
			response.OK(c, product)
			return
		}
	}
	response.Error(c, http.StatusNotFound, "product not found")
}
