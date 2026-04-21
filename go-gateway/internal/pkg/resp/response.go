package resp

import (
	"net/http"

	"github.com/gin-gonic/gin"
	bizerr "llm-gateway/internal/pkg/errors"
)

type ErrorResponse struct {
	Error ErrorBody `json:"error"`
}

type ErrorBody struct {
	Message string `json:"message"`
	Type    string `json:"type"`
	Code    string `json:"code"`
}

func OK(c *gin.Context, data any) {
	c.JSON(http.StatusOK, data)
}

func Err(c *gin.Context, err error) {
	if be, ok := err.(*bizerr.BizError); ok {
		c.AbortWithStatusJSON(be.HTTPCode, ErrorResponse{
			Error: ErrorBody{Message: be.Message, Type: be.Type, Code: be.Code},
		})
		return
	}
	c.AbortWithStatusJSON(http.StatusInternalServerError, ErrorResponse{
		Error: ErrorBody{Message: "Internal server error", Type: "server_error", Code: "500"},
	})
}
