package pharmacy

import (
	"cmp"
	"context"
	"errors"
	"math"
	"regexp"
	"slices"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"simrs-backend/internal/constants"
	sysErrors "simrs-backend/internal/errors"
	"simrs-backend/internal/models"
	"simrs-backend/internal/utils"
)

type MedicineRepository interface {
	Create(ctx context.Context, medicine *models.Medicine) error
	Update(ctx context.Context, medicine *models.Medicine) error
	FindByID(ctx context.Context, id uuid.UUID) (*models.Medicine, error)
	FindByCode(ctx context.Context, code string) (*models.Medicine, error)
	FindByBarcode(ctx context.Context, barcode string, locations []string) (*models.Medicine, error)
	FindPaginated(ctx context.Context, search, drugClass, allergyClass, location, statusFilter string, filterCritical bool, page, limit int, sortBy, sortDir string) ([]models.Medicine, int64, error)
	SmartSearch(ctx context.Context, query string, locations []string, retailOnly bool) ([]MedicineSearchDTO, error)
	FindSubstitutes(ctx context.Context, activeIngredient, strength string, excludeID uuid.UUID) ([]MedicineSubstituteDTO, error)
	GetRegionalStock(ctx context.Context, medCode string, originBranchID uuid.UUID) ([]RegionalStockItemDTO, error)
	BatchCreate(ctx context.Context, medicines []models.Medicine) error
	BatchUpdate(ctx context.Context, medicines []models.Medicine) error
	BatchUpdateAIEnrichment(ctx context.Context, medicines []models.Medicine) error
	Sync(ctx context.Context, medicines []models.Medicine) error
	GetRequiringAISync(ctx context.Context, limit int) ([]models.Medicine, error)
	InsertOutbox(ctx context.Context, event *models.OutboxEvent) error
}

type medicineRepository struct {
	db *gorm.DB
}

func NewMedicineRepository(db *gorm.DB) MedicineRepository {
	return &medicineRepository{db: db}
}

func calculateHaversineKM(lat1, lon1, lat2, lon2 float64) float64 {
	if (lat1 == 0 && lon1 == 0) || (lat2 == 0 && lon2 == 0) {
		return 0
	}
	const earthRadiusKM = 6371.0

	dLat := (lat2 - lat1) * (math.Pi / 180.0)
	dLon := (lon2 - lon1) * (math.Pi / 180.0)

	rLat1 := lat1 * (math.Pi / 180.0)
	rLat2 := lat2 * (math.Pi / 180.0)

	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Sin(dLon/2)*math.Sin(dLon/2)*math.Cos(rLat1)*math.Cos(rLat2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

	return math.Round((earthRadiusKM*c)*10) / 10
}

func (r *medicineRepository) Create(ctx context.Context, medicine *models.Medicine) error {
	return r.db.WithContext(ctx).Create(medicine).Error
}

func (r *medicineRepository) Update(ctx context.Context, medicine *models.Medicine) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		medicine.UpdatedAt = utils.NowUTC()

		return tx.Session(&gorm.Session{}).
			Model(&models.Medicine{}).
			Where("id = ? AND deleted_at IS NULL", medicine.ID).
			Select(
				"name", "code", "barcode", "active_ingredient", "strength", "dosage_form",
				"allergy_tags", "drug_class", "kfa_code", "bpjs_code", "is_fornas",
				"is_formularium_rs", "fornas_max_dose", "fornas_restriksi", "restriction_rules",
				"status", "verified_by", "verified_at", "price", "unit", "updated_by", "updated_at",
			).
			Updates(medicine).Error
	})
}

