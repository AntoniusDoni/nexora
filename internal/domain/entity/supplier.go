package entity

// Supplier represents a vendor/supplier for purchasing
type Supplier struct {
	IDField
	Code          string  `json:"code" gorm:"size:50;uniqueIndex;not null"`
	Name          string  `json:"name" gorm:"size:100;not null"`
	Phone         string  `json:"phone,omitempty" gorm:"size:20"`
	Email         string  `json:"email,omitempty" gorm:"size:100"`
	Address       string  `json:"address,omitempty" gorm:"type:text"`
	ContactPerson string  `json:"contact_person,omitempty" gorm:"size:100"`
	PaymentTerms  string  `json:"payment_terms,omitempty" gorm:"size:50"`
	PaymentDays   int     `json:"payment_days" gorm:"default:30"`
	CreditLimit   float64 `json:"credit_limit" gorm:"type:decimal(15,2);default:0"`
	IsActive      bool    `json:"is_active" gorm:"default:true"`
	TimestampFields
}
