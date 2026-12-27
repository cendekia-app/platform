package value

import "regexp"

var (
	contactText = regexp.MustCompile(`(?i)[^\s@]+@[^\s@]+|(?:\+?62|0)[ .()\-]*[2-9](?:[ .()\-]*[0-9]){6,}|[0-9](?:[ .()\-]*[0-9]){9,}`)
	isoDate     = regexp.MustCompile(`\b(?:19|20)[0-9]{2}-(?:0[1-9]|1[0-2])-(?:0[1-9]|[12][0-9]|3[01])\b`)
)

// HasContactOrID reports whether free text holds an email address, a phone number or a run of ten or more digits such
// as a NISN or NIK. Written dates do not count. It cannot recognise names.
func HasContactOrID(text string) bool {
	return contactText.MatchString(isoDate.ReplaceAllString(text, "date"))
}
