package postgres

import "github.com/cendekia-app/platform/apps/backend/kernel/value"

// OpenStaffNIK opens a staff NIK under the purpose of the unit that registered the staff row.
func OpenStaffNIK(v *Vault, unit, staff value.ID, ciphertext []byte) (string, error) {
	return v.open(1, ciphertext, staffNIKPurpose(unit, staff))
}

// OpenStaffPhone opens a staff phone under the purpose of the unit that registered the staff row.
func OpenStaffPhone(v *Vault, unit, staff value.ID, ciphertext []byte) (string, error) {
	return v.open(1, ciphertext, staffPhonePurpose(unit, staff))
}
