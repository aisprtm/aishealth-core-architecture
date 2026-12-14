package database

import (
	"fmt"
	"log"
	"reflect"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"gorm.io/gorm/schema"

	"simrs-backend/internal/config"
	"simrs-backend/internal/models"
)

var DB *gorm.DB

func applyToTarget(val reflect.Value, fn func(reflect.Value)) {
	if !val.IsValid() {
		return
	}

	for val.Kind() == reflect.Ptr || val.Kind() == reflect.Interface {
		if val.IsNil() {
			return
		}
		val = val.Elem()
	}

	switch val.Kind() {
	case reflect.Slice, reflect.Array:
		for i := 0; i < val.Len(); i++ {
			elem := val.Index(i)
			for elem.Kind() == reflect.Ptr || elem.Kind() == reflect.Interface {
				if elem.IsNil() {
					break
				}
				elem = elem.Elem()
			}
			if elem.IsValid() && elem.Kind() == reflect.Struct {
				fn(elem)
			}
		}
	case reflect.Struct:
		fn(val)
	}
}

func RegisterAutoUUIDv7Callback(db *gorm.DB) {
	_ = db.Callback().Create().Before("gorm:create").Register("aishealth:auto_uuidv7", func(d *gorm.DB) {
		applyToTarget(d.Statement.ReflectValue, func(v reflect.Value) {
			f := v.FieldByName("ID")
			if f.IsValid() && f.CanSet() && f.Type() == reflect.TypeOf(uuid.UUID{}) {
				if f.Interface().(uuid.UUID) == uuid.Nil {
					newID, err := uuid.NewV7()
					if err != nil {
						_ = d.AddError(fmt.Errorf("FATAL_UUIDV7_GENERATION: %w", err))
						return
					}
					f.Set(reflect.ValueOf(newID))
				}
			}
		})
	})
}

func RegisterAutoAuditCallback(db *gorm.DB) {
	extractActorID := func(d *gorm.DB) uuid.UUID {
		if val, ok := d.Get("userID"); ok {
			if uid, valid := val.(uuid.UUID); valid && uid != uuid.Nil {
				return uid
			}
			if str, valid := val.(string); valid {
				if parsed, err := uuid.Parse(str); err == nil && parsed != uuid.Nil {
					return parsed
				}
			}
		}
		if d.Statement.Context != nil {
			if val := d.Statement.Context.Value("userID"); val != nil {
				if uid, valid := val.(uuid.UUID); valid && uid != uuid.Nil {
					return uid
				}
				if str, valid := val.(string); valid {
					if parsed, err := uuid.Parse(str); err == nil && parsed != uuid.Nil {
						return parsed
					}
				}
			}
		}
		return uuid.Nil
	}

	_ = db.Callback().Create().Before("gorm:create").Register("aishealth:auto_audit_create", func(d *gorm.DB) {
		actorID := extractActorID(d)
		if actorID == uuid.Nil {
			return
		}

		actorVal := reflect.ValueOf(actorID)
		applyToTarget(d.Statement.ReflectValue, func(v reflect.Value) {
			createdField := v.FieldByName("CreatedBy")
			if createdField.IsValid() && createdField.CanSet() && createdField.Type() == reflect.TypeOf(uuid.UUID{}) {
				if createdField.Interface().(uuid.UUID) == uuid.Nil {
					createdField.Set(actorVal)
				}
			}

			updatedField := v.FieldByName("UpdatedBy")
			if updatedField.IsValid() && updatedField.CanSet() && updatedField.Type() == reflect.TypeOf(uuid.UUID{}) {
				if updatedField.Interface().(uuid.UUID) == uuid.Nil {
					updatedField.Set(actorVal)
				}
			}
		})
	})

	_ = db.Callback().Update().Before("gorm:update").Register("aishealth:auto_audit_update", func(d *gorm.DB) {
		actorID := extractActorID(d)
		if actorID == uuid.Nil {
			return
		}

		actorVal := reflect.ValueOf(actorID)
		applyToTarget(d.Statement.ReflectValue, func(v reflect.Value) {
			updatedField := v.FieldByName("UpdatedBy")
			if updatedField.IsValid() && updatedField.CanSet() && updatedField.Type() == reflect.TypeOf(uuid.UUID{}) {
				updatedField.Set(actorVal)
			}
		})

		if d.Statement.Dest != nil {
			if m, ok := d.Statement.Dest.(map[string]interface{}); ok {
				m["updated_by"] = actorID
			}
		}
	})
}

