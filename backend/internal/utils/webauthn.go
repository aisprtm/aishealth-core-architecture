package utils

import (
	"sync"

	"github.com/go-webauthn/webauthn/webauthn"
)

var WebAuthn *webauthn.WebAuthn
var WebauthnSessions sync.Map

func InitWebAuthn(rpID, rpOrigin string) {
	var err error
	WebAuthn, err = webauthn.New(&webauthn.Config{
		RPDisplayName: "AisHealth",
		RPID:          rpID,
		RPOrigins:     []string{rpOrigin},
	})
	if err != nil {
		panic("Failed to initialize WebAuthn: " + err.Error())
	}
}
