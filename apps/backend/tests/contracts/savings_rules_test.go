package contracts

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// AC-027 covers the published operations and the vocabulary available to callers.
// Check identifiers only, so explanatory prose can still describe the prohibition.
func TestSavingsVocabulary(t *testing.T) {
	forbidden := regexp.MustCompile("(?i)interest|profit[._ -]?shar|fee|loan|bunga|bagi[._ -]?hasil|biaya[._ -]?admin|pinjaman")
	for path, pattern := range map[string]string{
		"../../modules/finance/openapi.yaml": `(?m)^ *(?:/|operationId:).*\S`,
		"../../modules/finance/module.go":    `"finance\.[a-z0-9_]+"`,
		"../../modules/setting/openapi.yaml": `finance\.[a-z0-9_]+`,
		"../../engines/ledger/contract.go":   `(?:Kind|Source)\s*=\s*"[^"]+"`,
	} {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		names := regexp.MustCompile(pattern).FindAll(data, -1)
		if path == "../../modules/finance/openapi.yaml" {
			names = nonFeeIdentifiers(names)
		}
		if len(names) == 0 {
			t.Errorf("%s: no identifiers checked", path)
		}
		for _, name := range names {
			if forbidden.Match(name) && (path != "../../engines/ledger/contract.go" || !feeLedgerIdentifier(string(name))) {
				t.Errorf("%s: prohibited savings identifier %s", path, name)
			}
		}
	}
}

// Exempt only a registered fee operation on its own path. A new operation
// under savings is still checked even if it copies the name of a fee route.
func nonFeeIdentifiers(names [][]byte) [][]byte {
	routes := map[string]map[string]bool{}
	for _, op := range feeStubs() {
		path, _, _ := strings.Cut(strings.TrimPrefix(op.path, "finance"), "?")
		if routes[path] == nil {
			routes[path] = map[string]bool{}
		}
		routes[path][op.name] = true
	}
	param := regexp.MustCompile(`\{[^}]+\}`)
	var allowed map[string]bool
	var out [][]byte
	for _, raw := range names {
		name := strings.TrimSpace(string(raw))
		if strings.HasPrefix(name, "/") {
			path := param.ReplaceAllString(strings.TrimSuffix(name, ":"), "0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69")
			allowed = routes[path]
			if allowed != nil {
				continue
			}
		} else if allowed[strings.TrimSpace(strings.TrimPrefix(name, "operationId:"))] {
			continue
		}
		out = append(out, raw)
	}
	return out
}
func feeLedgerIdentifier(name string) bool {
	kind, id, ok := strings.Cut(name, "=")
	if !ok {
		return false
	}
	switch strings.TrimSpace(kind) {
	case "Kind":
		switch strings.TrimSpace(id) {
		case `"student_fee_receivable"`, `"fee_cash"`, `"fee_bank"`, `"fee_income"`, `"fee_unallocated"`, `"fee_clearing"`, `"fee_gateway_suspense"`, `"fee_gateway_expense"`, `"fee_refund_payable"`:
			return true
		}
	case "Source":
		switch strings.TrimSpace(id) {
		case `"finance.fee_invoice"`, `"finance.fee_payment"`, `"finance.fee_opening_arrear"`, `"finance.fee_credit"`, `"finance.fee_contribution"`, `"finance.fee_refund"`, `"finance.fee_handover"`, `"finance.fee_deposit"`, `"finance.fee_reallocation"`:
			return true
		}
	}
	return false
}
func TestSavingsVocabularyKeepsFeeOnSavingsOperation(t *testing.T) {
	names := nonFeeIdentifiers([][]byte{[]byte("  /fee-plans:"), []byte("      operationId: createFeePlan"), []byte("  /savings/accounts:"), []byte("      operationId: createFeePlan"), []byte("      operationId: chargeFee")})
	if len(names) != 3 || !strings.Contains(string(names[1]), "createFeePlan") || !strings.Contains(string(names[2]), "chargeFee") {
		t.Fatal("savings identifier escaped vocabulary check")
	}
}
