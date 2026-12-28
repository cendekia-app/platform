package flag

import "testing"

func TestDefaultDefinitionsValid(t *testing.T) {
	t.Parallel()
	cat, err := NewCatalogue(DefaultDefinitions()...)
	if err != nil {
		t.Fatalf("default catalogue invalid: %v", err)
	}
	if len(cat.All()) < 5 {
		t.Fatalf("got %d definitions, want at least 5", len(cat.All()))
	}
	td, ok := cat.Lookup("finance.teller_deposit")
	if !ok || !td.Client || td.Default {
		t.Fatalf("unexpected finance.teller_deposit definition: %+v ok=%v", td, ok)
	}
	tr, ok := cat.Lookup("people.transfer_within_foundation")
	if !ok || tr.Client {
		t.Fatalf("expected server-only people.transfer_within_foundation: %+v ok=%v", tr, ok)
	}
}

func TestValidateDefinitionRejectsBadDeclarations(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		def  Definition
	}{
		{"missing dot", Definition{Key: "teller", Module: "finance", Description: "test", RemoveBy: "v0.3.0"}},
		{"wrong module prefix", Definition{Key: "people.teller", Module: "finance", Description: "test", RemoveBy: "v0.3.0"}},
		{"uppercase", Definition{Key: "finance.Teller", Module: "finance", Description: "test", RemoveBy: "v0.3.0"}},
		{"missing removeBy", Definition{Key: "finance.teller", Module: "finance", Description: "test", RemoveBy: ""}},
		{"invalid removeBy", Definition{Key: "finance.teller", Module: "finance", Description: "test", RemoveBy: "next"}},
		{"empty description", Definition{Key: "finance.teller", Module: "finance", Description: "", RemoveBy: "v0.3.0"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := ValidateDefinition(tc.def); err == nil {
				t.Fatalf("expected error for %s", tc.name)
			}
		})
	}
}
