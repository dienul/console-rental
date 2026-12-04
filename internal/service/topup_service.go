package service

import (
	"context"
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
