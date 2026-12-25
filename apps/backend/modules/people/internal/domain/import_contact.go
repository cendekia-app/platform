package domain

// ImportContact applies the same name and contact checks as manual entry.
func ImportContact(name, number, address string) (string, error) {
	var f fields
	clean, _ := personName(name, "guardianName", &f)
	optional(number, "guardianPhone", phone, &f)
	optional(address, "guardianEmail", email, &f)
	return clean, f.err()
}
