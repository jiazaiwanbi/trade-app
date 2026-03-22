package dispute

import (
	"errors"
	"strings"
	"time"
)

var (
	ErrDisputeNotFound          = errors.New("dispute not found")
	ErrDisputeAlreadyExists     = errors.New("dispute already exists")
	ErrInvalidDisputeContent    = errors.New("invalid dispute content")
	ErrInvalidDisputeResolution = errors.New("invalid dispute resolution")
	ErrDisputeForbidden         = errors.New("forbidden")
	ErrDisputeClosed            = errors.New("dispute already resolved")
)

type Status string

type Winner string

type Resolution string

type SenderRole string

const (
	StatusOpen     Status = "open"
	StatusResolved Status = "resolved"

	WinnerBuyer  Winner = "buyer"
	WinnerSeller Winner = "seller"

	ResolutionDirectRefund   Resolution = "direct_refund"
	ResolutionReturnRefund   Resolution = "return_and_refund"
	ResolutionInvalidDispute Resolution = "invalid"

	SenderRoleBuyer  SenderRole = "buyer"
	SenderRoleSeller SenderRole = "seller"
	SenderRoleAdmin  SenderRole = "admin"
)

type Dispute struct {
	ID         int64
	OrderID    int64
	BuyerID    int64
	SellerID   int64
	Status     Status
	Winner     *Winner
	Resolution *Resolution
	CreatedAt  time.Time
	UpdatedAt  time.Time
	ResolvedAt *time.Time
	ResolvedBy *int64
}

type Message struct {
	ID         int64
	DisputeID  int64
	SenderID   int64
	SenderRole SenderRole
	Content    string
	CreatedAt  time.Time
}

func New(orderID int64, buyerID int64, sellerID int64, content string) (Dispute, Message, error) {
	content = strings.TrimSpace(content)
	if orderID <= 0 || buyerID <= 0 || sellerID <= 0 || content == "" {
		return Dispute{}, Message{}, ErrInvalidDisputeContent
	}
	return Dispute{
			OrderID:  orderID,
			BuyerID:  buyerID,
			SellerID: sellerID,
			Status:   StatusOpen,
		}, Message{
			SenderID:   buyerID,
			SenderRole: SenderRoleBuyer,
			Content:    content,
		}, nil
}

func (d Dispute) AddMessage(actorID int64, content string) (Message, error) {
	if d.Status != StatusOpen {
		return Message{}, ErrDisputeClosed
	}
	content = strings.TrimSpace(content)
	if content == "" {
		return Message{}, ErrInvalidDisputeContent
	}
	var senderRole SenderRole
	switch actorID {
	case d.BuyerID:
		senderRole = SenderRoleBuyer
	case d.SellerID:
		senderRole = SenderRoleSeller
	default:
		return Message{}, ErrDisputeForbidden
	}
	return Message{DisputeID: d.ID, SenderID: actorID, SenderRole: senderRole, Content: content}, nil
}

func (d Dispute) Resolve(adminID int64, winner Winner, resolution Resolution) (Dispute, error) {
	if adminID <= 0 {
		return Dispute{}, ErrDisputeForbidden
	}
	if d.Status != StatusOpen {
		return Dispute{}, ErrDisputeClosed
	}
	if !isValidResolution(winner, resolution) {
		return Dispute{}, ErrInvalidDisputeResolution
	}
	now := time.Now().UTC()
	updated := d
	updated.Status = StatusResolved
	updated.Winner = &winner
	updated.Resolution = &resolution
	updated.ResolvedAt = &now
	updated.ResolvedBy = &adminID
	return updated, nil
}

func isValidResolution(winner Winner, resolution Resolution) bool {
	switch winner {
	case WinnerBuyer:
		return resolution == ResolutionDirectRefund || resolution == ResolutionReturnRefund
	case WinnerSeller:
		return resolution == ResolutionInvalidDispute
	default:
		return false
	}
}
