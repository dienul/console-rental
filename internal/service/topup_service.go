package service

import (
	"context"
	"game-console-rental/internal/dto"
	"game-console-rental/internal/pagination"
	"strings"
	"unicode/utf8"

	"game-console-rental/internal/domain"
)

type TopupService struct {
	topupRepo domain.TopupRepository
	userRepo  domain.UserRepository
}

func NewTopupService(
	topupRepo domain.TopupRepository,
	userRepo domain.UserRepository,
) *TopupService {

	return &TopupService{
		topupRepo: topupRepo,
		userRepo:  userRepo,
	}
}

func (s *TopupService) CreateTopup(
	ctx context.Context,
	userID int64,
	amount int64,
	senderName string,
	bankName string,
	transferReference string,
) (*domain.Topup, error) {

	// 1. Normalize input
	senderName = strings.TrimSpace(senderName)

	bankName = strings.ToUpper(
		strings.TrimSpace(bankName),
	)

	transferReference = strings.ToUpper(
		strings.TrimSpace(transferReference),
	)

	// 2. Validate input
	if userID <= 0 ||
		amount < domain.MinTopupAmount ||
		amount > domain.MaxTopupAmount ||
		senderName == "" ||
		bankName == "" ||
		transferReference == "" ||
		utf8.RuneCountInString(senderName) > 100 ||
		utf8.RuneCountInString(bankName) > 50 ||
		utf8.RuneCountInString(transferReference) > 100 {

		return nil, domain.ErrInvalidTopupInput
	}

	// 3. Check user existence
	user, err := s.userRepo.FindByID(ctx, userID)

	if err != nil {
		return nil, err
	}

	// 4. Create topup entity
	topup := &domain.Topup{
		UserID:            user.ID,
		Amount:            amount,
		SenderName:        senderName,
		BankName:          bankName,
		TransferReference: transferReference,
		Status:            domain.TopupStatusPending,
		RejectionReason:   nil,
		VerifiedBy:        nil,
		VerifiedAt:        nil,
	}

	// 5. Save topup
	if err := s.topupRepo.Create(
		ctx,
		topup,
	); err != nil {
		return nil, err
	}

	return topup, nil
}

func (s *TopupService) GetCustomerTopups(
	ctx context.Context,
	userID int64,
	req dto.ListCustomerTopupRequest,
) ([]domain.Topup, pagination.Result, error) {

	// 1. Validate authenticated user ID
	if userID <= 0 {
		return nil, pagination.Result{},
			domain.ErrInvalidTopupInput
	}

	// 2. Validate pagination
	params := pagination.Params{
		Page:  req.Page,
		Limit: req.Limit,
	}

	if !params.IsValid() {
		return nil, pagination.Result{},
			domain.ErrInvalidPagination
	}

	// 3. Normalize status
	status := strings.ToLower(
		strings.TrimSpace(req.Status),
	)

	// 4. Validate status
	switch status {
	case "",
		domain.TopupStatusPending,
		domain.TopupStatusApproved,
		domain.TopupStatusRejected:

		// Valid status

	default:
		return nil, pagination.Result{},
			domain.ErrInvalidTopupStatus
	}

	// 5. Validate sort order
	if req.Order != "asc" && req.Order != "desc" {
		return nil, pagination.Result{},
			domain.ErrInvalidOrder
	}

	// 6. Prevent offset overflow
	maxInt := int(^uint(0) >> 1)

	if params.Page-1 > maxInt/params.Limit {
		return nil, pagination.Result{},
			domain.ErrInvalidPagination
	}

	// 7. Build filter
	filter := domain.CustomerTopupFilter{
		UserID: userID,
		Status: status,
		Order:  req.Order,
		Limit:  params.Limit,
		Offset: params.Offset(),
	}

	// 8. Retrieve customer topups
	topups, totalItems, err :=
		s.topupRepo.FindAllByUserID(
			ctx,
			filter,
		)

	if err != nil {
		return nil, pagination.Result{}, err
	}

	// 9. Calculate pagination metadata
	meta := pagination.NewResult(
		params,
		totalItems,
	)

	return topups, meta, nil
}

func (s *TopupService) GetCustomerTopupDetail(
	ctx context.Context,
	userID int64,
	topupID int64,
) (*domain.Topup, error) {

	if userID <= 0 || topupID <= 0 {
		return nil, domain.ErrInvalidTopupInput
	}

	return s.topupRepo.FindByIDAndUserID(
		ctx,
		topupID,
		userID,
	)
}

func (s *TopupService) GetAdminTopups(
	ctx context.Context,
	req dto.ListAdminTopupRequest,
) ([]domain.Topup, pagination.Result, error) {

	// 1. Validate pagination
	params := pagination.Params{
		Page:  req.Page,
		Limit: req.Limit,
	}

	if !params.IsValid() {
		return nil, pagination.Result{},
			domain.ErrInvalidPagination
	}

	// 2. Normalize input
	search := strings.TrimSpace(req.Search)

	status := strings.ToLower(
		strings.TrimSpace(req.Status),
	)

	// 3. Validate status
	switch status {
	case "",
		domain.TopupStatusPending,
		domain.TopupStatusApproved,
		domain.TopupStatusRejected:

		// Valid status

	default:
		return nil, pagination.Result{},
			domain.ErrInvalidTopupStatus
	}

	// 4. Validate sort order
	if req.Order != "asc" && req.Order != "desc" {
		return nil, pagination.Result{},
			domain.ErrInvalidOrder
	}

	// 5. Prevent offset overflow
	maxInt := int(^uint(0) >> 1)

	if params.Page-1 > maxInt/params.Limit {
		return nil, pagination.Result{},
			domain.ErrInvalidPagination
	}

	// 6. Build filter
	filter := domain.AdminTopupFilter{
		Search: search,
		Status: status,
		Order:  req.Order,
		Limit:  params.Limit,
		Offset: params.Offset(),
	}

	// 7. Retrieve all matching topups
	topups, totalItems, err :=
		s.topupRepo.FindAll(ctx, filter)

	if err != nil {
		return nil, pagination.Result{}, err
	}

	// 8. Calculate pagination metadata
	meta := pagination.NewResult(
		params,
		totalItems,
	)

	return topups, meta, nil
}

func (s *TopupService) GetAdminTopupDetail(
	ctx context.Context,
	topupID int64,
) (*domain.Topup, error) {

	if topupID <= 0 {
		return nil, domain.ErrInvalidTopupInput
	}

	return s.topupRepo.FindByID(
		ctx,
		topupID,
	)
}

func (s *TopupService) ApproveTopup(
	ctx context.Context,
	topupID int64,
	adminID int64,
) (*domain.Topup, error) {

	if topupID <= 0 || adminID <= 0 {
		return nil, domain.ErrInvalidTopupInput
	}

	return s.topupRepo.Approve(
		ctx,
		topupID,
		adminID,
	)
}

func (s *TopupService) RejectTopup(
	ctx context.Context,
	topupID int64,
	adminID int64,
	reason string,
) (*domain.Topup, error) {

	reason = strings.TrimSpace(reason)

	if topupID <= 0 ||
		adminID <= 0 ||
		reason == "" ||
		utf8.RuneCountInString(reason) > 500 {

		return nil, domain.ErrInvalidTopupInput
	}

	return s.topupRepo.Reject(
		ctx,
		topupID,
		adminID,
		reason,
	)
}
