package postgres

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/people/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/people/internal/domain"
)

// Vault keeps versioned encryption material separate from the matching key.
type Vault struct {
	aead    cipher.AEAD
	digest  []byte
	peppers map[int16][32]byte
	current int16
}

func NewVault(cfg config.Config) (*Vault, error) {
	if !requiresVault(cfg) && cfg.PeopleEncryptionKeyV1 == "" && cfg.PeopleDigestKey == "" && cfg.PeoplePINPepperV1 == "" && cfg.PeoplePINPepperV2 == "" {
		return &Vault{}, nil
	}
	key, err := base64.StdEncoding.DecodeString(cfg.PeopleEncryptionKeyV1)
	if err != nil || len(key) != 32 {
		return nil, errors.New("people: invalid encryption key")
	}
	digest, err := base64.StdEncoding.DecodeString(cfg.PeopleDigestKey)
	if err != nil || len(digest) != 32 || hmac.Equal(key, digest) {
		return nil, errors.New("people: invalid digest key")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("people cipher: %w", err)
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("people encryption: %w", err)
	}
	v := &Vault{aead: aead, digest: digest, peppers: map[int16][32]byte{}}
	return configurePeppers(v, cfg, key, digest)
}

func requiresVault(cfg config.Config) bool {
	return cfg.Env == config.Production || cfg.Env == config.Staging
}

func configurePeppers(v *Vault, cfg config.Config, key, digest []byte) (*Vault, error) {
	for i, raw := range []string{cfg.PeoplePINPepperV1, cfg.PeoplePINPepperV2} {
		if raw == "" {
			continue
		}
		pepper, err := base64.StdEncoding.DecodeString(raw)
		if err != nil || len(pepper) != 32 || hmac.Equal(pepper, key) || hmac.Equal(pepper, digest) || [32]byte(pepper) == ([32]byte{}) {
			return nil, errors.New("people: invalid PIN pepper")
		}
		v.current = int16(i + 1)
		v.peppers[v.current] = [32]byte(pepper)
	}
	first, hasFirst := v.peppers[1]
	second, hasSecond := v.peppers[2]
	if hasFirst && hasSecond && first == second {
		return nil, errors.New("people: duplicate PIN peppers")
	}
	if requiresVault(cfg) && !hasFirst && !hasSecond {
		return nil, errors.New("people: missing PIN pepper")
	}
	return v, nil
}

func (v *Vault) Digest(nik string) ([]byte, error) {
	if v == nil || v.aead == nil {
		return nil, application.ErrUnavailable
	}
	mac := hmac.New(sha256.New, v.digest)
	mac.Write([]byte(nik))
	return mac.Sum(nil), nil
}

func nikPurpose(unit, student value.ID) string {
	return "student.nik:" + unit.String() + ":" + student.String()
}
func (v *Vault) Seal(ctx context.Context, student value.ID, nik string) (application.SealedNIK, error) {
	scope, ok := tenancy.From(ctx)
	if !ok || scope.Unit == (value.ID{}) || student == (value.ID{}) {
		return application.SealedNIK{}, application.ErrUnavailable
	}
	if len(nik) != 16 {
		return application.SealedNIK{}, errors.New("invalid NIK length")
	}
	digest, err := v.Digest(nik)
	if err != nil {
		return application.SealedNIK{}, err
	}
	ciphertext, err := v.encrypt([]byte(nik), []byte(nikPurpose(scope.Unit, student)))
	if err != nil {
		return application.SealedNIK{}, err
	}
	return application.SealedNIK{Digest: digest, KeyVersion: 1, LastFour: nik[12:], Ciphertext: ciphertext}, nil
}

// Staff identifiers are bound to the unit that registered the staff row and to its ID, so an edit from another unit
// seals under the same purpose and a ciphertext moved to another row never opens.
func staffNIKPurpose(unit, staff value.ID) string {
	return "staff.nik:" + unit.String() + ":" + staff.String()
}
func staffPhonePurpose(unit, staff value.ID) string {
	return "staff.phone:" + unit.String() + ":" + staff.String()
}

// sealed is one value as the staff table keeps it.
type sealed struct {
	ciphertext []byte
	version    int16
	digest     []byte
}

// sealStaff encrypts plain under purpose and adds a keyed digest of label and plain for exact lookup.
func (v *Vault) sealStaff(label, purpose, plain string) (sealed, error) {
	if v == nil || v.aead == nil {
		return sealed{}, application.ErrUnavailable
	}
	digest, err := v.Digest(label + plain)
	if err != nil {
		return sealed{}, err
	}
	ciphertext, err := v.encrypt([]byte(plain), []byte(purpose))
	if err != nil {
		return sealed{}, err
	}
	return sealed{ciphertext: ciphertext, version: 1, digest: digest}, nil
}

