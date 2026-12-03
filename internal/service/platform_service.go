package service

import (
	"context"
	"strings"

	"game-console-rental/internal/domain"
	"game-console-rental/internal/dto"
	"game-console-rental/internal/external/rawg"
	"game-console-rental/internal/pagination"
)

type RAWGClient interface {
	GetParentPlatforms(
		ctx context.Context,
	) (*rawg.ParentPlatformsResponse, error)
}

type PlatformService struct {
	platformRepo domain.PlatformRepository
	rawgClient   RAWGClient
}

func NewPlatformService(
	platformRepo domain.PlatformRepository,
	rawgClient RAWGClient,
) *PlatformService {

	return &PlatformService{
		platformRepo: platformRepo,
		rawgClient:   rawgClient,
	}
}

func (s *PlatformService) ExplorePlatforms(
	ctx context.Context,
	req dto.ExplorePlatformRequest,
) ([]dto.ExplorePlatformResponse, pagination.Result, error) {

	params := pagination.Params{
		Page:  req.Page,
		Limit: req.Limit,
	}

	if !params.IsValid() {
		return nil, pagination.Result{},
			domain.ErrInvalidPagination
	}

	search := strings.ToLower(
		strings.TrimSpace(req.Search),
	)

	category := strings.ToLower(
		strings.TrimSpace(req.Category),
	)

	// Validate category filter
	if category != "" && !isSupportedCategory(category) {
		return nil, pagination.Result{},
			domain.ErrInvalidCategory
	}

	// Retrieve data from RAWG
	rawgData, err := s.rawgClient.GetParentPlatforms(ctx)
	if err != nil {
		return nil, pagination.Result{},
			domain.ErrRAWGAPI
	}

	// Retrieve imported RAWG IDs from database
	importedIDs, err := s.platformRepo.GetImportedRAWGIDs(ctx)
	if err != nil {
		return nil, pagination.Result{}, err
	}

	// Convert imported IDs into a map
	importedMap := make(map[int]bool)

	for _, id := range importedIDs {
		importedMap[id] = true
	}

	// Flatten and filter platform data
	platforms := make([]dto.ExplorePlatformResponse, 0)

	for _, parent := range rawgData.Results {

		if !isSupportedCategory(parent.Name) {
			continue
		}

		if category != "" &&
			!strings.EqualFold(parent.Name, category) {
			continue
		}

		for _, platform := range parent.Platforms {

			if search != "" &&
				!strings.Contains(
					strings.ToLower(platform.Name),
					search,
				) {
				continue
			}

			platforms = append(
				platforms,
				dto.ExplorePlatformResponse{
					RawgPlatformID: platform.ID,
					Name:           platform.Name,
					Slug:           platform.Slug,
					Category:       parent.Name,
					YearStart:      platform.YearStart,
					IsImported:     importedMap[platform.ID],
				},
			)
		}
	}

	// Calculate pagination
	totalItems := len(platforms)

	meta := pagination.NewResult(
		params,
		int64(totalItems),
	)

	// Return empty data when page exceeds total pages
	if params.Page > meta.TotalPages {
		return []dto.ExplorePlatformResponse{}, meta, nil
	}

	start := params.Offset()
	end := start + params.Limit

	if end > totalItems {
		end = totalItems
	}

	return platforms[start:end], meta, nil
}

func isSupportedCategory(category string) bool {
	switch strings.ToLower(category) {
	case "playstation", "xbox", "nintendo":
		return true
	default:
		return false
	}
}
