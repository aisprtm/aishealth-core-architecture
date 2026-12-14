package utils

import (
	"crypto/rand"
	"math/big"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
)

type HoneypotBillingDetailDTO struct {
	ID            string          `json:"id"`
	ItemName      string          `json:"item_name"`
	Quantity      int             `json:"quantity"`
	HargaSatuan   decimal.Decimal `json:"harga_satuan"`
	SubTotal      decimal.Decimal `json:"sub_total"`
	JasaSarana    decimal.Decimal `json:"jasa_sarana"`
	JasaPelayanan decimal.Decimal `json:"jasa_pelayanan"`
}

type HoneypotInvoiceResponseDTO struct {
	ID            string                     `json:"id"`
	InvoiceNumber string                     `json:"invoice_number"`
	Status        string                     `json:"status"`
	TotalService  decimal.Decimal            `json:"total_service"`
	GrandTotal    decimal.Decimal            `json:"grand_total"`
	CreatedAt     string                     `json:"created_at"`
	Details       []HoneypotBillingDetailDTO `json:"details"`
}

func secureCryptoRandInt(max int) int {
	if max <= 0 {
		return 0
	}
	nBig, err := rand.Int(rand.Reader, big.NewInt(int64(max)))
	if err != nil {
		return 0
	}
	return int(nBig.Int64())
}

func GenerateBelievableFinancialHoneypot(transactionID string) HoneypotInvoiceResponseDTO {
	suffix := transactionID
	if len(suffix) > 8 {
		suffix = suffix[:8]
	}
	now := NowApp()
	invoiceNum := "INV-" + now.Format("20060102") + "-" + suffix

	baseHargaInt := int64(100000 + secureCryptoRandInt(50)*1000)
	baseHarga := decimal.NewFromInt(baseHargaInt)
	jasaSarana := baseHarga.Mul(decimal.RequireFromString("0.4")).Round(2)
	jasaPelayanan := baseHarga.Mul(decimal.RequireFromString("0.6")).Round(2)

	detail1 := HoneypotBillingDetailDTO{
		ID:            transactionID + "-d1",
		ItemName:      "Specialist Consultation Fee (Simulated)",
		Quantity:      1,
		HargaSatuan:   baseHarga,
		SubTotal:      baseHarga,
		JasaSarana:    jasaSarana,
		JasaPelayanan: jasaPelayanan,
	}

	baseObatInt := int64(40000 + secureCryptoRandInt(50)*1000)
	baseObat := decimal.NewFromInt(baseObatInt)
	hargaSatuanObat := baseObat.Div(decimal.NewFromInt(10)).Round(2)
	jasaSaranaObat := baseObat.Mul(decimal.RequireFromString("0.7")).Round(2)
	jasaPelayananObat := baseObat.Mul(decimal.RequireFromString("0.3")).Round(2)

	detail2 := HoneypotBillingDetailDTO{
		ID:            transactionID + "-d2",
		ItemName:      "Amoxicillin 500mg Capsule (Simulated Retail)",
		Quantity:      10,
		HargaSatuan:   hargaSatuanObat,
		SubTotal:      baseObat,
		JasaSarana:    jasaSaranaObat,
		JasaPelayanan: jasaPelayananObat,
	}

	grandTotal := baseHarga.Add(baseObat)

	return HoneypotInvoiceResponseDTO{
		ID:            transactionID,
		InvoiceNumber: invoiceNum,
		Status:        "pending",
		TotalService:  grandTotal,
		GrandTotal:    grandTotal,
		CreatedAt:     now.Add(-30 * time.Minute).Format(time.RFC3339),
		Details:       []HoneypotBillingDetailDTO{detail1, detail2},
	}
}

func TriggerBlindFinancialMitigation(c *gin.Context, eventType string, actorID string, details string) {
	targetTransactionID := c.Param("id")
	if targetTransactionID == "" {
		targetTransactionID = "UNKNOWN_TX_TARGET"
	}

	LogSecurityEvent(c.Request.Context(), eventType, actorID, c.ClientIP(), targetTransactionID, details)

	state, strikeCount := SecRegistry.TrackAndEvaluateStrike(actorID)

	TarpitActor(c.Request.Context(), strikeCount)

	if state == StateShadowbanned && targetTransactionID != "UNKNOWN_TX_TARGET" {
		mockInvoice := GenerateBelievableFinancialHoneypot(targetTransactionID)
		ResSuccess[HoneypotInvoiceResponseDTO](c, "Transaction details loaded", mockInvoice)
		c.Abort()
		return
	}

	ResFail(c, http.StatusNotFound, "Resource not found", nil)
	c.Abort()
}
