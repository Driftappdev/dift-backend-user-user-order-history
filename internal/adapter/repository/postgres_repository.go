package repository

import (
	"context"
	"database/sql"
	"time"

	port "dift_userinfo_go/user-order-history/internal/interface/repository"
	"dift_userinfo_go/user-order-history/internal/model"
)

type OrderPostgresRepository struct {
	db *sql.DB
}

var _ port.OrderRepository = (*OrderPostgresRepository)(nil)

func NewOrderPostgresRepository(db *sql.DB) port.OrderRepository {
	return &OrderPostgresRepository{db: db}
}

func (r *OrderPostgresRepository) Save(
	ctx context.Context,
	o model.OrderHistory,
) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	_, err := r.db.ExecContext(ctx, `
INSERT INTO order_history
(order_id,user_id,service_type,service_name,amount,currency,status,description,created_at,updated_at)
VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
ON CONFLICT (order_id)
DO UPDATE SET
user_id=$2,
service_type=$3,
service_name=$4,
amount=$5,
currency=$6,
status=$7,
description=$8,
updated_at=$10
`,
		o.OrderID, o.UserID, o.ServiceType, o.ServiceName,
		o.Amount, o.Currency, o.Status, o.Description,
		o.CreatedAt, o.UpdatedAt,
	)
	return err
}

func (r *OrderPostgresRepository) GetByUserID(
	ctx context.Context,
	userID string,
	limit int32,
	offset int32,
) ([]model.OrderHistory, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	rows, err := r.db.QueryContext(ctx, `
SELECT order_id,user_id,service_type,service_name,amount,currency,status,description,created_at,updated_at
FROM order_history
WHERE user_id=$1
ORDER BY created_at DESC
LIMIT $2 OFFSET $3
`, userID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make([]model.OrderHistory, 0, limit)
	for rows.Next() {
		var o model.OrderHistory
		if err := rows.Scan(
			&o.OrderID,
			&o.UserID,
			&o.ServiceType,
			&o.ServiceName,
			&o.Amount,
			&o.Currency,
			&o.Status,
			&o.Description,
			&o.CreatedAt,
			&o.UpdatedAt,
		); err != nil {
			return nil, err
		}
		result = append(result, o)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return result, nil
}

func (r *OrderPostgresRepository) CountByUserID(
	ctx context.Context,
	userID string,
) (int64, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	var total int64
	if err := r.db.QueryRowContext(
		ctx,
		`SELECT COUNT(*) FROM order_history WHERE user_id = $1`,
		userID,
	).Scan(&total); err != nil {
		return 0, err
	}

	return total, nil
}
