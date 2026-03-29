package entity

// Outlet represents a store/branch outlet
type Outlet struct {
	IDField
	Code     string `json:"code" gorm:"size:20;uniqueIndex;not null"`
	Name     string `json:"name" gorm:"size:100;not null"`
	Address  string `json:"address,omitempty" gorm:"type:text"`
	Phone    string `json:"phone,omitempty" gorm:"size:20"`
	Email    string `json:"email,omitempty" gorm:"size:100"`
	Timezone string `json:"timezone" gorm:"size:50;default:'Asia/Jakarta'"`
	Currency string `json:"currency" gorm:"size:3;default:'IDR'"`
	IsActive bool   `json:"is_active" gorm:"default:true"`
	TimestampFields
}
