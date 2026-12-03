package service

import (
	"context"
	"errors"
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

func (s *PlatformService) ImportPlatform(
	ctx context.Context,
	rawgID int,
) (*domain.Platform, error) {

	// 1. Check existing platform
	_, err := s.platformRepo.FindByRAWGID(ctx, rawgID)

	if err == nil {
		return nil, domain.ErrPlatformAlreadyImported
	}

	if !errors.Is(err, domain.ErrPlatformNotFound) {
		return nil, err
	}

	// 2. Retrieve platform metadata from RAWG
	rawgData, err := s.rawgClient.GetParentPlatforms(ctx)

	if err != nil {
		return nil, domain.ErrRAWGAPI
	}

	// 3. Find requested platform
	for _, parent := range rawgData.Results {
		for _, item := range parent.Platforms {

			if item.ID != rawgID {
				continue
			}

			// 4. Validate platform category
			if !isSupportedCategory(parent.Name) {
				return nil, domain.ErrUnsupportedPlatform
			}

			// 5. Map RAWG data to domain entity
			platform := &domain.Platform{
				RawgPlatformID: item.ID,
				Name:           item.Name,
				Slug:           item.Slug,
				Category:       parent.Name,
				YearStart:      item.YearStart,
			}

			// 6. Save platform to database
			if err := s.platformRepo.Create(
				ctx,
				platform,
			); err != nil {
				return nil, err
			}

			return platform, nil
		}
	}

	return nil, domain.ErrRAWGPlatformNotFound
}

func (s *PlatformService) GetPlatforms(
	ctx context.Context,
	req dto.ListPlatformRequest,
) ([]domain.PlatformWithStock, pagination.Result, error) {

	params := pagination.Params{
		Page:  req.Page,
		Limit: req.Limit,
	}

	if !params.IsValid() {
		return nil, pagination.Result{},
			domain.ErrInvalidPagination
	}

	search := strings.TrimSpace(req.Search)

	category := strings.ToLower(
		strings.TrimSpace(req.Category),
	)

	switch category {
	case "":
		// No category filter

	case "playstation":
		category = domain.CategoryPlayStation

	case "xbox":
		category = domain.CategoryXbox

	case "nintendo":
		category = domain.CategoryNintendo

	default:
		return nil, pagination.Result{},
			domain.ErrInvalidCategory
	}

	if req.Sort != "created_at" && req.Sort != "name" {
		return nil, pagination.Result{},
			domain.ErrInvalidSort
	}

	if req.Order != "asc" && req.Order != "desc" {
		return nil, pagination.Result{},
			domain.ErrInvalidOrder
	}

	// Prevent integer overflow when calculating offset
	maxInt := int(^uint(0) >> 1)

	if params.Page-1 > maxInt/params.Limit {
		return nil, pagination.Result{},
			domain.ErrInvalidPagination
	}

	filter := domain.PlatformFilter{
		Search:   search,
		Category: category,
		Sort:     req.Sort,
		Order:    req.Order,
		Limit:    params.Limit,
		Offset:   params.Offset(),
	}

	platforms, totalItems, err :=
		s.platformRepo.FindAll(ctx, filter)

	if err != nil {
		return nil, pagination.Result{}, err
	}

	meta := pagination.NewResult(
		params,
		totalItems,
	)

	return platforms, meta, nil
}

func (s *PlatformService) GetPlatformDetail(
	ctx context.Context,
	id int64,
) (*domain.PlatformWithStock, error) {

	if id <= 0 {
		return nil, domain.ErrInvalidPlatformID
	}

	return s.platformRepo.FindByID(ctx, id)
}

func isSupportedCategory(category string) bool {
	switch strings.ToLower(category) {
	case "playstation", "xbox", "nintendo":
		return true
	default:
		return false
	}
}
