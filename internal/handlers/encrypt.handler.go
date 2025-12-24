package handlers

import (
	"net/http"
	"ocbc-backend/internal/models"
	"ocbc-backend/internal/services"
	standard "ocbc-backend/pkg/response"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
)

type EncryptHandler struct {
	service *services.EncryptService
}

func NewEncryptHandler(service *services.EncryptService) *EncryptHandler {
	return &EncryptHandler{
		service: service,
	}
}

func (h *EncryptHandler) Encrypt(c *gin.Context) {
	var req models.EncryptRequest

	err := c.ShouldBindWith(&req, binding.Form)
	if err != nil {
		c.JSON(http.StatusBadRequest, standard.Response{
			Success: false,
			Message: err.Error(),
		})
		return
	}

	result, err := h.service.Encrypt(req.PlainText, req.Key)
	if err != nil {
		c.JSON(http.StatusInternalServerError, standard.Response{
			Success: false,
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, standard.Response{
		Success: true,
		Message: "Text encrypted successfully",
		Result:  result,
	})
}