func Connect(cfg *config.AppConfig) {
	dsn := cfg.Database.DSN
	if dsn == "" {
		log.Fatal("[FATAL] DB_DSN environment variable is empty")
	}

	appMode := cfg.AppMode
	if appMode == "" {
		appMode = "simrs"
	}

	defaultSchema := "simrs"
	if appMode == "apotek" {
		defaultSchema = "apotek"
	} else if appMode == "klinik" {
		defaultSchema = "klinik"
	}

	if !strings.Contains(dsn, "search_path=") {
		dsn = fmt.Sprintf("%s search_path=%s,public", dsn, defaultSchema)
	}

	if !strings.Contains(dsn, "TimeZone=") {
		dsn = fmt.Sprintf("%s TimeZone=UTC", dsn)
	}

	newLogger := logger.New(
		log.New(log.Writer(), "\r\n", log.LstdFlags),
		logger.Config{
			SlowThreshold:             time.Second,
			LogLevel:                  logger.Warn,
			IgnoreRecordNotFoundError: true,
			Colorful:                  true,
		},
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: newLogger,
		NamingStrategy: schema.NamingStrategy{
			TablePrefix:   defaultSchema + ".",
			SingularTable: false,
		},
	})

	if err == nil {
		_ = db.Exec(fmt.Sprintf("SET search_path TO %s, public", defaultSchema)).Error
	}

	if err != nil {
		log.Fatal("[FATAL] Failed to connect to database:", err)
	}

	RegisterAutoUUIDv7Callback(db)
	RegisterAutoAuditCallback(db)

	sqlDB, err := db.DB()
	if err != nil {
		log.Fatal("[FATAL] Failed to retrieve underlying SQL DB:", err)
	}

	maxIdle, _ := strconv.Atoi(cfg.Database.MaxIdleConns)
	if maxIdle == 0 {
		maxIdle = 10
	}
	sqlDB.SetMaxIdleConns(maxIdle)

	maxOpen, _ := strconv.Atoi(cfg.Database.MaxOpenConns)
	if maxOpen == 0 {
		maxOpen = 100
	}
	sqlDB.SetMaxOpenConns(maxOpen)

	maxLifetime, err := time.ParseDuration(cfg.Database.MaxLifetime)
	if err != nil || maxLifetime == 0 {
		maxLifetime = 1 * time.Hour
	}
	sqlDB.SetConnMaxLifetime(maxLifetime)

	maxIdleTime, err := time.ParseDuration(cfg.Database.MaxIdleTime)
	if err != nil || maxIdleTime == 0 {
		maxIdleTime = 30 * time.Minute
	}
	sqlDB.SetConnMaxIdleTime(maxIdleTime)

	DB = db
	fmt.Printf("Database connected: schema=[%s], timezone=[UTC]\n", defaultSchema)
}

