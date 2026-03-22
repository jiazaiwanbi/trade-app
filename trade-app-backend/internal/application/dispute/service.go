package dispute

import (
	"context"

	disputedomain "github.com/jiazaiwanbi/second-hand-platform/internal/domain/dispute"
)

type OpenInput struct {
	OrderID int64
	BuyerID int64
	Content string
}

type AddMessageInput struct {
	DisputeID int64
	ActorID   int64
	Content   string
}

type ResolveInput struct {
	DisputeID  int64
	AdminID    int64
	Winner     disputedomain.Winner
	Resolution disputedomain.Resolution
}

type Repository interface {
	Open(ctx context.Context, input OpenInput) (disputedomain.Dispute, error)
	GetByID(ctx context.Context, id int64) (disputedomain.Dispute, []disputedomain.Message, error)
	AddMessage(ctx context.Context, message disputedomain.Message) (disputedomain.Message, error)
	ListMine(ctx context.Context, userID int64, page int, pageSize int) ([]disputedomain.Dispute, int, error)
	ListAll(ctx context.Context, page int, pageSize int) ([]disputedomain.Dispute, int, error)
	Resolve(ctx context.Context, dispute disputedomain.Dispute) (disputedomain.Dispute, error)
}

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Open(ctx context.Context, input OpenInput) (disputedomain.Dispute, error) {
	return s.repo.Open(ctx, input)
}

func (s *Service) Get(ctx context.Context, disputeID int64) (disputedomain.Dispute, []disputedomain.Message, error) {
	return s.repo.GetByID(ctx, disputeID)
}

func (s *Service) AddMessage(ctx context.Context, input AddMessageInput) (disputedomain.Message, error) {
	current, _, err := s.repo.GetByID(ctx, input.DisputeID)
	if err != nil {
		return disputedomain.Message{}, err
	}
	message, err := current.AddMessage(input.ActorID, input.Content)
	if err != nil {
		return disputedomain.Message{}, err
	}
	return s.repo.AddMessage(ctx, message)
}

func (s *Service) ListMine(ctx context.Context, userID int64, page int, pageSize int) ([]disputedomain.Dispute, int, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}
	return s.repo.ListMine(ctx, userID, page, pageSize)
}

func (s *Service) ListAll(ctx context.Context, page int, pageSize int) ([]disputedomain.Dispute, int, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}
	return s.repo.ListAll(ctx, page, pageSize)
}

func (s *Service) Resolve(ctx context.Context, input ResolveInput) (disputedomain.Dispute, error) {
	current, _, err := s.repo.GetByID(ctx, input.DisputeID)
	if err != nil {
		return disputedomain.Dispute{}, err
	}
	updated, err := current.Resolve(input.AdminID, input.Winner, input.Resolution)
	if err != nil {
		return disputedomain.Dispute{}, err
	}
	return s.repo.Resolve(ctx, updated)
}
