package constants

type PayerType string

const (
	PayerUmum     PayerType = "UMUM"
	PayerBPJS     PayerType = "BPJS"
	PayerAsuransi PayerType = "ASURANSI"
)

type TariffClass string

const (
	ClassNonKelas TariffClass = "Non-Kelas"
	ClassKelas1   TariffClass = "Kelas 1"
	ClassKelas2   TariffClass = "Kelas 2"
	ClassKelas3   TariffClass = "Kelas 3"
	ClassVIP      TariffClass = "VIP"
	ClassVVIP     TariffClass = "VVIP"
)

func NormalizeTariffClass(raw string, fallback TariffClass) TariffClass {
	switch raw {
	case "Kelas 1", "KELAS_1", "1":
		return ClassKelas1
	case "Kelas 2", "KELAS_2", "2":
		return ClassKelas2
	case "Kelas 3", "KELAS_3", "3":
		return ClassKelas3
	case "VIP", "vip":
		return ClassVIP
	case "VVIP", "vvip":
		return ClassVVIP
	case "Non-Kelas", "NON_KELAS":
		return ClassNonKelas
	default:
		return fallback
	}
}

func NormalizePayerType(raw string, fallback PayerType) PayerType {
	switch raw {
	case "BPJS", "bpjs":
		return PayerBPJS
	case "ASURANSI", "asuransi", "INSURANCE":
		return PayerAsuransi
	default:
		return PayerUmum
	}
}