func Migrate(cfg *config.AppConfig) error {
	DB.Exec("CREATE EXTENSION IF NOT EXISTS pg_trgm;")
	DB.Exec("CREATE EXTENSION IF NOT EXISTS \"uuid-ossp\";")

	schemas := []string{"simrs", "apotek", "klinik", "hris", "finance"}
	for _, schemaName := range schemas {
		if err := DB.Exec(fmt.Sprintf("CREATE SCHEMA IF NOT EXISTS %s;", schemaName)).Error; err != nil {
			log.Printf("Warning: failed to create schema %s: %v", schemaName, err)
		}
	}

	appMode := cfg.AppMode
	if appMode == "" {
		appMode = "simrs"
	}

	if err := setupPartitionedTables(appMode); err != nil {
		return err
	}

	// Core architectural models included in this public showcase.
	// Full hospital specialty schemas (IBS, Hemodialysis, Casemix, Lab, HRIS) reside in the private enterprise repository.
	coreModels := []interface{}{
		&models.ClinicBranch{},
		&models.TenantProfile{},
		&models.TenantIntegration{},
		&models.Medicine{},
		&models.MedicineBatch{},
		&models.MasterDrugClass{},
		&models.SipnapReport{},
		&models.PharmacyLocation{},
		&models.User{},
		&models.UserSession{},
		&models.WebAuthnCredential{},
		&models.Role{},
		&models.Permission{},
		&models.OutboxEvent{},
		&models.Transaction{},
		&models.TransactionDetail{},
		&models.PharmacyTransaction{},
		&models.PharmacyTransactionDetail{},
		&models.PharmacyTransactionDetailBatch{},
		&models.ChartOfAccount{},
		&models.JournalHeader{},
		&models.JournalDetail{},
		&models.InterBranchTransferOrder{},
		&models.InterBranchTransferItem{},
		&models.Patient{},
		&models.PatientHomeMedication{},
		&models.MedicalRecord{},
		&models.CPPT{},
		&models.SBARHandover{},
		&models.VitalsLog{},
		&models.Prescription{},
		&models.PrescriptionItem{},
		&models.PrescriptionSchedule{},
		&models.IVFluidOrder{},
		&models.Consultation{},
		&models.MasterClinicalScope{},
		&models.ScopeHierarchy{},
		&models.StaffClinicalCredential{},
		&models.Ward{},
		&models.Bed{},
		&models.Room{},
		&models.HallwayNode{},
		&models.HallwayEdge{},
		&models.InpatientAdmission{},
		&models.InpatientQueue{},
	}

	if err := DB.AutoMigrate(coreModels...); err != nil {
		return err
	}

	setupDynamicIndexes(appMode)
	return nil
}

