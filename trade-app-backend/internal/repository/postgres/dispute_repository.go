package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	disputeapp "github.com/jiazaiwanbi/second-hand-platform/internal/application/dispute"
	disputedomain "github.com/jiazaiwanbi/second-hand-platform/internal/domain/dispute"
	orderdomain "github.com/jiazaiwanbi/second-hand-platform/internal/domain/order"
)

type DisputeRepository struct {
	pool *pgxpool.Pool
}

func NewDisputeRepository(pool *pgxpool.Pool) *DisputeRepository {
	return &DisputeRepository{pool: pool}
}

func (r *DisputeRepository) Open(ctx context.Context, input disputeapp.OpenInput) (disputedomain.Dispute, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return disputedomain.Dispute{}, fmt.Errorf("begin open dispute tx: %w", err)
	}
	defer tx.Rollback(ctx)

	order, err := scanOrder(tx.QueryRow(ctx, `
		SELECT id, listing_id, buyer_id, seller_id, status, created_at, updated_at
		FROM orders
		WHERE id = $1
		FOR UPDATE
	`, input.OrderID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return disputedomain.Dispute{}, orderdomain.ErrOrderNotFound
		}
		return disputedomain.Dispute{}, fmt.Errorf("get order for dispute: %w", err)
	}

	updatedOrder, err := order.OpenDispute(input.BuyerID)
	if err != nil {
		return disputedomain.Dispute{}, err
	}

	dispute, message, err := disputedomain.New(order.ID, order.BuyerID, order.SellerID, input.Content)
	if err != nil {
		return disputedomain.Dispute{}, err
	}

	created, err := scanDispute(tx.QueryRow(ctx, `
		INSERT INTO disputes (order_id, buyer_id, seller_id, status)
		VALUES ($1, $2, $3, $4)
		RETURNING id, order_id, buyer_id, seller_id, status, winner, resolution, created_at, updated_at, resolved_at, resolved_by
	`, dispute.OrderID, dispute.BuyerID, dispute.SellerID, dispute.Status))
	if err != nil {
		if isDisputeUniqueViolation(err) {
			return disputedomain.Dispute{}, disputedomain.ErrDisputeAlreadyExists
		}
		return disputedomain.Dispute{}, fmt.Errorf("insert dispute: %w", err)
	}
	message.DisputeID = created.ID
	if _, err := insertDisputeMessageTx(ctx, tx, message); err != nil {
		return disputedomain.Dispute{}, err
	}

	if _, err := scanOrder(tx.QueryRow(ctx, `
		UPDATE orders
		SET status = $2, updated_at = NOW()
		WHERE id = $1
		RETURNING id, listing_id, buyer_id, seller_id, status, created_at, updated_at
	`, updatedOrder.ID, updatedOrder.Status)); err != nil {
		return disputedomain.Dispute{}, fmt.Errorf("update order disputed status: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return disputedomain.Dispute{}, fmt.Errorf("commit open dispute tx: %w", err)
	}
	return created, nil
}

func (r *DisputeRepository) GetByID(ctx context.Context, id int64) (disputedomain.Dispute, []disputedomain.Message, error) {
	dispute, err := scanDispute(r.pool.QueryRow(ctx, `
		SELECT id, order_id, buyer_id, seller_id, status, winner, resolution, created_at, updated_at, resolved_at, resolved_by
		FROM disputes
		WHERE id = $1
	`, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return disputedomain.Dispute{}, nil, disputedomain.ErrDisputeNotFound
		}
		return disputedomain.Dispute{}, nil, fmt.Errorf("get dispute: %w", err)
	}

	rows, err := r.pool.Query(ctx, `
		SELECT id, dispute_id, sender_id, sender_role, content, created_at
		FROM dispute_messages
		WHERE dispute_id = $1
		ORDER BY created_at ASC, id ASC
	`, id)
	if err != nil {
		return disputedomain.Dispute{}, nil, fmt.Errorf("list dispute messages: %w", err)
	}
	defer rows.Close()

	messages := make([]disputedomain.Message, 0)
	for rows.Next() {
		message, err := scanDisputeMessage(rows)
		if err != nil {
			return disputedomain.Dispute{}, nil, fmt.Errorf("scan dispute message: %w", err)
		}
		messages = append(messages, message)
	}
	if err := rows.Err(); err != nil {
		return disputedomain.Dispute{}, nil, fmt.Errorf("iterate dispute messages: %w", err)
	}

	return dispute, messages, nil
}

func (r *DisputeRepository) AddMessage(ctx context.Context, message disputedomain.Message) (disputedomain.Message, error) {
	return insertDisputeMessageTx(ctx, r.pool, message)
}

func (r *DisputeRepository) ListMine(ctx context.Context, userID int64, page int, pageSize int) ([]disputedomain.Dispute, int, error) {
	var total int
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM disputes WHERE buyer_id = $1 OR seller_id = $1`, userID).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count my disputes: %w", err)
	}
	return r.listByQuery(ctx, `
		SELECT id, order_id, buyer_id, seller_id, status, winner, resolution, created_at, updated_at, resolved_at, resolved_by
		FROM disputes
		WHERE buyer_id = $1 OR seller_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`, []any{userID, pageSize, (page - 1) * pageSize}, total)
}

func (r *DisputeRepository) ListAll(ctx context.Context, page int, pageSize int) ([]disputedomain.Dispute, int, error) {
	var total int
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM disputes`).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count disputes: %w", err)
	}
	return r.listByQuery(ctx, `
		SELECT id, order_id, buyer_id, seller_id, status, winner, resolution, created_at, updated_at, resolved_at, resolved_by
		FROM disputes
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`, []any{pageSize, (page - 1) * pageSize}, total)
}

