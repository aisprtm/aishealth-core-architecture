package models

type EncounterAction string
type EncounterStatus string

const (
	ActionMenungguTriage    EncounterAction = "Menunggu Triage"
	ActionAntrean           EncounterAction = "Antrean"
	ActionPemeriksaanDokter EncounterAction = "Menunggu Pemeriksaan Dokter"
	ActionBatal             EncounterAction = "Batal"
	ActionSelesai           EncounterAction = "Selesai"
	ActionBolehPulang       EncounterAction = "Boleh Pulang"
	ActionPaid              EncounterAction = "Paid"

	StatusPendingDoctor EncounterStatus = "pending_doctor"
	StatusCompleted     EncounterStatus = "completed"
)