func (v *Vault) open(version int16, data []byte, purpose string) (string, error) {
	if version != 1 || v == nil || v.aead == nil {
		return "", application.ErrUnavailable
	}
	size := v.aead.NonceSize()
	if len(data) < size {
		return "", errors.New("people: truncated identifier")
	}
	plain, err := v.aead.Open(nil, data[:size], data[size:], []byte(purpose))
	if err != nil {
		return "", errors.New("people: unreadable identifier")
	}
	return string(plain), nil
}

func (s *StudentStore) Reveal(ctx context.Context, id value.ID) (string, error) {
	var nik string
	err := s.inTx(ctx, func(tx pgx.Tx, unit value.ID) error {
		row, err := New(tx).RevealNIK(ctx, RevealNIKParams{ID: id, UnitID: unit})
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("read sealed identifier: %w", err)
		}
		if !row.NikKeyVersion.Valid {
			return domain.ErrNotFound
		}
		nik, err = s.Vault.open(row.NikKeyVersion.Int16, row.NikCiphertext, nikPurpose(unit, id))
		return err
	})
	return nik, err
}

func (w *writer) Review(ctx context.Context, id value.ID, in application.Intake, fields application.Identifiers, today value.Date) (application.Identifiers, error) {
	var out application.Identifiers
	for _, item := range []struct {
		kind   string
		input  *string
		output **string
	}{
		{"nisn", fields.NISN, &out.NISN}, {"nik", fields.NIK, &out.NIK}, {"origin_npsn", fields.Origin, &out.Origin},
	} {
		check, asked := in.Checks[item.kind]
		if item.input == nil && !asked {
			continue
		}
		candidate, err := w.candidate(ctx, id, item.kind, item.input, in.By)
		if err != nil {
			return out, err
		}
		if !asked {
			continue
		}
		check.CandidateID, check.VerifiedBy = candidate.ID, in.By
		c := domain.Candidate{ID: candidate.ID, EntityID: id, EntityKind: "student", Namespace: item.kind, Version: candidate.Version, HasValue: candidate.KeyVersion.Valid, Purged: candidate.PurgedAt.Valid}
		decision, err := c.Review(check, today)
		if err != nil {
			return out, err
		}
		if err := w.q.SaveCheck(ctx, SaveCheckParams{ID: value.NewID(), CandidateID: c.ID, IssuerSource: check.Source, Outcome: check.Outcome, CheckedOn: db.RequiredDate(check.CheckedOn), VerifiedBy: in.By}); err != nil {
			return out, fmt.Errorf("save issuer check: %w", err)
		}
		if decision.Promote {
			raw, err := w.store.Vault.open(candidate.KeyVersion.Int16, candidate.Ciphertext, candidate.ID.String())
			if err != nil {
				return out, err
			}
			*item.output = &raw
		}
	}
	return out, nil
}

func (w *writer) candidate(ctx context.Context, id value.ID, kind string, input *string, by value.ID) (IdentifierCandidate, error) {
	current, err := w.q.LastCandidate(ctx, LastCandidateParams{EntityID: id, Namespace: kind})
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return current, fmt.Errorf("read identifier revision: %w", err)
	}
	if input == nil {
		return current, nil
	}
	c := IdentifierCandidate{ID: value.NewID(), Version: current.Version + 1}
	if *input != "" {
		v := w.store.Vault
		c.Ciphertext, err = v.encrypt([]byte(*input), []byte(c.ID.String()))
		if err != nil {
			return c, err
		}
		c.KeyVersion = pgtype.Int2{Int16: 1, Valid: true}
	}
	if err := w.q.SaveCandidate(ctx, SaveCandidateParams{ID: c.ID, EntityID: id, Namespace: kind, Version: c.Version, Ciphertext: c.Ciphertext, KeyVersion: c.KeyVersion, RecordedBy: by}); err != nil {
		return c, fmt.Errorf("save candidate: %w", err)
	}
	return c, nil
}

// Prefix a fresh random nonce to every authenticated ciphertext.
func (v *Vault) encrypt(plain, aad []byte) ([]byte, error) {
	if v == nil || v.aead == nil {
		return nil, application.ErrUnavailable
	}
	nonce := make([]byte, v.aead.NonceSize())
	rand.Read(nonce)
	return v.aead.Seal(nonce, nonce, plain, aad), nil
}
