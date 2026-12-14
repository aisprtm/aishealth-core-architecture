package models

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type ChartOfAccount struct {
	AccountCode   string `gorm:"primaryKey;type:varchar(20)" json:"account_code"`
	AccountName   string `gorm:"type:varchar(100);not null" json:"account_name"`
	AccountType   string `gorm:"type:varchar(50);not null;index" json:"account_type"`
	NormalBalance string `gorm:"type:varchar(10);not null" json:"normal_balance"`
	IsActive      bool   `gorm:"default:true;index" json:"is_active"`

	AuditBase
	CreatedAt time.Time      `gorm:"not null" json:"created_at"`
	UpdatedAt time.Time      `gorm:"not null" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

type JournalHeader struct {
	ID           uuid.UUID       `gorm:"type:uuid;primaryKey" json:"id"`
	ReferenceDoc string          `gorm:"type:varchar(100);not null;index;index:idx_journal_date_ref,priority:2" json:"reference_doc"`
	JournalDate  time.Time       `gorm:"not null;index;index:idx_journal_date_ref,priority:1" json:"journal_date"`
	Description  string          `gorm:"type:text;not null" json:"description"`
	TotalAmount  decimal.Decimal `gorm:"type:numeric(18,4);not null;default:0" json:"total_amount"`

	AuditBase
	CreatedAt time.Time       `gorm:"not null" json:"created_at"`
	UpdatedAt time.Time       `gorm:"not null" json:"updated_at"`
	DeletedAt gorm.DeletedAt  `gorm:"index" json:"-"`
	Details   []JournalDetail `gorm:"foreignKey:JournalHeaderID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"details"`
}

type JournalDetail struct {
	ID              uuid.UUID       `gorm:"type:uuid;primaryKey" json:"id"`
	JournalHeaderID uuid.UUID       `gorm:"type:uuid;not null;index;index:idx_journal_detail_acc_hdr,priority:2" json:"journal_header_id"`
	AccountCode     string          `gorm:"type:varchar(20);not null;index;index:idx_journal_detail_acc_hdr,priority:1" json:"account_code"`
	Debit           decimal.Decimal `gorm:"type:numeric(18,4);not null;default:0" json:"debit"`
	Credit          decimal.Decimal `gorm:"type:numeric(18,4);not null;default:0" json:"credit"`
	Description     string          `gorm:"type:varchar(255)" json:"description"`

	AuditBase
	CreatedAt time.Time       `gorm:"not null" json:"created_at"`
	UpdatedAt time.Time       `gorm:"not null" json:"updated_at"`
	DeletedAt gorm.DeletedAt  `gorm:"index" json:"-"`
	Account   *ChartOfAccount `gorm:"-" json:"account,omitempty"`
}
