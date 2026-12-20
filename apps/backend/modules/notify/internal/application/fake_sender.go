package application

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
)

// FakeSender is local-only. It never sends or stores an address or a one-time link.
// DeliveryID is the idempotency key, including after a lost acknowledgement.
type FakeSender struct{ SigningKey []byte }

func (FakeSender) Send(_ context.Context, m Email) (string, error) {
	return "local-" + m.DeliveryID.String(), nil
}
func (f FakeSender) ParseEvents(raw []byte, signature string) ([]ProviderEvent, error) {
	sig, err := hex.DecodeString(signature)
	mac := hmac.New(sha256.New, f.SigningKey)
	_, _ = mac.Write(raw)
	if len(f.SigningKey) == 0 || err != nil || !hmac.Equal(sig, mac.Sum(nil)) {
		return nil, ErrSignature
	}
	var events []ProviderEvent
	if json.Unmarshal(raw, &events) != nil {
		return nil, ErrSignature
	}
	return events, nil
}
