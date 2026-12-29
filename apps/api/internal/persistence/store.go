package persistence

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
)

type Store struct{ db *gorm.DB }

func New(db *gorm.DB) Store { return Store{db: db} }

type TenantTx struct {
	db             *gorm.DB
	organizationID string
}

// InTenantTransaction supplies a tenant-bound transaction, without exposing raw DB writes.
func (s Store) InTenantTransaction(ctx context.Context, organizationID string, fn func(*TenantTx) error) error {
	if organizationID == "" {
		return errors.New("organization ID is required")
	}
	return MapDBError(s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return fn(&TenantTx{db: tx, organizationID: organizationID})
	}))
}

func (tx *TenantTx) FindingByID(id string) (Finding, error) {
	var finding Finding
	err := tx.db.Where("organization_id = ? AND id = ?", tx.organizationID, id).First(&finding).Error
	return finding, MapDBError(err)
}

// AssignedFindingByID restricts a developer's finding context to an assigned task.
func (tx *TenantTx) AssignedFindingByID(id, assigneeID string) (Finding, error) {
	var finding Finding
	err := tx.db.Where("organization_id = ? AND id = ? AND EXISTS (SELECT 1 FROM remediation_tasks t WHERE t.organization_id = findings.organization_id AND t.finding_id = findings.id AND t.assignee_id = ?)", tx.organizationID, id, assigneeID).First(&finding).Error
	return finding, MapDBError(err)
}

type DBErrorKind string

const (
	Conflict     DBErrorKind = "conflict"
	InvalidLink  DBErrorKind = "invalid_link"
	InvalidValue DBErrorKind = "invalid_value"
	MissingValue DBErrorKind = "missing_value"
	NotFound     DBErrorKind = "not_found"
	Retryable    DBErrorKind = "retryable"
)

type DBError struct {
	Kind       DBErrorKind
	Constraint string
	Cause      error
}

func (e *DBError) Error() string { return fmt.Sprintf("database %s", e.Kind) }
func (e *DBError) Unwrap() error { return e.Cause }

func MapDBError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return &DBError{Kind: NotFound, Cause: err}
	}
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		return err
	}
	kind := DBErrorKind("")
	switch pgErr.Code {
	case "23505":
		kind = Conflict
	case "23503":
		kind = InvalidLink
	case "23514":
		kind = InvalidValue
	case "23502":
		kind = MissingValue
	case "40001", "40P01":
		kind = Retryable
	default:
		return err
	}
	return &DBError{Kind: kind, Constraint: pgErr.ConstraintName, Cause: err}
}
