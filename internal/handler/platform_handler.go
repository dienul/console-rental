package handler

import (
	"errors"
	"net/http"

	"game-console-rental/internal/domain"
	"game-console-rental/internal/dto"
	"game-console-rental/internal/response"
	"game-console-rental/internal/service"

	"github.com/gin-gonic/gin"
)

type PlatformHandler struct {
	platformService *service.PlatformService
}

func NewPlatformHandler(
	platformService *service.PlatformService,
) *PlatformHandler {

	return &PlatformHandler{
		platformService: platformService,
	}
}

func (h *PlatformHandler) ExplorePlatforms(c *gin.Context) {

	var req dto.ExplorePlatformRequest

	if err := c.ShouldBindQuery(&req); err != nil {
		response.Fail(
			c,
			http.StatusBadRequest,
			"Validation failed",
			"VALIDATION_ERROR",
			nil,
		)
		return
	}

	platforms, meta, err := h.platformService.ExplorePlatforms(
		c.Request.Context(),
		req,
	)

	if err != nil {

		switch {
		case errors.Is(err, domain.ErrInvalidCategory):

			response.Fail(
				c,
				http.StatusBadRequest,
				"Unsupported platform category",
				"INVALID_CATEGORY",
				nil,
			)

		case errors.Is(err, domain.ErrInvalidPagination):

			response.Fail(
				c,
				http.StatusBadRequest,
				"Invalid pagination",
				"VALIDATION_ERROR",
				nil,
			)

		case errors.Is(err, domain.ErrRAWGAPI):

			response.Fail(
				c,
				http.StatusBadGateway,
				"Failed to retrieve RAWG platforms",
				"RAWG_API_ERROR",
				nil,
			)

		default:

			response.Fail(
				c,
				http.StatusInternalServerError,
				"Internal server error",
				"INTERNAL_SERVER_ERROR",
				nil,
			)
		}

		return
	}

	response.SuccessWithPagination(
		c,
		http.StatusOK,
		"RAWG platforms retrieved successfully",
		platforms,
		&response.PaginationMeta{
			Page:       meta.Page,
			Limit:      meta.Limit,
			TotalItems: meta.TotalItems,
			TotalPages: meta.TotalPages,
		},
	)
}

func (h *PlatformHandler) ImportPlatform(c *gin.Context) {

	var req dto.ImportPlatformRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(
			c,
			http.StatusBadRequest,
			"Validation failed",
			"VALIDATION_ERROR",
			nil,
		)
		return
	}

	platform, err := h.platformService.ImportPlatform(
		c.Request.Context(),
		req.RawgPlatformID,
	)

	if err != nil {

		switch {
		case errors.Is(err, domain.ErrPlatformAlreadyImported):

			response.Fail(
				c,
				http.StatusConflict,
				"Platform has already been imported",
				"PLATFORM_ALREADY_IMPORTED",
				map[string]any{
					"rawg_platform_id": req.RawgPlatformID,
				},
			)

		case errors.Is(err, domain.ErrRAWGPlatformNotFound):

			response.Fail(
				c,
				http.StatusNotFound,
				"RAWG platform not found",
				"RAWG_PLATFORM_NOT_FOUND",
				nil,
			)

		case errors.Is(err, domain.ErrUnsupportedPlatform):

			response.Fail(
				c,
				http.StatusBadRequest,
				"Unsupported platform category",
				"UNSUPPORTED_PLATFORM_CATEGORY",
				nil,
			)

		case errors.Is(err, domain.ErrRAWGAPI):

			response.Fail(
				c,
				http.StatusBadGateway,
				"Failed to retrieve RAWG platform",
				"RAWG_API_ERROR",
				nil,
			)

		default:

			response.Fail(
				c,
				http.StatusInternalServerError,
				"Internal server error",
				"INTERNAL_SERVER_ERROR",
				nil,
			)
		}

		return
	}

	result := dto.PlatformResponse{
		ID:             platform.ID,
		RawgPlatformID: platform.RawgPlatformID,
		Name:           platform.Name,
		Slug:           platform.Slug,
		Category:       platform.Category,
		YearStart:      platform.YearStart,
		CreatedAt:      platform.CreatedAt,
		UpdatedAt:      platform.UpdatedAt,
	}

	response.Success(
		c,
		http.StatusCreated,
		"Platform imported successfully",
		result,
	)
}
