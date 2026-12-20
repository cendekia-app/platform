package postgres

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/notify/internal/application"
)

// Derive a separate key for one-time links. Bind each envelope to its unit,
// template and delivery so that moving a ciphertext invalidates it.
func (s *Store) linkCipher(ctx context.Context, id value.ID, t a.Template) (cipher.AEAD, []byte, error) {
	scope, ok := tenancy.From(ctx)
	if !ok || len(s.DigestKey) == 0 {
		return nil, nil, errors.New("notify link key or scope unavailable")
	}
	key, err := hkdf.Key(sha256.New, s.DigestKey, nil, "notify/link/v1", 32)
	if err != nil {
		return nil, nil, fmt.Errorf("derive notify link key: %w", err)
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, nil, fmt.Errorf("initialize notify link cipher: %w", err)
	}
	box, err := cipher.NewGCM(block)
	if err != nil {
		return nil, nil, fmt.Errorf("initialize link authentication: %w", err)
	}
	return box, []byte(scope.Unit.String() + ":" + id.String() + ":" + string(t)), err
}

func (s *Store) sealLink(ctx context.Context, id value.ID, m a.Message) (map[string]string, error) {
	if len(m.SecretParams) == 0 {
		return nil, nil
	}
	box, aad, err := s.linkCipher(ctx, id, m.Template)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, box.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, fmt.Errorf("generate link nonce: %w", err)
	}
	encrypted := box.Seal(nonce, nonce, []byte(m.SecretParams["link"]), aad)
	return map[string]string{"v1": base64.StdEncoding.EncodeToString(encrypted)}, nil
}

func (s *Store) openLink(ctx context.Context, d delivery) (string, error) {
	box, aad, err := s.linkCipher(ctx, d.id, d.template)
	if err != nil {
		return "", err
	}
	encrypted, err := base64.StdEncoding.DecodeString(d.secrets["v1"])
	if err != nil {
		return "", fmt.Errorf("decode notify envelope: %w", err)
	}
	n := box.NonceSize()
	if len(encrypted) < n {
		return "", errors.New("missing link nonce")
	}
	plain, err := box.Open(nil, encrypted[:n], encrypted[n:], aad)
	if err != nil {
		return "", fmt.Errorf("open notify envelope: %w", err)
	}
	return string(plain), nil
}
