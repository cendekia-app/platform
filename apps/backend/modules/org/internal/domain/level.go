// Package domain holds the organisation tree's rules.
package domain

// Levels are the unit levels built first (TK–SMA and their madrasah
// equivalents). Other unit types follow later. The unit table's level CHECK
// constraint lists the same values.
var Levels = []string{"tk", "ra", "sd", "mi", "smp", "mts", "sma", "ma", "smk", "pesantren"}
