package database

import (
	"context"

	"gorm.io/gorm"
)

type txKey struct{}

// TransactionManager handles database transactions
type TransactionManager struct {
	db *gorm.DB
}

// NewTransactionManager creates a new TransactionManager
func NewTransactionManager(db *gorm.DB) *TransactionManager {
	return &TransactionManager{db: db}
}

// WithTransaction executes fn within a transaction
func (tm *TransactionManager) WithTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	tx := tm.db.WithContext(ctx).Begin()
	if tx.Error != nil {
		return tx.Error
	}

	// Store transaction in context
	ctx = context.WithValue(ctx, txKey{}, tx)

	if err := fn(ctx); err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit().Error
}

// GetTx retrieves transaction from context, or returns the original DB
func GetTx(ctx context.Context, db *gorm.DB) *gorm.DB {
	if tx, ok := ctx.Value(txKey{}).(*gorm.DB); ok {
		return tx
	}
	return db.WithContext(ctx)
}

// DB returns the underlying gorm.DB
func (tm *TransactionManager) DB() *gorm.DB {
	return tm.db
}
