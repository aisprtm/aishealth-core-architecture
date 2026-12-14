package constants

import "strings"

const (
	DrugClassOTC           = "Obat Bebas"
	DrugClassLimitedOTC    = "Obat Bebas Terbatas"
	DrugClassMedicalDevice = "Alkes"
	DrugClassBHP           = "BHP"
	DrugClassEthical       = "Obat Keras"
	DrugClassPsychotropic  = "Psikotropika"
	DrugClassNarcotic      = "Narkotika"
)

var AllowedRetailDrugClasses = []string{
	DrugClassOTC,
	DrugClassLimitedOTC,
	DrugClassMedicalDevice,
	DrugClassBHP,
}

var retailAllowedFastLookupMap = map[string]struct{}{
	strings.ToLower(DrugClassOTC):           {},
	strings.ToLower(DrugClassLimitedOTC):    {},
	strings.ToLower(DrugClassMedicalDevice): {},
	strings.ToLower(DrugClassBHP):           {},
	"otc":                                   {},
	"bebas":                                 {},
	"bebas terbatas":                        {},
}

// IsRetailEligibleDrug evaluates retail POS eligibility in O(1) lookup time.
func IsRetailEligibleDrug(drugClass string) bool {
	clean := strings.ToLower(strings.TrimSpace(drugClass))
	if clean == "" {
		return false
	}
	_, allowed := retailAllowedFastLookupMap[clean]
	return allowed
}

func GetLowerAllowedRetailClasses() []string {
	result := make([]string, 0, len(AllowedRetailDrugClasses))
	for _, c := range AllowedRetailDrugClasses {
		result = append(result, strings.ToLower(c))
	}
	return result
}

type PrescriptionCoverageType string

const (
	CoverageTypePenjamin  PrescriptionCoverageType = "PENJAMIN"
	CoverageTypeMandiri   PrescriptionCoverageType = "MANDIRI"
	CoverageTypeResepLuar PrescriptionCoverageType = "RESEP_LUAR"
)

func NormalizeCoverageType(raw string) PrescriptionCoverageType {
	switch strings.ToUpper(strings.TrimSpace(raw)) {
	case "RESEP_LUAR", "EXTERNAL", "LUAR":
		return CoverageTypeResepLuar
	case "MANDIRI", "NON_BPJS", "OUT_OF_POCKET":
		return CoverageTypeMandiri
	default:
		return CoverageTypePenjamin
	}
}
