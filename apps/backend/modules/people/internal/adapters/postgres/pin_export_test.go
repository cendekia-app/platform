//go:build integration

package postgres

// VerifyWithCheck exercises the same locked verification with a counting check.
var VerifyWithCheck = (*StudentStore).verifyPIN
