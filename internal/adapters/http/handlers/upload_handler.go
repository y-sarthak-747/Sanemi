package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/y_sarthak/sanemi/internal/adapters/http/dto"
	"github.com/y_sarthak/sanemi/internal/adapters/http/mappers"
	"github.com/y_sarthak/sanemi/internal/domain/ports"
	apperrors "github.com/y_sarthak/sanemi/internal/errors"
)

// UploadHandler handles upload-related HTTP requests
type UploadHandler struct {
	uploadService ports.UploadService
}

// NewUploadHandler creates a new upload handler
func NewUploadHandler(uploadService ports.UploadService) *UploadHandler {
	return &UploadHandler{
		uploadService: uploadService,
	}
}

// InitUpload handles the init upload request
func (h *UploadHandler) InitUpload(c *gin.Context) {
	var req dto.InitRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": apperrors.ErrValidationFailed.Message,
			"code":  apperrors.ErrValidationFailed.Code,
		})
		return
	}

	serviceReq := mappers.ToInitUploadRequest(req)
	resp, err := h.uploadService.InitUpload(c.Request.Context(), serviceReq)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			if appErr.Code == apperrors.ErrUploadIdempotencyExists.Code {
				c.JSON(http.StatusConflict, gin.H{
					"error": appErr.Message,
					"code":  appErr.Code,
				})
				return
			}
			c.JSON(http.StatusBadRequest, gin.H{
				"error": appErr.Message,
				"code":  appErr.Code,
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Internal server error",
		})
		return
	}

	c.JSON(http.StatusOK, mappers.ToInitResponse(resp))
}

// HandleCallback handles the callback request
func (h *UploadHandler) HandleCallback(c *gin.Context) {
	var req dto.CallbackRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": apperrors.ErrValidationFailed.Message,
			"code":  apperrors.ErrValidationFailed.Code,
		})
		return
	}

	serviceReq := mappers.ToCallbackRequest(req)
	resp, err := h.uploadService.HandleCallback(c.Request.Context(), serviceReq)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			if appErr.Code == apperrors.ErrUploadNotFound.Code {
				c.JSON(http.StatusNotFound, gin.H{
					"error": appErr.Message,
					"code":  appErr.Code,
				})
				return
			}
			c.JSON(http.StatusBadRequest, gin.H{
				"error": appErr.Message,
				"code":  appErr.Code,
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Internal server error",
		})
		return
	}

	c.JSON(http.StatusOK, mappers.ToCallbackResponse(resp))
}

// FetchVideo handles the fetch video request
func (h *UploadHandler) FetchVideo(c *gin.Context) {
	uploadID := c.Param("uploadId")
	if uploadID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": apperrors.ErrValidationFailed.Message,
			"code":  apperrors.ErrValidationFailed.Code,
		})
		return
	}

	resp, err := h.uploadService.GetVideo(c.Request.Context(), uploadID)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			if appErr.Code == apperrors.ErrUploadNotFound.Code {
				c.JSON(http.StatusNotFound, gin.H{
					"error": appErr.Message,
					"code":  appErr.Code,
				})
				return
			}
			if appErr.Code == apperrors.ErrUploadExpired.Code {
				c.JSON(http.StatusGone, gin.H{
					"error": appErr.Message,
					"code":  appErr.Code,
				})
				return
			}
			c.JSON(http.StatusBadRequest, gin.H{
				"error": appErr.Message,
				"code":  appErr.Code,
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Internal server error",
		})
		return
	}

	c.JSON(http.StatusOK, mappers.ToFetchVideoResponse(resp))
}

// CancelUpload handles the cancel upload request
func (h *UploadHandler) CancelUpload(c *gin.Context) {
	uploadID := c.Param("uploadId")
	if uploadID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": apperrors.ErrValidationFailed.Message,
			"code":  apperrors.ErrValidationFailed.Code,
		})
		return
	}

	resp, err := h.uploadService.CancelUpload(c.Request.Context(), uploadID)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			if appErr.Code == apperrors.ErrUploadNotFound.Code {
				c.JSON(http.StatusNotFound, gin.H{
					"error": appErr.Message,
					"code":  appErr.Code,
				})
				return
			}
			if appErr.Code == apperrors.ErrUploadAlreadyCancelled.Code {
				c.JSON(http.StatusBadRequest, gin.H{
					"error": appErr.Message,
					"code":  appErr.Code,
				})
				return
			}
			if appErr.Code == apperrors.ErrUploadExpiredCannotCancel.Code {
				c.JSON(http.StatusGone, gin.H{
					"error": appErr.Message,
					"code":  appErr.Code,
				})
				return
			}
			if appErr.Code == apperrors.ErrS3AbortFailed.Code {
				c.JSON(http.StatusInternalServerError, gin.H{
					"error": appErr.Message,
					"code":  appErr.Code,
				})
				return
			}
			c.JSON(http.StatusBadRequest, gin.H{
				"error": appErr.Message,
				"code":  appErr.Code,
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Internal server error",
		})
		return
	}

	c.JSON(http.StatusOK, mappers.ToCancelResponse(resp))
}
