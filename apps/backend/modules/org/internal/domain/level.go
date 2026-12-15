// Package domain holds the organisation tree's rules.
package domain

// Levels are the unit levels built first (TK–SMA and their madrasah
// equivalents). Other unit types follow later. The unit table's level CHECK
// constraint lists the same values.
var Levels = []string{"tk", "ra", "sd", "mi", "smp", "mts", "sma", "ma", "smk", "pesantren"}

// LevelInfo is what a client needs to show a level.
type LevelInfo struct {
	Code     string
	Label    string // short name schools use, e.g. MTs
	Ministry string // kemendikdasmen or kemenag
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
}