func (r *medicineRepository) FindByID(ctx context.Context, id uuid.UUID) (*models.Medicine, error) {
	var medicine models.Medicine
	query := r.db.WithContext(ctx)

	if bIDVal := ctx.Value("branchID"); bIDVal != nil {
		if bID, ok := bIDVal.(uuid.UUID); ok && bID != uuid.Nil {
			query = query.Preload("Batches", "branch_id = ? AND deleted_at IS NULL", bID)
		} else {
			query = query.Preload("Batches", "deleted_at IS NULL")
		}
	} else {
		query = query.Preload("Batches", "deleted_at IS NULL")
	}

	err := query.First(&medicine, "id = ? AND deleted_at IS NULL", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, sysErrors.ErrNotFound
		}
		return nil, err
	}
	return &medicine, nil
}

func (r *medicineRepository) FindByCode(ctx context.Context, code string) (*models.Medicine, error) {
	var medicine models.Medicine
	err := r.db.WithContext(ctx).First(&medicine, "code = ? AND deleted_at IS NULL", code).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, sysErrors.ErrNotFound
		}
		return nil, err
	}
	return &medicine, nil
}

func (r *medicineRepository) FindByBarcode(ctx context.Context, barcode string, locations []string) (*models.Medicine, error) {
	var medicine models.Medicine
	query := r.db.WithContext(ctx).Preload("Batches", "location IN ? AND deleted_at IS NULL", locations)
	if err := query.Where("barcode = ? AND deleted_at IS NULL", barcode).First(&medicine).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, sysErrors.ErrNotFound
		}
		return nil, err
	}
	return &medicine, nil
}

