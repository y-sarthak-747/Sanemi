package mappers

import (
	"github.com/y_sarthak/sanemi/internal/adapters/http/dto"
	"github.com/y_sarthak/sanemi/internal/domain/ports"
)

// ToInitUploadRequest converts DTO to domain request
func ToInitUploadRequest(dtoReq dto.InitRequest) ports.InitUploadRequest {
	return ports.InitUploadRequest{
		FileName:      dtoReq.FileName,
		FileSize:      dtoReq.FileSize,
		ContentType:   dtoReq.ContentType,
		IdempotencyID: dtoReq.IdempotencyID,
	}
}

// ToInitResponse converts domain response to DTO
func ToInitResponse(resp *ports.InitUploadResponse) dto.InitResponse {
	chunks := make([]dto.ChunkDTO, len(resp.Chunks))
	for i, chunk := range resp.Chunks {
		chunks[i] = dto.ChunkDTO{
			PartNumber:   chunk.PartNumber,
			PreSignedURL: chunk.PreSignedURL,
			ExpiryAt:     chunk.ExpiryAt,
		}
	}
	return dto.InitResponse{
		UploadID: resp.UploadID,
		Chunks:   chunks,
		ExpiryAt: resp.ExpiryAt,
	}
}

// ToCallbackRequest converts DTO to domain request
func ToCallbackRequest(dtoReq dto.CallbackRequest) ports.CallbackRequest {
	parts := make([]ports.PartData, len(dtoReq.Parts))
	for i, part := range dtoReq.Parts {
		parts[i] = ports.PartData{
			PartNumber: part.PartNumber,
			ETag:       part.ETag,
		}
	}
	return ports.CallbackRequest{
		UploadID: dtoReq.UploadID,
		Parts:    parts,
	}
}

// ToCallbackResponse converts domain response to DTO
func ToCallbackResponse(resp *ports.CallbackResponse) dto.CallbackResponse {
	return dto.CallbackResponse{
		Status:  resp.Status,
		Message: resp.Message,
	}
}

// ToFetchVideoResponse converts domain response to DTO
func ToFetchVideoResponse(resp *ports.GetVideoResponse) dto.FetchVideoResponse {
	return dto.FetchVideoResponse{
		UploadID:     resp.UploadID,
		PresignedURL: resp.PresignedURL,
		FileName:     resp.FileName,
		ContentType:  resp.ContentType,
		FileSize:     resp.FileSize,
		ExpiresAt:    resp.ExpiresAt,
	}
}

// ToCancelResponse converts domain response to DTO
func ToCancelResponse(resp *ports.CancelUploadResponse) dto.CancelResponse {
	return dto.CancelResponse{
		Status:  resp.Status,
		Message: resp.Message,
	}
}
