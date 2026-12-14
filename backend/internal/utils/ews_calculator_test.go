package utils

import "testing"

func TestCalculateEWS(t *testing.T) {
	tests := []struct {
		name     string
		params   EwsParameters
		expected int
	}{
		{
			name: "normal baseline vitals yield zero score",
			params: EwsParameters{
				RR:                 16,
				SpO2:               98,
				SupplementalOxygen: false,
				Temp:               36.8,
				Sys:                120,
				HR:                 75,
				Consciousness:      "A",
			},
			expected: 0,
		},
		{
			name: "supplemental oxygen adds 2 point clinical penalty",
			params: EwsParameters{
				RR:                 16,
				SpO2:               98,
				SupplementalOxygen: true,
				Temp:               36.8,
				Sys:                120,
				HR:                 75,
				Consciousness:      "A",
			},
			expected: 2,
		},
		{
			name: "altered consciousness AVPU non-A adds 3 points",
			params: EwsParameters{
				RR:            18,
				SpO2:          96,
				Temp:          37.0,
				Sys:           115,
				HR:            80,
				Consciousness: "V",
			},
			expected: 3,
		},
		{
			name: "critical multi-parameter deterioration",
			params: EwsParameters{
				RR:                 26,   // +3
				SpO2:               90,   // +3
				SupplementalOxygen: true, // +2
				Temp:               39.2, // +2
				Sys:                85,   // +3
				HR:                 135,  // +3
				Consciousness:      "P",  // +3
			},
			expected: 19,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := CalculateEWS(tc.params)
			if got != tc.expected {
				t.Errorf("CalculateEWS() = %d, want %d", got, tc.expected)
			}
		})
	}
}
