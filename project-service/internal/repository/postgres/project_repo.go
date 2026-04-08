package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tky0065/go-ms-project-service/internal/domain"
	apperrors "github.com/tky0065/go-ms-project-service/internal/errors"
)

type projectRepository struct {
	db *pgxpool.Pool
}

// New returns a postgres-backed ProjectRepository.
func New(db *pgxpool.Pool) *projectRepository {
	return &projectRepository{db: db}
}

func (r *projectRepository) Create(ctx context.Context, p *domain.Project) error {
	query := `
		INSERT INTO projects (id, owner_id, name, description, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`
	_, err := r.db.Exec(ctx, query,
		p.ID, p.OwnerID, p.Name, p.Description, p.Status, p.CreatedAt, p.UpdatedAt,
	)
	return err
}

func (r *projectRepository) GetByID(ctx context.Context, id string) (*domain.Project, error) {
	query := `SELECT id, owner_id, name, description, status, created_at, updated_at
	          FROM projects WHERE id = $1`
	row := r.db.QueryRow(ctx, query, id)
	return scanProject(row)
}

func (r *projectRepository) ListByOwner(ctx context.Context, ownerID string) ([]*domain.Project, error) {
	query := `SELECT id, owner_id, name, description, status, created_at, updated_at
	          FROM projects WHERE owner_id = $1 ORDER BY created_at DESC`
	rows, err := r.db.Query(ctx, query, ownerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var projects []*domain.Project
	for rows.Next() {
		p, err := scanProject(rows)
		if err != nil {
			return nil, err
		}
		projects = append(projects, p)
	}
	return projects, rows.Err()
}

func (r *projectRepository) Update(ctx context.Context, p *domain.Project) error {
	query := `UPDATE projects SET name = $1, description = $2, status = $3, updated_at = $4 WHERE id = $5`
	tag, err := r.db.Exec(ctx, query, p.Name, p.Description, p.Status, time.Now(), p.ID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return apperrors.ErrNotFound
	}
	return nil
}

func (r *projectRepository) Delete(ctx context.Context, id string) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM projects WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return apperrors.ErrNotFound
	}
	return nil
}

// scanProject works with both pgx.Row and pgx.Rows via the RowScanner interface.
func scanProject(row interface {
	Scan(...any) error
}) (*domain.Project, error) {
	p := &domain.Project{}
	err := row.Scan(&p.ID, &p.OwnerID, &p.Name, &p.Description, &p.Status, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.ErrNotFound
		}
		return nil, err
	}
	return p, nil
}