func setupPartitionedTables(appMode string) error {
	schemaPrefix := "simrs"
	if appMode == "apotek" {
		schemaPrefix = "apotek"
	} else if appMode == "klinik" {
		schemaPrefix = "klinik"
	}

	auditDDL := fmt.Sprintf(`
DO $$
DECLARE
    v_relkind CHAR;
BEGIN
    SELECT c.relkind INTO v_relkind
    FROM pg_class c
    JOIN pg_namespace n ON n.oid = c.relnamespace
    WHERE n.nspname = '%[1]s' AND c.relname = 'audit_logs';

    IF v_relkind = 'r' THEN
        EXECUTE 'ALTER TABLE %[1]s.audit_logs RENAME TO audit_logs_legacy';
    END IF;

    IF v_relkind IS NULL OR v_relkind = 'r' THEN
        EXECUTE '
            CREATE TABLE %[1]s.audit_logs (
                id UUID NOT NULL,
                target_table VARCHAR(100) NOT NULL,
                record_id UUID NOT NULL,
                action VARCHAR(50) NOT NULL,
                old_values JSONB DEFAULT ''{}''::jsonb,
                new_values JSONB DEFAULT ''{}''::jsonb,
                description VARCHAR(255),
                changed_by UUID NOT NULL,
                created_at TIMESTAMPTZ NOT NULL,
                PRIMARY KEY (id, created_at)
            ) PARTITION BY RANGE (created_at)
        ';
    END IF;

    EXECUTE 'CREATE TABLE IF NOT EXISTS %[1]s.audit_logs_2025 PARTITION OF %[1]s.audit_logs FOR VALUES FROM (''2025-01-01 00:00:00+00'') TO (''2026-01-01 00:00:00+00'')';
    EXECUTE 'CREATE TABLE IF NOT EXISTS %[1]s.audit_logs_2026 PARTITION OF %[1]s.audit_logs FOR VALUES FROM (''2026-01-01 00:00:00+00'') TO (''2027-01-01 00:00:00+00'')';
    EXECUTE 'CREATE TABLE IF NOT EXISTS %[1]s.audit_logs_2027 PARTITION OF %[1]s.audit_logs FOR VALUES FROM (''2027-01-01 00:00:00+00'') TO (''2028-01-01 00:00:00+00'')';
    EXECUTE 'CREATE TABLE IF NOT EXISTS %[1]s.audit_logs_2028 PARTITION OF %[1]s.audit_logs FOR VALUES FROM (''2028-01-01 00:00:00+00'') TO (''2029-01-01 00:00:00+00'')';
    EXECUTE 'CREATE TABLE IF NOT EXISTS %[1]s.audit_logs_default PARTITION OF %[1]s.audit_logs DEFAULT';

    IF v_relkind = 'r' THEN
        EXECUTE '
            INSERT INTO %[1]s.audit_logs (id, target_table, record_id, action, old_values, new_values, description, changed_by, created_at)
            SELECT id, target_table, record_id, action, old_values, new_values, description, changed_by, COALESCE(created_at, NOW())
            FROM %[1]s.audit_logs_legacy
        ';
        EXECUTE 'DROP TABLE %[1]s.audit_logs_legacy';
    END IF;

    EXECUTE 'CREATE INDEX IF NOT EXISTS idx_%[1]s_audit_target_record ON %[1]s.audit_logs (target_table, record_id)';
    EXECUTE 'CREATE INDEX IF NOT EXISTS idx_%[1]s_audit_record_id ON %[1]s.audit_logs (record_id)';
    EXECUTE 'CREATE INDEX IF NOT EXISTS idx_%[1]s_audit_action ON %[1]s.audit_logs (action)';
    EXECUTE 'CREATE INDEX IF NOT EXISTS idx_%[1]s_audit_changed_by ON %[1]s.audit_logs (changed_by)';
    EXECUTE 'CREATE INDEX IF NOT EXISTS idx_%[1]s_audit_created_brin ON %[1]s.audit_logs USING BRIN (created_at)';
END $$;`, schemaPrefix)

	if err := DB.Exec(auditDDL).Error; err != nil {
		return fmt.Errorf("failed to setup partitioned audit_logs: %w", err)
	}

	ledgerDDL := fmt.Sprintf(`
DO $$
DECLARE
    v_relkind CHAR;
BEGIN
    SELECT c.relkind INTO v_relkind
    FROM pg_class c
    JOIN pg_namespace n ON n.oid = c.relnamespace
    WHERE n.nspname = '%[1]s' AND c.relname = 'pharmacy_ledgers';

    IF v_relkind = 'r' THEN
        EXECUTE 'ALTER TABLE %[1]s.pharmacy_ledgers RENAME TO pharmacy_ledgers_legacy';
    END IF;

    IF v_relkind IS NULL OR v_relkind = 'r' THEN
        EXECUTE '
            CREATE TABLE %[1]s.pharmacy_ledgers (
                id UUID NOT NULL,
                branch_id UUID,
                medicine_id UUID NOT NULL,
                batch_id UUID,
                location VARCHAR(100) NOT NULL,
                mutation_type VARCHAR(20) NOT NULL,
                quantity INT NOT NULL,
                balance INT NOT NULL,
                reference_doc VARCHAR(100),
                notes TEXT,
                operator_id UUID,
                operator_name VARCHAR(100),
                created_at TIMESTAMPTZ NOT NULL,
                PRIMARY KEY (id, created_at)
            ) PARTITION BY RANGE (created_at)
        ';
    END IF;

    EXECUTE 'CREATE TABLE IF NOT EXISTS %[1]s.pharmacy_ledgers_2025 PARTITION OF %[1]s.pharmacy_ledgers FOR VALUES FROM (''2025-01-01 00:00:00+00'') TO (''2026-01-01 00:00:00+00'')';
    EXECUTE 'CREATE TABLE IF NOT EXISTS %[1]s.pharmacy_ledgers_2026 PARTITION OF %[1]s.pharmacy_ledgers FOR VALUES FROM (''2026-01-01 00:00:00+00'') TO (''2027-01-01 00:00:00+00'')';
    EXECUTE 'CREATE TABLE IF NOT EXISTS %[1]s.pharmacy_ledgers_2027 PARTITION OF %[1]s.pharmacy_ledgers FOR VALUES FROM (''2027-01-01 00:00:00+00'') TO (''2028-01-01 00:00:00+00'')';
    EXECUTE 'CREATE TABLE IF NOT EXISTS %[1]s.pharmacy_ledgers_2028 PARTITION OF %[1]s.pharmacy_ledgers FOR VALUES FROM (''2028-01-01 00:00:00+00'') TO (''2029-01-01 00:00:00+00'')';
    EXECUTE 'CREATE TABLE IF NOT EXISTS %[1]s.pharmacy_ledgers_default PARTITION OF %[1]s.pharmacy_ledgers DEFAULT';

    IF v_relkind = 'r' THEN
        EXECUTE '
            INSERT INTO %[1]s.pharmacy_ledgers (id, branch_id, medicine_id, batch_id, location, mutation_type, quantity, balance, reference_doc, notes, operator_id, operator_name, created_at)
            SELECT id, branch_id, medicine_id, batch_id, location, mutation_type, quantity, balance, reference_doc, notes, operator_id, operator_name, COALESCE(created_at, NOW())
            FROM %[1]s.pharmacy_ledgers_legacy
        ';
        EXECUTE 'DROP TABLE %[1]s.pharmacy_ledgers_legacy';
    END IF;

    EXECUTE 'CREATE INDEX IF NOT EXISTS idx_%[1]s_pharmacy_ledgers_branch_id ON %[1]s.pharmacy_ledgers (branch_id)';
    EXECUTE 'CREATE INDEX IF NOT EXISTS idx_%[1]s_pharmacy_ledgers_medicine_id ON %[1]s.pharmacy_ledgers (medicine_id)';
    EXECUTE 'CREATE INDEX IF NOT EXISTS idx_%[1]s_pharmacy_ledgers_batch_id ON %[1]s.pharmacy_ledgers (batch_id)';
    EXECUTE 'CREATE INDEX IF NOT EXISTS idx_%[1]s_pharmacy_ledgers_location ON %[1]s.pharmacy_ledgers (location)';
    EXECUTE 'CREATE INDEX IF NOT EXISTS idx_%[1]s_pharmacy_ledgers_mutation_type ON %[1]s.pharmacy_ledgers (mutation_type)';
    EXECUTE 'CREATE INDEX IF NOT EXISTS idx_%[1]s_pharmacy_ledgers_reference_doc ON %[1]s.pharmacy_ledgers (reference_doc)';
    EXECUTE 'CREATE INDEX IF NOT EXISTS idx_%[1]s_pharmacy_ledgers_operator_id ON %[1]s.pharmacy_ledgers (operator_id)';
    EXECUTE 'CREATE INDEX IF NOT EXISTS idx_%[1]s_pharmacy_ledgers_created_brin ON %[1]s.pharmacy_ledgers USING BRIN (created_at)';
END $$;`, schemaPrefix)

	if err := DB.Exec(ledgerDDL).Error; err != nil {
		return fmt.Errorf("failed to setup partitioned pharmacy_ledgers: %w", err)
	}

	DB.Exec(fmt.Sprintf(`ANALYZE %s.audit_logs;`, schemaPrefix))
	DB.Exec(fmt.Sprintf(`ANALYZE %s.pharmacy_ledgers;`, schemaPrefix))
	return nil
}

