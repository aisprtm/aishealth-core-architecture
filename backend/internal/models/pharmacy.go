package models

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type MedicineStatus string

const (
	MedicineStatusDraftVerification MedicineStatus = "DRAFT_VERIFICATION"
	MedicineStatusActive            MedicineStatus = "ACTIVE"
)

type LocationClassification string

const (
	LocationClassClinicalDepot    LocationClassification = "CLINICAL_DEPOT"
	LocationClassCommercialOutlet LocationClassification = "COMMERCIAL_OUTLET"
	LocationClassCentralWarehouse LocationClassification = "CENTRAL_WAREHOUSE"
	LocationClassCompoundingRoom  LocationClassification = "COMPOUNDING_ROOM"
)

type Medicine struct {
	ID                  uuid.UUID       `gorm:"type:uuid;primaryKey" json:"id"`
	Code                string          `gorm:"type:varchar(50);not null;index" json:"code"`
	Barcode             string          `gorm:"type:varchar(100);index" json:"barcode"`
	Name                string          `gorm:"type:varchar(255);not null;index" json:"name"`
	ActiveIngredient    string          `gorm:"type:varchar(150);index" json:"active_ingredient"`
	Strength            string          `gorm:"type:varchar(50);index" json:"strength"`
	DosageForm          string          `gorm:"type:varchar(50)" json:"dosage_form"`
	AllergyTags         string          `gorm:"type:text" json:"allergy_tags"`
	DrugClass           string          `gorm:"type:varchar(50);index" json:"drug_class"`
	KfaCode             string          `gorm:"type:varchar(50);index" json:"kfa_code"`
	BpjsCode            string          `gorm:"type:varchar(50);index" json:"bpjs_code"`
	IsFornas            bool            `gorm:"type:boolean;default:false;index" json:"is_fornas"`
	IsFormulariumRS     bool            `gorm:"type:boolean;default:false;index" json:"is_formularium_rs"`
	FornasMaxDose       string          `gorm:"type:varchar(100)" json:"fornas_max_dose"`
	FornasRestriksi     string          `gorm:"type:text" json:"fornas_restriksi"`
	RestrictionRules    datatypes.JSON  `gorm:"type:jsonb;default:'{}'" json:"restriction_rules"`
	IsHospitalOnly      bool            `gorm:"type:boolean;default:false;index" json:"is_hospital_only"`
	RequiresAPJApproval bool            `gorm:"type:boolean;default:false;index" json:"requires_apj_approval"`
	Status              MedicineStatus  `gorm:"type:varchar(30);not null;default:'ACTIVE';index" json:"status"`
	VerifiedBy          *uuid.UUID      `gorm:"type:uuid;index" json:"verified_by,omitempty"`
	VerifiedAt          *time.Time      `gorm:"type:timestamptz" json:"verified_at,omitempty"`
	Stock               int             `gorm:"type:int;not null;default:0" json:"total_stock"`
	MinStock            int             `gorm:"type:int;not null;default:50;index" json:"min_stock"`
	Price               decimal.Decimal `gorm:"type:numeric(15,2);not null;default:0" json:"price"`
	Unit                string          `gorm:"type:varchar(20);not null" json:"unit"`
	Batches             []MedicineBatch `gorm:"foreignKey:MedicineID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;" json:"batches,omitempty"`

	AuditBase
	CreatedAt time.Time      `gorm:"not null" json:"created_at"`
	UpdatedAt time.Time      `gorm:"not null" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

type MedicineBatch struct {
	ID           uuid.UUID       `gorm:"type:uuid;primaryKey" json:"id"`
	MedicineID   uuid.UUID       `gorm:"type:uuid;not null;index;index:idx_batch_fefo_lookup,priority:1" json:"medicine_id"`
	BranchID     uuid.UUID       `gorm:"type:uuid;not null;index" json:"branch_id"`
	Branch       *ClinicBranch   `gorm:"foreignKey:BranchID" json:"branch,omitempty"`
	LocationID   *uuid.UUID      `gorm:"type:uuid;index" json:"location_id,omitempty"`
	Location     string          `gorm:"type:varchar(100);not null;index;index:idx_batch_fefo_lookup,priority:2" json:"location"`
	LocationRack string          `gorm:"type:varchar(100);default:'Front OTC Display';index" json:"location_rack"`
	BatchNumber  string          `gorm:"type:varchar(50);not null;index" json:"batch_number"`
	ExpiredDate  time.Time       `gorm:"not null;index;index:idx_batch_fefo_lookup,priority:3" json:"expired_date"`
	BasePrice    decimal.Decimal `gorm:"type:numeric(15,2);not null;default:0" json:"base_price"`
	Stock        int             `gorm:"type:int;not null;default:0;index" json:"stock"`

	AuditBase
	CreatedAt time.Time      `gorm:"not null" json:"created_at"`
	UpdatedAt time.Time      `gorm:"not null" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

type PharmacyLedger struct {
	ID           uuid.UUID  `gorm:"type:uuid;primaryKey" json:"id"`
	BranchID     *uuid.UUID `gorm:"type:uuid;index" json:"branch_id,omitempty"`
	MedicineID   uuid.UUID  `gorm:"type:uuid;not null;index" json:"medicine_id"`
	BatchID      uuid.UUID  `gorm:"type:uuid;index" json:"batch_id"`
	Location     string     `gorm:"type:varchar(100);not null;index" json:"location"`
	MutationType string     `gorm:"type:varchar(20);not null;index" json:"mutation_type"`
	Quantity     int        `gorm:"type:int;not null" json:"quantity"`
	Balance      int        `gorm:"type:int;not null" json:"balance"`
	ReferenceDoc string     `gorm:"type:varchar(100);index" json:"reference_doc"`
	Notes        string     `gorm:"type:text" json:"notes"`
	OperatorID   *uuid.UUID `gorm:"type:uuid;index" json:"operator_id,omitempty"`
	OperatorName string     `gorm:"type:varchar(100)" json:"operator_name"`
	CreatedAt    time.Time  `gorm:"primaryKey;not null;index:,type:brin" json:"created_at"`
}

type PharmacyLocation struct {
	ID                     uuid.UUID              `gorm:"type:uuid;primaryKey" json:"id"`
	BranchID               *uuid.UUID             `gorm:"type:uuid;index;uniqueIndex:idx_pharmacy_loc_branch_name,where:deleted_at IS NULL" json:"branch_id,omitempty"`
	Branch                 *ClinicBranch          `gorm:"foreignKey:BranchID" json:"branch,omitempty"`
	Name                   string                 `gorm:"type:varchar(100);not null;uniqueIndex:idx_pharmacy_loc_branch_name,where:deleted_at IS NULL" json:"name"`
	Type                   string                 `gorm:"type:varchar(50);not null;default:'DEPO'" json:"type"`
	AllowCashier           bool                   `gorm:"default:false;index" json:"allow_cashier"`
	Classification         LocationClassification `gorm:"type:varchar(50);not null;default:'CLINICAL_DEPOT';index" json:"classification"`
	IsCommercial           bool                   `gorm:"default:false;index" json:"is_commercial"`
	AllowExternalRx        bool                   `gorm:"default:false;index" json:"allow_external_rx"`
	AllowEmergencyTransfer bool                   `gorm:"default:true;index" json:"allow_emergency_transfer"`
	PicPharmacistID        *uuid.UUID             `gorm:"type:uuid;index" json:"pic_pharmacist_id,omitempty"`
	PicPharmacist          *User                  `gorm:"foreignKey:PicPharmacistID" json:"pic_pharmacist,omitempty"`
	CoverageScopes         datatypes.JSON         `gorm:"type:jsonb;default:'[]';index:,type:gin" json:"coverage_scopes"`
	IsActive               bool                   `gorm:"default:true;index" json:"is_active"`

	AuditBase
	CreatedAt time.Time      `gorm:"not null" json:"created_at"`
	UpdatedAt time.Time      `gorm:"not null" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

type InterBranchTransferStatus string

const (
	IBTStatusDraft       InterBranchTransferStatus = "DRAFT"
	IBTStatusApproved    InterBranchTransferStatus = "APPROVED"
	IBTStatusInTransit   InterBranchTransferStatus = "IN_TRANSIT"
	IBTStatusReceived    InterBranchTransferStatus = "RECEIVED"
	IBTStatusDiscrepancy InterBranchTransferStatus = "DISCREPANCY"
	IBTStatusCancelled   InterBranchTransferStatus = "CANCELLED"
)

type InterBranchTransferOrder struct {
	ID                  uuid.UUID                 `gorm:"type:uuid;primaryKey" json:"id"`
	TransferNumber      string                    `gorm:"type:varchar(64);not null;index" json:"transfer_number"`
	SourceBranchID      uuid.UUID                 `gorm:"type:uuid;not null;index" json:"source_branch_id"`
	SourceBranch        *ClinicBranch             `gorm:"foreignKey:SourceBranchID" json:"source_branch,omitempty"`
	SourceLocationID    uuid.UUID                 `gorm:"type:uuid;not null" json:"source_location_id"`
	SourceLocationName  string                    `gorm:"type:varchar(128);not null" json:"source_location_name"`
	DestBranchID        uuid.UUID                 `gorm:"type:uuid;not null;index" json:"dest_branch_id"`
	DestBranch          *ClinicBranch             `gorm:"foreignKey:DestBranchID" json:"dest_branch,omitempty"`
	DestLocationID      uuid.UUID                 `gorm:"type:uuid;not null" json:"dest_location_id"`
	DestLocationName    string                    `gorm:"type:varchar(128);not null" json:"dest_location_name"`
	Status              InterBranchTransferStatus `gorm:"type:varchar(32);default:'DRAFT';not null;index" json:"status"`
	DriverName          string                    `gorm:"type:varchar(128);default:''" json:"driver_name"`
	VehiclePlate        string                    `gorm:"type:varchar(32);default:''" json:"vehicle_plate"`
	ThermalTrackingTemp *float64                  `gorm:"type:numeric(4,2)" json:"thermal_tracking_temp,omitempty"`
	DispatchedAt        *time.Time                `gorm:"type:timestamptz" json:"dispatched_at,omitempty"`
	DispatchedByUserID  *uuid.UUID                `gorm:"type:uuid;index" json:"dispatched_by_user_id,omitempty"`
	DispatchedByName    string                    `gorm:"type:varchar(128);default:''" json:"dispatched_by_name"`
	ReceivedAt          *time.Time                `gorm:"type:timestamptz" json:"received_at,omitempty"`
	ReceivedByUserID    *uuid.UUID                `gorm:"type:uuid;index" json:"received_by_user_id,omitempty"`
	ReceivedByName      string                    `gorm:"type:varchar(128);default:''" json:"received_by_name"`
	Items               []InterBranchTransferItem `gorm:"foreignKey:TransferOrderID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"items"`
	Notes               string                    `gorm:"type:text;default:''" json:"notes"`

	AuditBase
	CreatedAt time.Time      `gorm:"not null" json:"created_at"`
	UpdatedAt time.Time      `gorm:"not null" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

type InterBranchTransferItem struct {
	ID                uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	TransferOrderID   uuid.UUID `gorm:"type:uuid;not null;index" json:"transfer_order_id"`
	MedicineID        uuid.UUID `gorm:"type:uuid;not null;index" json:"medicine_id"`
	MedicineCode      string    `gorm:"type:varchar(50);not null" json:"medicine_code"`
	MedicineName      string    `gorm:"type:varchar(255);not null" json:"medicine_name"`
	Unit              string    `gorm:"type:varchar(20);not null" json:"unit"`
	BatchID           uuid.UUID `gorm:"type:uuid;not null;index" json:"batch_id"`
	BatchNumber       string    `gorm:"type:varchar(50);not null" json:"batch_number"`
	ExpiredDate       time.Time `gorm:"not null" json:"expired_date"`
	RequestedQty      int       `gorm:"type:int;not null;default:0" json:"requested_qty"`
	DispatchedQty     int       `gorm:"type:int;not null;default:0" json:"dispatched_qty"`
	ReceivedQty       int       `gorm:"type:int;not null;default:0" json:"received_qty"`
	DamagedQty        int       `gorm:"type:int;not null;default:0" json:"damaged_qty"`
	DiscrepancyReason string    `gorm:"type:varchar(255);default:''" json:"discrepancy_reason"`

	CreatedAt time.Time `gorm:"not null" json:"created_at"`
	UpdatedAt time.Time `gorm:"not null" json:"updated_at"`
}
