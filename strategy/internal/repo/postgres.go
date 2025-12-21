package repo

import (
	"context"
	"strategy/internal/domain"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresCalculationRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresCalculationRepository(pool *pgxpool.Pool) *PostgresCalculationRepository {
	return &PostgresCalculationRepository{pool: pool}
}
func (r *PostgresCalculationRepository) SaveCalculation(
	ctx context.Context,
	calc domain.StrategyCalculation,
) error {

	const query = `
		INSERT INTO strategy_calculation (
			global_id,
			app_number,
			calculated_at,
			valid_till,
			request_json,
			response_json
		) VALUES ($1, $2, $3, $4, $5, $6)
	`

	_, err := r.pool.Exec(
		ctx,
		query,
		calc.GlobalID,
		calc.AppNumber,
		calc.CalculatedAt,
		calc.ValidTill,
		calc.RequestJSON,
		calc.ResponseJSON,
	)

	return err
}
