package db

import (
	"context"
	"database/sql"
	"fmt"
	"frappuccino/pkg/logger"
)

// TransactionManager handles database transactions
type TransactionManager interface {
	WithTransaction(ctx context.Context, fn func(tx *sql.Tx) error) error
	BeginTransaction(ctx context.Context) (*sql.Tx, error)
	CommitTransaction(tx *sql.Tx) error
	RollbackTransaction(tx *sql.Tx) error
}

type transactionManager struct {
	db *DB
}

// NewTransactionManager creates a new transaction manager
func NewTransactionManager(db *DB) TransactionManager {
	return &transactionManager{db: db}
}

// WithTransaction executes a function within a database transaction
func (tm *transactionManager) WithTransaction(ctx context.Context, fn func(tx *sql.Tx) error) error {
	tx, err := tm.BeginTransaction(ctx)
	if err != nil {
		return err
	}

	// Ensure transaction is always handled
	defer func() {
		if p := recover(); p != nil {
			tm.RollbackTransaction(tx)
			panic(p) // Re-throw panic after rollback
		}
	}()

	// Execute the function
	if err := fn(tx); err != nil {
		if rollbackErr := tm.RollbackTransaction(tx); rollbackErr != nil {
			logger.Error("Failed to rollback transaction", "error", rollbackErr)
		}
		return err
	}

	// Commit if everything succeeded
	return tm.CommitTransaction(tx)
}

// BeginTransaction starts a new database transaction
func (tm *transactionManager) BeginTransaction(ctx context.Context) (*sql.Tx, error) {
	tx, err := tm.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %w", err)
	}
	logger.Debug("Transaction started")
	return tx, nil
}

// CommitTransaction commits the transaction
func (tm *transactionManager) CommitTransaction(tx *sql.Tx) error {
	err := tx.Commit()
	if err != nil {
		logger.Error("Failed to commit transaction", "error", err)
		return fmt.Errorf("failed to commit transaction: %w", err)
	}
	logger.Debug("Transaction committed successfully")
	return nil
}

// RollbackTransaction rolls back the transaction
func (tm *transactionManager) RollbackTransaction(tx *sql.Tx) error {
	err := tx.Rollback()
	if err != nil && err != sql.ErrTxDone {
		logger.Error("Failed to rollback transaction", "error", err)
		return fmt.Errorf("failed to rollback transaction: %w", err)
	}
	logger.Debug("Transaction rolled back")
	return nil
}