func setupDynamicIndexes(appMode string) {
	schemaPrefix := "simrs"
	if appMode == "apotek" {
		schemaPrefix = "apotek"
	} else if appMode == "klinik" {
		schemaPrefix = "klinik"
	}

	partialIndexes := []string{
		fmt.Sprintf(`CREATE UNIQUE INDEX IF NOT EXISTS idx_%s_users_email_unique ON %s.users (email) WHERE deleted_at IS NULL;`, schemaPrefix, schemaPrefix),
		fmt.Sprintf(`CREATE UNIQUE INDEX IF NOT EXISTS idx_%s_roles_name_unique ON %s.roles (name) WHERE deleted_at IS NULL;`, schemaPrefix, schemaPrefix),
		fmt.Sprintf(`CREATE UNIQUE INDEX IF NOT EXISTS idx_%s_clinic_branches_code_unique ON %s.clinic_branches (code) WHERE deleted_at IS NULL;`, schemaPrefix, schemaPrefix),
		fmt.Sprintf(`CREATE UNIQUE INDEX IF NOT EXISTS idx_%s_master_drug_classes_code_unique ON %s.master_drug_classes (code) WHERE deleted_at IS NULL;`, schemaPrefix, schemaPrefix),
		fmt.Sprintf(`CREATE INDEX IF NOT EXISTS idx_%s_medicine_batches_fefo_scan ON %s.medicine_batches (branch_id, medicine_id, expired_date ASC, stock DESC) WHERE deleted_at IS NULL AND stock > 0;`, schemaPrefix, schemaPrefix),
		fmt.Sprintf(`CREATE INDEX IF NOT EXISTS idx_%s_pharmacy_ledgers_burn_rate ON %s.pharmacy_ledgers (branch_id, medicine_id, mutation_type, created_at) WHERE mutation_type IN ('DISPENSE', 'POS_SALE', 'OUT');`, schemaPrefix, schemaPrefix),
		fmt.Sprintf(`CREATE UNIQUE INDEX IF NOT EXISTS idx_%s_medicines_code_unique ON %s.medicines (code) WHERE deleted_at IS NULL;`, schemaPrefix, schemaPrefix),
		fmt.Sprintf(`CREATE UNIQUE INDEX IF NOT EXISTS idx_%s_medicines_barcode_unique ON %s.medicines (barcode) WHERE deleted_at IS NULL AND barcode != '';`, schemaPrefix, schemaPrefix),
		fmt.Sprintf(`CREATE UNIQUE INDEX IF NOT EXISTS idx_%s_pharmacy_locations_branch_name_unique ON %s.pharmacy_locations (branch_id, name) WHERE deleted_at IS NULL;`, schemaPrefix, schemaPrefix),
		fmt.Sprintf(`CREATE UNIQUE INDEX IF NOT EXISTS idx_%s_transactions_invoice_unique ON %s.transactions (invoice_number) WHERE deleted_at IS NULL;`, schemaPrefix, schemaPrefix),
		fmt.Sprintf(`CREATE UNIQUE INDEX IF NOT EXISTS idx_%s_pharmacy_tx_invoice_unique ON %s.pharmacy_transactions (invoice_number) WHERE deleted_at IS NULL;`, schemaPrefix, schemaPrefix),
		fmt.Sprintf(`CREATE UNIQUE INDEX IF NOT EXISTS idx_%s_journal_headers_ref_unique ON %s.journal_headers (reference_doc) WHERE deleted_at IS NULL;`, schemaPrefix, schemaPrefix),
	}

	for _, idxQuery := range partialIndexes {
		DB.Exec(idxQuery)
	}

	DB.Exec(fmt.Sprintf(`CREATE INDEX IF NOT EXISTS idx_%s_medicines_name_trgm ON %s.medicines USING GIN (name gin_trgm_ops);`, schemaPrefix, schemaPrefix))
	DB.Exec(fmt.Sprintf(`CREATE INDEX IF NOT EXISTS idx_%s_medicines_ingredient_trgm ON %s.medicines USING GIN (active_ingredient gin_trgm_ops);`, schemaPrefix, schemaPrefix))

	chkVitalsQuery := fmt.Sprintf(`
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'chk_%s_medrec_vitals_valid') THEN
        ALTER TABLE %s.medical_records 
        ADD CONSTRAINT chk_%s_medrec_vitals_valid 
        CHECK (
            sys >= 0 AND dia >= 0 AND hr >= 0 AND temp >= 0 AND 
            rr >= 0 AND sp_o2 >= 0 AND sp_o2 <= 100 AND 
            height >= 0 AND weight >= 0 AND pain_score >= 0 AND pain_score <= 10
        );
    END IF;
END $$;`, schemaPrefix, schemaPrefix, schemaPrefix)
	DB.Exec(chkVitalsQuery)
}
