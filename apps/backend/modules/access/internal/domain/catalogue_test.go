package domain

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"
)

// specPath is spec 0005, relative to this package.
const specPath = "../../../../../../docs/specs/0005-roles-and-permissions.md"

var legend = map[string]Cell{"Y": CellAll, "own": CellOwn, "—": CellNone, "sR": CellSupportRead, "sW": CellSupportWrite, "C": CellConsole}

// specMatrix reads both matrix tables of spec 0005 in order.
func specMatrix(t *testing.T) []Grant {
	t.Helper()
	f, err := os.Open(specPath)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	release := regexp.MustCompile(`^Release (v\d+\.\d+\.\d+), for (\d{4})$`)
	var out []Grant
	section := ""
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		switch {
		case strings.HasPrefix(line, "## Role × permission matrix"):
			section = "pilot"
		case strings.HasPrefix(line, "### Later-release grants"):
			section = "later"
		case strings.HasPrefix(line, "## Contract"):
			section = ""
		}
		if section == "" || !strings.HasPrefix(line, "| `") {
			continue
		}
		f := strings.Split(strings.Trim(strings.TrimSpace(line), "|"), "|")
		for i := range f {
			f[i] = strings.TrimSpace(f[i])
		}
		if len(f) != 11 {
			t.Fatalf("matrix row has %d columns: %s", len(f), line)
		}
		g := Grant{Permission: strings.Trim(f[0], "`"), Spec: f[1], Note: f[10]}
		if section == "later" {
			m := release.FindStringSubmatch(f[1])
			if m == nil {
				t.Fatalf("release column %q", f[1])
			}
			g.Release, g.Spec = m[1], m[2]
		}
		for i := range g.Cells {
			c, ok := legend[f[2+i]]
			if !ok {
				t.Fatalf("unknown cell %q in %s", f[2+i], g.Permission)
			}
			g.Cells[i] = c
		}
		out = append(out, g)
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

func TestMatrixMatchesSpec(t *testing.T) {
	want := specMatrix(t)
	if len(want) != len(matrix) {
		t.Fatalf("matrix.go has %d rows, the spec %d", len(matrix), len(want))
	}
	for i := range want {
		if want[i] != matrix[i] {
			t.Errorf("row %d: matrix.go %+v, spec %+v", i, matrix[i], want[i])
		}
	}
}

func TestPermissionNames(t *testing.T) {
	name := regexp.MustCompile(`^[a-z]+\.[a-z_]+\.[a-z_]+$`)
	for _, g := range matrix {
		if !name.MatchString(g.Permission) {
			t.Errorf("%q is not module.resource.action (BR-001)", g.Permission)
		}
	}
	for _, p := range implicit {
		if !Known(p) {
			t.Errorf("implicit %q is not in the catalogue", p)
		}
	}
}

func TestMFARoles(t *testing.T) {
	for _, r := range Roles() {
		want := r == Treasurer || r == Operator || r == ConsoleStaff
		if r.RequiresMFA() != want {
			t.Errorf("%s RequiresMFA = %v, want %v (BR-009)", r, r.RequiresMFA(), want)
		}
	}
}

func TestHolds(t *testing.T) {
	tests := []struct {
		role       Role
		permission string
		want       Cell
	}{
		{Treasurer, "finance.deposit.create", CellAll},
		{HomeroomTeacher, "finance.account.read", CellOwn},
		{Operator, "finance.account.read", CellNone},
		{FoundationBoard, "finance.account.read", CellAll},
		{FoundationBoard, "access.membership.read", CellAll},
		{ConsoleStaff, "org.foundation.create", CellConsole},
		{ConsoleStaff, "access.membership.read", CellSupportRead},
		{Guardian, "finance.account.read", CellNone},
		{Principal, "finance.nothing.create", CellNone},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprintf("%s/%s", tt.role, tt.permission), func(t *testing.T) {
			if got := Holds(tt.role, tt.permission); got != tt.want {
				t.Errorf("Holds = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestBoardHoldsOnlyReads(t *testing.T) {
	for _, g := range Permissions(FoundationBoard) {
		if !IsRead(g.Permission) {
			t.Errorf("foundation_board holds write %s (BR-003)", g.Permission)
		}
	}
}

func TestConsoleOnly(t *testing.T) {
	for p, want := range map[string]bool{
		"org.foundation.create":      true,
		"auth.board_invitation.read": true,
		"org.level.read":             false,
		"org.unit.read":              false,
		"finance.nothing.create":     false,
	} {
		if got := ConsoleOnly(p); got != want {
			t.Errorf("ConsoleOnly(%q) = %v, want %v", p, got, want)
		}
	}
}
