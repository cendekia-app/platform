// Package domain holds the organisation tree's rules.
package domain

// Office is the level of a foundation's own office: a unit with staff and books, without classes or pupils (0054).
const Office = "office"

// Levels are the unit levels: TK to SMA with their madrasah equivalents,
// pesantren, the three levels of madrasah diniyah takmiliyah (0062), the
// learning centre and course provider of non-formal education (0065), and the
// office. The unit table's level CHECK constraint lists the same values.
var Levels = []string{"tk", "ra", "sd", "mi", "smp", "mts", "sma", "ma", "smk", "pesantren", "mdt_ula", "mdt_wustha", "mdt_ulya", "pkbm", "lkp", "office"}

// LevelInfo is what a client needs to show a level.
type LevelInfo struct {
	Code     string
	Label    string // short name schools use, e.g. MTs
	Ministry string // kemendikdasmen, kemenag or none
}

// LevelInfos lists Levels in display order with their labels and ministries.
// packages/core/src/organization/levels.ts keeps the same table.
var LevelInfos = []LevelInfo{
	{"tk", "TK", "kemendikdasmen"},
	{"ra", "RA", "kemenag"},
	{"sd", "SD", "kemendikdasmen"},
	{"mi", "MI", "kemenag"},
	{"smp", "SMP", "kemendikdasmen"},
	{"mts", "MTs", "kemenag"},
	{"sma", "SMA", "kemendikdasmen"},
	{"ma", "MA", "kemenag"},
	{"smk", "SMK", "kemendikdasmen"},
	{"pesantren", "Pesantren", "kemenag"},
	{"mdt_ula", "MDT Ula", "kemenag"},
	{"mdt_wustha", "MDT Wustha", "kemenag"},
	{"mdt_ulya", "MDT Ulya", "kemenag"},
	{"pkbm", "PKBM", "kemendikdasmen"},
	{"lkp", "LKP", "kemendikdasmen"},
	{"office", "Kantor yayasan", "none"},
}