func (r *medicineRepository) FindPaginated(ctx context.Context, search, drugClass, allergyClass, location, statusFilter string, filterCritical bool, page, limit int, sortBy, sortDir string) ([]models.Medicine, int64, error) {
	medicines := make([]models.Medicine, 0)
	var total int64
	query := r.db.WithContext(ctx).Model(&models.Medicine{}).Where("deleted_at IS NULL").Preload("Batches", "deleted_at IS NULL")

	if search != "" {
		query = query.Scopes(utils.FuzzySearch(search, "name", "code", "active_ingredient"))
	}
	if drugClass != "" && drugClass != "ALL" {
		query = query.Where("drug_class = ?", drugClass)
	}

	if allergyClass != "" && allergyClass != "ALL" {
		query = query.Where("allergy_tags ILIKE ?", "%"+strings.TrimSpace(allergyClass)+"%")
	}

	if location != "" && location != "ALL" {
		query = query.Joins("JOIN medicine_batches mb_loc ON mb_loc.medicine_id = medicines.id AND mb_loc.deleted_at IS NULL AND mb_loc.location = ?", location).Distinct()
	}

	if statusFilter != "" && statusFilter != "ALL" {
		query = query.Where("status = ?", statusFilter)
	}
	if filterCritical {
		query = query.Where("stock <= (COALESCE(NULLIF(min_stock, 0), 50) * 2)")
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	offset := (page - 1) * limit

	validColumns := map[string]bool{
		"code":              true,
		"name":              true,
		"active_ingredient": true,
		"is_fornas":         true,
		"allergy_tags":      true,
		"stock":             true,
		"price":             true,
		"created_at":        true,
	}

	if validColumns[sortBy] {
		if sortDir != "asc" && sortDir != "desc" {
			sortDir = "asc"
		}
		query = query.Order(sortBy + " " + sortDir)
	} else {
		query = query.Order("name ASC")
	}

	if err := query.Limit(limit).Offset(offset).Find(&medicines).Error; err != nil {
		return nil, 0, err
	}
	return medicines, total, nil
}

func (r *medicineRepository) SmartSearch(ctx context.Context, query string, locations []string, retailOnly bool) ([]MedicineSearchDTO, error) {
	results := make([]MedicineSearchDTO, 0)
	cleanQuery := strings.TrimSpace(query)
	if cleanQuery == "" {
		return results, nil
	}

	queryDB := r.db.WithContext(ctx).Table("medicines m").
		Select(`
			m.id, m.code, m.name, m.active_ingredient, m.strength, m.dosage_form, m.unit, m.drug_class, m.price, m.allergy_tags, 
			m.is_fornas, m.is_formularium_rs, m.fornas_max_dose, m.fornas_restriksi, m.restriction_rules,
			m.stock as total_stock,
			COALESCE(SUM(b.stock), 0) as stock, 
			COALESCE(string_agg(DISTINCT b.location_rack, ', '), 'Front OTC Display') as location_rack
		`).
		Joins("LEFT JOIN medicine_batches b ON b.medicine_id = m.id AND b.stock > 0 AND b.deleted_at IS NULL AND b.location IN ?", locations).
		Where("m.deleted_at IS NULL AND (m.status = 'ACTIVE' OR m.status IS NULL)")

	if retailOnly {
		allowedClasses := constants.GetLowerAllowedRetailClasses()
		queryDB = queryDB.Where("LOWER(m.drug_class) IN ?", allowedClasses)
	}

	isBarcode := regexp.MustCompile(`^[0-9]{8,15}$`).MatchString(cleanQuery)
	if isBarcode {
		queryDB = queryDB.Where("m.barcode = ?", cleanQuery)
	} else {
		lowerQ := strings.ToLower(cleanQuery)
		wildcardQ := "%" + lowerQ + "%"

		queryDB = queryDB.Where(`
			LOWER(m.name) LIKE ? 
			OR LOWER(m.active_ingredient) LIKE ? 
			OR LOWER(m.code) LIKE ? 
			OR LOWER(m.drug_class) LIKE ? 
			OR m.name % ?
		`, wildcardQ, wildcardQ, wildcardQ, wildcardQ, cleanQuery)
	}

	lowerQuery := strings.ToLower(cleanQuery)
	prefixQuery := lowerQuery + "%"
	wordBoundaryQuery := "% " + lowerQuery + "%"

	orderClause := clause.OrderBy{
		Expression: clause.Expr{
			SQL: `
				CASE 
					WHEN LOWER(m.name) = ? THEN 1
					WHEN LOWER(m.name) LIKE ? THEN 2
					WHEN LOWER(m.name) LIKE ? THEN 3
					WHEN LOWER(m.active_ingredient) LIKE ? THEN 4
					WHEN LOWER(m.name) LIKE ? THEN 5
					ELSE 6
				END ASC,
				similarity(m.name, ?) DESC,
				(CASE WHEN COALESCE(SUM(b.stock), 0) > 0 THEN 1 ELSE 0 END) DESC,
				m.name ASC
			`,
			Vars: []interface{}{
				lowerQuery,
				prefixQuery,
				wordBoundaryQuery,
				prefixQuery,
				"%" + lowerQuery + "%",
				cleanQuery,
			},
		},
	}

	err := queryDB.Group(`
		m.id, m.code, m.name, m.active_ingredient, m.strength, m.dosage_form, m.unit, m.drug_class, m.price, m.allergy_tags,
		m.is_fornas, m.is_formularium_rs, m.fornas_max_dose, m.fornas_restriksi, m.restriction_rules, m.stock
	`).
		Clauses(orderClause).
		Limit(20).
		Scan(&results).Error

	return results, err
}

func (r *medicineRepository) FindSubstitutes(ctx context.Context, activeIngredient, strength string, excludeID uuid.UUID) ([]MedicineSubstituteDTO, error) {
	results := make([]MedicineSubstituteDTO, 0)
	queryDB := r.db.WithContext(ctx).Table("medicines m").
		Select("m.id, m.name, m.active_ingredient, m.strength, m.dosage_form, m.price, m.allergy_tags, COALESCE(SUM(b.stock), 0) as stock, string_agg(DISTINCT b.location, ', ') as location_rack").
		Joins("LEFT JOIN medicine_batches b ON b.medicine_id = m.id AND b.stock > 0 AND b.deleted_at IS NULL").
		Where("LOWER(m.active_ingredient) = LOWER(?) AND m.deleted_at IS NULL", activeIngredient).
		Where("m.id != ?", excludeID)

	if strength != "" {
		queryDB = queryDB.Where("LOWER(m.strength) = LOWER(?)", strength)
	}

	err := queryDB.Group("m.id, m.name, m.active_ingredient, m.strength, m.dosage_form, m.price, m.allergy_tags").
		Order("m.price ASC").Scan(&results).Error
	return results, err
}

func (r *medicineRepository) GetRegionalStock(ctx context.Context, medCode string, originBranchID uuid.UUID) ([]RegionalStockItemDTO, error) {
	cleanCode := strings.TrimSpace(medCode)
	if cleanCode == "" {
		return make([]RegionalStockItemDTO, 0), nil
	}

	var origin models.ClinicBranch
	if originBranchID != uuid.Nil {
		_ = r.db.WithContext(ctx).First(&origin, "id = ? AND deleted_at IS NULL", originBranchID).Error
	}

	type rawStockRow struct {
		BranchID       uuid.UUID `gorm:"column:branch_id"`
		BranchCode     string    `gorm:"column:branch_code"`
		BranchName     string    `gorm:"column:branch_name"`
		BranchCity     string    `gorm:"column:branch_city"`
		BranchTimezone string    `gorm:"column:branch_timezone"`
		BranchLat      float64   `gorm:"column:branch_lat"`
		BranchLon      float64   `gorm:"column:branch_lon"`
		MedicineID     uuid.UUID `gorm:"column:medicine_id"`
		MedicineCode   string    `gorm:"column:medicine_code"`
		MedicineName   string    `gorm:"column:medicine_name"`
		BatchNumber    string    `gorm:"column:batch_number"`
		Stock          int       `gorm:"column:stock"`
		ExpiredDate    string    `gorm:"column:expired_date"`
		Location       string    `gorm:"column:location"`
	}

	query := `
		SELECT 
			COALESCE(b.id, '00000000-0000-0000-0000-000000000000'::uuid) as branch_id,
			COALESCE(b.code, 'HQ') as branch_code,
			COALESCE(b.name, 'Main Headquarters Branch') as branch_name,
			COALESCE(b.city, '') as branch_city,
			COALESCE(b.timezone, 'Asia/Jakarta') as branch_timezone,
			COALESCE(b.latitude, 0) as branch_lat,
			COALESCE(b.longitude, 0) as branch_lon,
			m.id as medicine_id,
			m.code as medicine_code,
			m.name as medicine_name,
			mb.batch_number,
			mb.stock,
			mb.expired_date,
			COALESCE(pl.name, mb.location) as location
		FROM medicine_batches mb
		JOIN medicines m ON m.id = mb.medicine_id AND m.deleted_at IS NULL
		LEFT JOIN clinic_branches b ON b.id = mb.branch_id AND b.deleted_at IS NULL
		LEFT JOIN pharmacy_locations pl ON pl.id = mb.location_id AND pl.deleted_at IS NULL
		WHERE (UPPER(m.code) = UPPER(?) OR m.id::text = ?)
		  AND mb.stock > 0 
		  AND mb.deleted_at IS NULL
		ORDER BY mb.expired_date ASC
	`

	var rows []rawStockRow
	if err := r.db.WithContext(ctx).Raw(query, cleanCode, cleanCode).Scan(&rows).Error; err != nil {
		return nil, err
	}

	results := make([]RegionalStockItemDTO, 0, len(rows))
	for _, row := range rows {
		distKM := 0.0
		if origin.ID != uuid.Nil && row.BranchID != origin.ID {
			distKM = calculateHaversineKM(origin.Latitude, origin.Longitude, row.BranchLat, row.BranchLon)
		}

		expParsed, _ := utils.ParseLocalDate(row.ExpiredDate)

		results = append(results, RegionalStockItemDTO{
			BranchID:       row.BranchID,
			BranchCode:     row.BranchCode,
			BranchName:     row.BranchName,
			BranchCity:     row.BranchCity,
			BranchTimezone: row.BranchTimezone,
			DistanceKM:     distKM,
			MedicineID:     row.MedicineID,
			MedicineCode:   row.MedicineCode,
			MedicineName:   row.MedicineName,
			BatchNumber:    row.BatchNumber,
			Stock:          row.Stock,
			ExpiredDate:    expParsed,
			Location:       row.Location,
		})
	}

	slices.SortStableFunc(results, func(a, b RegionalStockItemDTO) int {
		isLocalA := originBranchID != uuid.Nil && a.BranchID == originBranchID
		isLocalB := originBranchID != uuid.Nil && b.BranchID == originBranchID

		if isLocalA != isLocalB {
			if isLocalA {
				return -1
			}
			return 1
		}
		if c := cmp.Compare(a.DistanceKM, b.DistanceKM); c != 0 {
			return c
		}
		if c := cmp.Compare(a.BranchName, b.BranchName); c != 0 {
			return c
		}
		if a.ExpiredDate.Before(b.ExpiredDate) {
			return -1
		} else if a.ExpiredDate.After(b.ExpiredDate) {
			return 1
		}
		return 0
	})

	return results, nil
}

func (r *medicineRepository) BatchCreate(ctx context.Context, medicines []models.Medicine) error {
	return r.db.WithContext(ctx).Create(&medicines).Error
}

func (r *medicineRepository) BatchUpdate(ctx context.Context, medicines []models.Medicine) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, med := range medicines {
			med.UpdatedAt = utils.NowUTC()
			if err := tx.Session(&gorm.Session{}).Model(&models.Medicine{}).
				Where("id = ? AND deleted_at IS NULL", med.ID).
				Select(
					"active_ingredient", "strength", "dosage_form", "allergy_tags",
					"is_fornas", "is_formularium_rs", "fornas_max_dose", "fornas_restriksi",
					"restriction_rules", "updated_by", "updated_at",
				).
				Updates(&med).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *medicineRepository) BatchUpdateAIEnrichment(ctx context.Context, medicines []models.Medicine) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, med := range medicines {
			med.UpdatedAt = utils.NowUTC()
			if err := tx.Session(&gorm.Session{}).Model(&models.Medicine{}).
				Where("id = ? AND deleted_at IS NULL", med.ID).
				Select("active_ingredient", "allergy_tags", "updated_by", "updated_at").
				Updates(&med).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *medicineRepository) Sync(ctx context.Context, medicines []models.Medicine) error {
	if len(medicines) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "code"}},
		TargetWhere: clause.Where{Exprs: []clause.Expression{
			clause.Expr{SQL: "deleted_at IS NULL"},
		}},
		DoUpdates: clause.AssignmentColumns([]string{
			"name", "active_ingredient", "strength", "dosage_form", "allergy_tags",
			"drug_class", "is_fornas", "is_formularium_rs", "fornas_max_dose", "fornas_restriksi",
			"restriction_rules", "price", "unit", "kfa_code", "bpjs_code",
			"barcode", "updated_by", "updated_at",
		}),
	}).Create(&medicines).Error
}

func (r *medicineRepository) GetRequiringAISync(ctx context.Context, limit int) ([]models.Medicine, error) {
	var meds []models.Medicine
	err := r.db.WithContext(ctx).
		Where("(active_ingredient = '' OR active_ingredient = '-' OR active_ingredient IS NULL) AND deleted_at IS NULL").
		Limit(limit).
		Find(&meds).Error
	return meds, err
}

func (r *medicineRepository) InsertOutbox(ctx context.Context, event *models.OutboxEvent) error {
	event.ID = uuid.Must(uuid.NewV7())
	return r.db.WithContext(ctx).Create(event).Error
}
