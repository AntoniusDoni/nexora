package entity

import (
	"encoding/json"
	"time"
)

// TransactionType represents the type of financial transaction
type TransactionType string

const (
	TransactionTypeSale     TransactionType = "sale"
	TransactionTypePurchase TransactionType = "purchase"
	TransactionTypeExpense  TransactionType = "expense"
	TransactionTypeRefund   TransactionType = "refund"
	TransactionTypeCashIn   TransactionType = "cash_in"
	TransactionTypeCashOut  TransactionType = "cash_out"
)

// TransactionDirection represents money flow direction
type TransactionDirection string

const (
	DirectionIn  TransactionDirection = "in"
	DirectionOut TransactionDirection = "out"
)

// TransactionStatus represents the status of a transaction
type TransactionStatus string

const (
	TransactionStatusPending    TransactionStatus = "pending"
	TransactionStatusCompleted  TransactionStatus = "completed"
	TransactionStatusCanceled   TransactionStatus = "canceled"
	TransactionStatusReconciled TransactionStatus = "reconciled"
)

// FinancialTransaction represents a financial transaction record
type FinancialTransaction struct {
	IDField
	OutletID         string               `json:"outlet_id" gorm:"type:uuid;not null;index"`
	UserID           string               `json:"user_id" gorm:"type:uuid;not null;index"`
	CashSessionID    *string              `json:"cash_session_id,omitempty" gorm:"type:uuid"`
	PaymentMethodID  *string              `json:"payment_method_id,omitempty" gorm:"type:uuid"`
	TransactionNo    string               `json:"transaction_no" gorm:"size:50;uniqueIndex;not null"`
	TransactionDate  time.Time            `json:"transaction_date" gorm:"not null"`
	TransactionType  TransactionType      `json:"transaction_type" gorm:"size:20;not null"`
	Direction        TransactionDirection `json:"direction" gorm:"size:10;not null"`
	Amount           float64              `json:"amount" gorm:"type:decimal(15,2);not null"`
	FeeAmount        float64              `json:"fee_amount" gorm:"type:decimal(15,2);default:0"`
	NetAmount        float64              `json:"net_amount" gorm:"type:decimal(15,2);default:0"`
	BalanceBefore    float64              `json:"balance_before" gorm:"type:decimal(15,2);default:0"`
	BalanceAfter     float64              `json:"balance_after" gorm:"type:decimal(15,2);default:0"`
	ReferenceType    string               `json:"reference_type" gorm:"size:50"`
	ReferenceID      string               `json:"reference_id" gorm:"type:uuid"`
	CounterpartyName string               `json:"counterparty_name,omitempty" gorm:"size:100"`
	Description      string               `json:"description,omitempty" gorm:"type:text"`
	Status           TransactionStatus    `json:"status" gorm:"size:20;default:'pending'"`
	IsReconciled     bool                 `json:"is_reconciled" gorm:"default:false"`
	ReconciledAt     *time.Time           `json:"reconciled_at,omitempty"`
	ReconciledBy     *string              `json:"reconciled_by,omitempty" gorm:"type:uuid"`
	Metadata         json.RawMessage      `json:"metadata,omitempty" gorm:"type:jsonb"`
	TimestampFields

	// Relations
	Outlet        *Outlet        `json:"outlet,omitempty" db:"-"`
	User          *User          `json:"user,omitempty" db:"-"`
	PaymentMethod *PaymentMethod `json:"payment_method,omitempty" db:"-"`
}

// PaymentMethodType represents the type of payment method
type PaymentMethodType string

const (
	PaymentMethodCash     PaymentMethodType = "cash"
	PaymentMethodCard     PaymentMethodType = "card"
	PaymentMethodTransfer PaymentMethodType = "transfer"
	PaymentMethodEWallet  PaymentMethodType = "e_wallet"
	PaymentMethodQRIS     PaymentMethodType = "qris"
)

// PaymentMethod represents a payment method
type PaymentMethod struct {
	IDField
	OutletID      *string           `json:"outlet_id,omitempty" gorm:"type:uuid"`
	Code          string            `json:"code" gorm:"size:20;uniqueIndex;not null"`
	Name          string            `json:"name" gorm:"size:50;not null"`
	Type          PaymentMethodType `json:"type" gorm:"size:20;not null"`
	FeePercentage float64           `json:"fee_percentage" gorm:"type:decimal(5,2);default:0"`
	FeeFixed      float64           `json:"fee_fixed" gorm:"type:decimal(15,2);default:0"`
	IsActive      bool              `json:"is_active" gorm:"default:true"`
	SortOrder     int               `json:"sort_order" gorm:"default:0"`
	Settings      json.RawMessage   `json:"settings,omitempty" gorm:"type:jsonb"`
	TimestampFields
}

// CalculateFee calculates the fee for a given amount
func (pm *PaymentMethod) CalculateFee(amount float64) float64 {
	return (amount * pm.FeePercentage / 100) + pm.FeeFixed
}

// CalculateNetAmount calculates net amount after fee
func (ft *FinancialTransaction) CalculateNetAmount() {
	if ft.Direction == DirectionIn {
		ft.NetAmount = ft.Amount - ft.FeeAmount
	} else {
		ft.NetAmount = ft.Amount + ft.FeeAmount
	}
}
