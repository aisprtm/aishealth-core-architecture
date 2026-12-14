package utils

import (
	"strings"
	"time"
)

type InpatientSpecialtyFlags struct {
	AgeInMonths     int  `json:"age_in_months"`
	AgeInYears      int  `json:"age_in_years"`
	IsNeonatalCase  bool `json:"is_neonatal_case"`
	IsPediatricCase bool `json:"is_pediatric_case"`
	IsObgynCase     bool `json:"is_obgyn_case"`
}

func AutoEvaluateSpecialtyFlags(birthDate time.Time, patientName string, wardName string, bedNumber string) InpatientSpecialtyFlags {
	now := NowUTC()

	ageInDays := int(now.Sub(birthDate).Hours() / 24)

	years := now.Year() - birthDate.Year()
	months := int(now.Month()) - int(birthDate.Month())

	if now.Month() < birthDate.Month() || (now.Month() == birthDate.Month() && now.Day() < birthDate.Day()) {
		years--
	}

	if now.Day() < birthDate.Day() {
		months--
	}

	totalMonths := (years * 12) + months
	if totalMonths < 0 {
		totalMonths = 0
	}
	if years < 0 {
		years = 0
	}

	nameLower := strings.ToLower(patientName)
	wardUpper := strings.ToUpper(wardName)
	bedUpper := strings.ToUpper(bedNumber)

	isNeonatal := ageInDays <= 28 ||
		strings.Contains(nameLower, "by. ny.") ||
		strings.Contains(nameLower, "bayi") ||
		strings.Contains(wardUpper, "PERINA") ||
		strings.Contains(wardUpper, "NICU") ||
		strings.Contains(bedUpper, "BABY")

	isPediatric := years < 18

	isObgyn := strings.Contains(wardUpper, "OBGYN") ||
		strings.Contains(wardUpper, "BERSALIN") ||
		strings.Contains(wardUpper, "NIFAS") ||
		strings.Contains(wardUpper, "VK")

	return InpatientSpecialtyFlags{
		AgeInMonths:     totalMonths,
		AgeInYears:      years,
		IsNeonatalCase:  isNeonatal,
		IsPediatricCase: isPediatric,
		IsObgynCase:     isObgyn,
	}
}
