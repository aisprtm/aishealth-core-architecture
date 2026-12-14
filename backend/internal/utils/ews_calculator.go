package utils

type EwsParameters struct {
	RR                 int     `json:"rr"`
	SpO2               int     `json:"spo2"`
	SupplementalOxygen bool    `json:"supplemental_oxygen"`
	Temp               float64 `json:"temp"`
	Sys                int     `json:"sys"`
	HR                 int     `json:"hr"`
	Consciousness      string  `json:"consciousness"` // A, V, P, U
}

// CalculateEWS computes the National Early Warning Score 2 (NEWS2) aggregate score.
func CalculateEWS(params EwsParameters) int {
	score := 0

	if params.RR > 0 {
		if params.RR <= 8 {
			score += 3
		} else if params.RR >= 9 && params.RR <= 11 {
			score += 1
		} else if params.RR >= 21 && params.RR <= 24 {
			score += 2
		} else if params.RR >= 25 {
			score += 3
		}
	}

	if params.SpO2 > 0 {
		if params.SpO2 <= 91 {
			score += 3
		} else if params.SpO2 == 92 || params.SpO2 == 93 {
			score += 2
		} else if params.SpO2 == 94 || params.SpO2 == 95 {
			score += 1
		}
	}

	if params.SupplementalOxygen {
		score += 2
	}

	if params.Temp > 0 {
		if params.Temp <= 35.0 {
			score += 3
		} else if params.Temp >= 35.1 && params.Temp <= 36.0 {
			score += 1
		} else if params.Temp >= 38.1 && params.Temp <= 39.0 {
			score += 1
		} else if params.Temp >= 39.1 {
			score += 2
		}
	}

	if params.Sys > 0 {
		if params.Sys <= 90 {
			score += 3
		} else if params.Sys >= 91 && params.Sys <= 100 {
			score += 2
		} else if params.Sys >= 101 && params.Sys <= 110 {
			score += 1
		} else if params.Sys >= 220 {
			score += 3
		}
	}

	if params.HR > 0 {
		if params.HR <= 40 {
			score += 3
		} else if params.HR >= 41 && params.HR <= 50 {
			score += 1
		} else if params.HR >= 91 && params.HR <= 110 {
			score += 1
		} else if params.HR >= 111 && params.HR <= 130 {
			score += 2
		} else if params.HR >= 131 {
			score += 3
		}
	}

	if params.Consciousness != "" && params.Consciousness != "A" {
		score += 3
	}

	return score
}