func (r *DisputeRepository) Resolve(ctx context.Context, dispute disputedomain.Dispute) (disputedomain.Dispute, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return disputedomain.Dispute{}, fmt.Errorf("begin resolve dispute tx: %w", err)
	}
	defer tx.Rollback(ctx)

	order, err := scanOrder(tx.QueryRow(ctx, `
		SELECT id, listing_id, buyer_id, seller_id, status, created_at, updated_at
		FROM orders
		WHERE id = $1
		FOR UPDATE
	`, dispute.OrderID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return disputedomain.Dispute{}, orderdomain.ErrOrderNotFound
		}
		return disputedomain.Dispute{}, fmt.Errorf("get order for resolve dispute: %w", err)
	}

	var updatedOrder orderdomain.Order
	switch *dispute.Winner {
	case disputedomain.WinnerBuyer:
		updatedOrder, err = order.ResolveForBuyerWin()
	case disputedomain.WinnerSeller:
		updatedOrder, err = order.ResolveForSellerWin()
	default:
		err = disputedomain.ErrInvalidDisputeResolution
	}
	if err != nil {
		return disputedomain.Dispute{}, err
	}

	resolved, err := scanDispute(tx.QueryRow(ctx, `
		UPDATE disputes
		SET status = $2, winner = $3, resolution = $4, updated_at = NOW(), resolved_at = $5, resolved_by = $6
		WHERE id = $1
		RETURNING id, order_id, buyer_id, seller_id, status, winner, resolution, created_at, updated_at, resolved_at, resolved_by
	`, dispute.ID, dispute.Status, dispute.Winner, dispute.Resolution, dispute.ResolvedAt, dispute.ResolvedBy))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return disputedomain.Dispute{}, disputedomain.ErrDisputeNotFound
		}
		return disputedomain.Dispute{}, fmt.Errorf("update dispute resolve status: %w", err)
	}

	if _, err := scanOrder(tx.QueryRow(ctx, `
		UPDATE orders
		SET status = $2, updated_at = NOW()
		WHERE id = $1
		RETURNING id, listing_id, buyer_id, seller_id, status, created_at, updated_at
	`, updatedOrder.ID, updatedOrder.Status)); err != nil {
		return disputedomain.Dispute{}, fmt.Errorf("update order from dispute resolution: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return disputedomain.Dispute{}, fmt.Errorf("commit resolve dispute tx: %w", err)
	}
	return resolved, nil
}

func insertDisputeMessageTx(ctx context.Context, querier interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}, message disputedomain.Message) (disputedomain.Message, error) {
	inserted, err := scanDisputeMessage(querier.QueryRow(ctx, `
		INSERT INTO dispute_messages (dispute_id, sender_id, sender_role, content)
		VALUES ($1, $2, $3, $4)
		RETURNING id, dispute_id, sender_id, sender_role, content, created_at
	`, message.DisputeID, message.SenderID, message.SenderRole, message.Content))
	if err != nil {
		return disputedomain.Message{}, fmt.Errorf("insert dispute message: %w", err)
	}
	return inserted, nil
}

func (r *DisputeRepository) listByQuery(ctx context.Context, query string, args []any, total int) ([]disputedomain.Dispute, int, error) {
	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("list disputes: %w", err)
	}
	defer rows.Close()

	items := make([]disputedomain.Dispute, 0)
	for rows.Next() {
		item, err := scanDispute(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("scan dispute: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate disputes: %w", err)
	}
	return items, total, nil
}

func scanDispute(row interface{ Scan(dest ...any) error }) (disputedomain.Dispute, error) {
	var dispute disputedomain.Dispute
	var status string
	var winner *string
	var resolution *string
	var createdAt time.Time
	var updatedAt time.Time
	var resolvedAt *time.Time
	var resolvedBy *int64
	if err := row.Scan(&dispute.ID, &dispute.OrderID, &dispute.BuyerID, &dispute.SellerID, &status, &winner, &resolution, &createdAt, &updatedAt, &resolvedAt, &resolvedBy); err != nil {
		return disputedomain.Dispute{}, err
	}
	dispute.Status = disputedomain.Status(status)
	if winner != nil {
		parsedWinner := disputedomain.Winner(*winner)
		dispute.Winner = &parsedWinner
	}
	if resolution != nil {
		parsedResolution := disputedomain.Resolution(*resolution)
		dispute.Resolution = &parsedResolution
	}
	dispute.CreatedAt = createdAt
	dispute.UpdatedAt = updatedAt
	dispute.ResolvedAt = resolvedAt
	dispute.ResolvedBy = resolvedBy
	return dispute, nil
}

func scanDisputeMessage(row interface{ Scan(dest ...any) error }) (disputedomain.Message, error) {
	var message disputedomain.Message
	var senderRole string
	var createdAt time.Time
	if err := row.Scan(&message.ID, &message.DisputeID, &message.SenderID, &senderRole, &message.Content, &createdAt); err != nil {
		return disputedomain.Message{}, err
	}
	message.SenderRole = disputedomain.SenderRole(senderRole)
	message.CreatedAt = createdAt
	return message, nil
}

func isDisputeUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
