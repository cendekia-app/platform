package postgres

import (
	"bytes"
	"encoding/base64"
	"errors"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/modules/people/internal/application"
)

func TestVaultDeployment(t *testing.T) {
	key := func(n byte) string { return base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{n}, 32)) }
	for _, env := range []string{config.Production, config.Staging} {
		c := config.Config{Env: env}
		if _, err := NewVault(c); err == nil {
			t.Errorf("%s accepted empty keys", env)
		}
		c.PeopleEncryptionKeyV1, c.PeopleDigestKey = key(1), key(2)
		for _, pair := range [][2]string{{"", ""}, {key(3), key(3)}, {key(0), ""}, {"", key(0)}, {key(1), ""}, {"", key(2)}} {
			c.PeoplePINPepperV1, c.PeoplePINPepperV2 = pair[0], pair[1]
			if _, err := NewVault(c); err == nil {
				t.Errorf("%s accepted invalid peppers", env)
			}
		}
		c.PeoplePINPepperV1, c.PeoplePINPepperV2 = "", key(3)
		if v, err := NewVault(c); err != nil || v.current != 2 {
			t.Errorf("%s rejected rotated pepper: %v", env, err)
		}
	}
}
func TestUnavailableVault(t *testing.T) {
	for _, v := range []*Vault{nil, {}} {
		if _, err := v.encrypt(nil, nil); !errors.Is(err, application.ErrUnavailable) {
			t.Fatal(err)
		}
		if _, err := v.open(1, nil, ""); !errors.Is(err, application.ErrUnavailable) {
			t.Fatal(err)
		}
	}
}
