package admin

import (
	"context"

	listingdomain "github.com/jiazaiwanbi/second-hand-platform/internal/domain/listing"
	userdomain "github.com/jiazaiwanbi/second-hand-platform/internal/domain/user"
)

type UserRepository interface {
	List(ctx context.Context, page int, pageSize int) ([]userdomain.User, int, error)
	FindByID(ctx context.Context, id int64) (userdomain.User, error)
	UpdateStatus(ctx context.Context, id int64, status userdomain.Status) (userdomain.User, error)
}

type ListingRepository interface {
	ListAll(ctx context.Context, page int, pageSize int) ([]listingdomain.Listing, int, error)
	GetByID(ctx context.Context, id int64) (listingdomain.Listing, error)
	Update(ctx context.Context, listing listingdomain.Listing) (listingdomain.Listing, error)
}

type Service struct {
	users    UserRepository
	listings ListingRepository
}

func NewService(users UserRepository, listings ListingRepository) *Service {
	return &Service{users: users, listings: listings}
}

func (s *Service) ListUsers(ctx context.Context, page int, pageSize int) ([]userdomain.User, int, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}
	return s.users.List(ctx, page, pageSize)
}

func (s *Service) GetUser(ctx context.Context, userID int64) (userdomain.User, error) {
	return s.users.FindByID(ctx, userID)
}

func (s *Service) UpdateUserStatus(ctx context.Context, userID int64, status userdomain.Status) (userdomain.User, error) {
	current, err := s.users.FindByID(ctx, userID)
	if err != nil {
		return userdomain.User{}, err
	}
	if err := current.UpdateStatus(status); err != nil {
		return userdomain.User{}, err
	}
	return s.users.UpdateStatus(ctx, userID, current.Status)
}

func (s *Service) ListListings(ctx context.Context, page int, pageSize int) ([]listingdomain.Listing, int, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}
	return s.listings.ListAll(ctx, page, pageSize)
}

func (s *Service) ApproveListing(ctx context.Context, listingID int64) (listingdomain.Listing, error) {
	current, err := s.listings.GetByID(ctx, listingID)
	if err != nil {
		return listingdomain.Listing{}, err
	}
	updated, err := current.Approve()
	if err != nil {
		return listingdomain.Listing{}, err
	}
	return s.listings.Update(ctx, updated)
}

func (s *Service) RejectListing(ctx context.Context, listingID int64) (listingdomain.Listing, error) {
	current, err := s.listings.GetByID(ctx, listingID)
	if err != nil {
		return listingdomain.Listing{}, err
	}
	updated, err := current.Reject()
	if err != nil {
		return listingdomain.Listing{}, err
	}
	return s.listings.Update(ctx, updated)
}
