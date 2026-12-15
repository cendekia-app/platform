package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode/utf16"

	"github.com/google/uuid"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

//go:embed scenario.json
var scenarioJSON []byte

// Scenario mirrors apps/frontend/web/mocks/demo/scenario.json.
type Scenario struct {
	SchoolYear string           `json:"schoolYear"`
	Tenants    []TenantScenario `json:"tenants"`
}

// TenantScenario describes one foundation or standalone school in the demo.
type TenantScenario struct {
	ID         string         `json:"id"`
	Seed       uint32         `json:"seed"`
	Foundation *string        `json:"foundation"`
	Agreement  string         `json:"agreement"`
	Units      []UnitScenario `json:"units"`
}

// UnitScenario describes one school unit and its modules/roll sizes.
type UnitScenario struct {
	Key         string              `json:"key"`
	Name        string              `json:"name"`
	Level       string              `json:"level"`
	Students    int                 `json:"students"`
	Staff       int                 `json:"staff"`
	Modules     map[string][]string `json:"modules"`
	GradeLevels []GradeLevelSpec    `json:"gradeLevels"`
}

// GradeLevelSpec describes one grade level and its class group names.
type GradeLevelSpec struct {
	Name        string   `json:"name"`
	ClassGroups []string `json:"classGroups"`
}

// SeedPlan holds the deterministic records generated from Scenario.
type SeedPlan struct {
	Tenants []TenantSeed
}

// TenantSeed holds one tenant's foundation, institution, units, and unit data.
type TenantSeed struct {
	ID              string
	FoundationID    value.ID
	InstitutionID   value.ID
	FoundationName  string
	InstitutionName string
	Units           []UnitSeed
}

// UnitSeed holds one unit and its deterministic student/savings records.
type UnitSeed struct {
	ID              value.ID
	Key             string
	Name            string
	Level           string
	HasSavings      bool
	Students        []StudentSeed
	SavingsAccounts []SavingsAccountSeed
	OpeningDeposits []OpeningDepositBatch
}

// StudentSeed holds a generated student and guardian reference.
type StudentSeed struct {
	ID         value.ID
	NIS        string
	FullName   string
	Gender     string
	GuardianID value.ID
}

// SavingsAccountSeed pairs a student ID with its deterministic account ID.
type SavingsAccountSeed struct {
	AccountID value.ID
	StudentID value.ID
}

// OpeningDepositBatch is one idempotent collective deposit chunk (<= 60 lines).
type OpeningDepositBatch struct {
	Key   string
	Note  string
	Lines []OpeningDepositLine
}

// OpeningDepositLine is one student's opening deposit line.
type OpeningDepositLine struct {
	AccountID value.ID
	Amount    value.Rupiah
}

const (
	siblingShare         = 0.1
	openingDepositsLimit = 4
	depositStep          = 5000
	maxDepositLines      = 60
)

var (
	femaleNames = strings.Fields(
		"Aisyah Alya Annisa Aulia Azzahra Citra Dewi Dinda Fitri Hana Intan Kirana Laras Maya Mutiara " +
			"Nabila Nadia Najwa Nisa Nur Putri Rania Ratna Salsabila Sari Shafa Siti Syifa Tiara Wulan",
	)
	maleNames = strings.Fields(
		"Adi Agus Ahmad Arkan Asep Bagas Bambang Bima Daffa Dedi Dimas Fajar Farhan Galih Hafiz Hendra " +
			"Ilham Iqbal Joko Malik Naufal Rafi Raka Rizky Satria Taufik Ujang Wahyu Yusuf Zaki",
	)
	familyNames = strings.Fields(
		"Anggraini Ardiansyah Firmansyah Gunawan Hakim Hasanah Hermawan Hidayat Komara Kurnia Kusnadi " +
			"Kusuma Lestari Maharani Maulana Mustofa Nugraha Nuraini Permana Pratama Rahmawati Ramadhan " +
			"Safitri Saputra Setiawan Sobari Sulaeman Supriatna Suryana Wiguna Wijaya Yulianti",
	)
	levelDigit = map[string]int{
		"tk":        0,
		"ra":        0,
		"sd":        1,
		"mi":        1,
		"smp":       2,
		"mts":       2,
		"sma":       3,
		"ma":        3,
		"smk":       4,
		"pesantren": 5,
	}
)

// LoadScenario parses the embedded demo scenario.
func LoadScenario() (Scenario, error) {
	var s Scenario
	if err := json.Unmarshal(scenarioJSON, &s); err != nil {
		return Scenario{}, fmt.Errorf("parse scenario.json: %w", err)
	}
	return s, nil
}

// BuildSeedPlan deterministically turns s into a SeedPlan matching the web
// demo generator (apps/frontend/web/mocks/demo/seed.ts).
func BuildSeedPlan(s Scenario) (SeedPlan, error) {
	if len(s.SchoolYear) < 4 {
		return SeedPlan{}, fmt.Errorf("invalid schoolYear %q", s.SchoolYear)
	}
	entryYear := s.SchoolYear[2:4]
	plan := SeedPlan{Tenants: make([]TenantSeed, 0, len(s.Tenants))}
	for _, t := range s.Tenants {
		ts, err := buildTenantSeed(t, entryYear)
		if err != nil {
			return SeedPlan{}, fmt.Errorf("tenant %s: %w", t.ID, err)
		}
		plan.Tenants = append(plan.Tenants, ts)
	}
	return plan, nil
}

func buildTenantSeed(t TenantScenario, entryYear string) (TenantSeed, error) {
	if len(t.Units) == 0 {
		return TenantSeed{}, fmt.Errorf("no units")
	}
	orgName := t.Units[0].Name
	if t.Foundation != nil && *t.Foundation != "" {
		orgName = *t.Foundation
	}
	root := newSeededRandom(t.Seed)
	orgRand := root.fork("org")
	ts := TenantSeed{
		ID:              t.ID,
		FoundationID:    orgRand.uuid(),
		InstitutionID:   orgRand.uuid(),
		FoundationName:  orgName,
		InstitutionName: orgName,
		Units:           make([]UnitSeed, 0, len(t.Units)),
	}
	for _, u := range t.Units {
		us, err := buildUnitSeed(t.ID, root, u, entryYear)
		if err != nil {
			return TenantSeed{}, fmt.Errorf("unit %s: %w", u.Key, err)
		}
		ts.Units = append(ts.Units, us)
	}
	return ts, nil
}

func buildUnitSeed(tenantID string, root *seededRandom, u UnitScenario, entryYear string) (UnitSeed, error) {
	digit, ok := levelDigit[u.Level]
	if !ok {
		return UnitSeed{}, fmt.Errorf("unknown level %q", u.Level)
	}
	r := root.fork(u.Key)
	unitID := r.uuid()

	// Consume staff stream in identical order to seed.ts so student/account UUIDs match bit-for-bit.
	for range u.Staff {
		gender := "male"
		if r.next() < 0.6 {
			gender = "female"
		}
		_ = r.uuid()
		pickPerson(r, gender, "")
	}

	var groupCount int
	for _, g := range u.GradeLevels {
		groupCount += len(g.ClassGroups)
	}
	if groupCount == 0 {
		return UnitSeed{}, fmt.Errorf("no class groups")
	}

	students := buildUnitStudents(r, u.Students, groupCount, entryYear, digit)
	hasSavings := slices.Contains(u.Modules["finance"], "savings")
	us := UnitSeed{
		ID:         unitID,
		Key:        u.Key,
		Name:       u.Name,
		Level:      u.Level,
		HasSavings: hasSavings,
		Students:   students,
	}
	if hasSavings {
		us.SavingsAccounts, us.OpeningDeposits = buildUnitSavings(tenantID, root, u.Key, students)
	}
	return us, nil
}

type familyRef struct {
	guardianID value.ID
	familyName string
}

func buildUnitStudents(r *seededRandom, studentCount, groupCount int, entryYear string, digit int) []StudentSeed {
	sizes := rollSizes(studentCount, groupCount)
	var families []familyRef
	students := make([]StudentSeed, 0, studentCount)
	nisSeq := 0

	for _, size := range sizes {
		_ = r.uuid() // classGroup.id
		for range size {
			gender := "male"
			if r.next() < 0.5 {
				gender = "female"
			}
			var fam familyRef
			if len(families) > 0 && r.next() < siblingShare {
				fam = families[r.intN(len(families))]
			} else {
				fam = nextFamily(r)
				families = append(families, fam)
			}
			studentID := r.uuid()
			fullName, _ := pickPerson(r, gender, fam.familyName)
			nisSeq++
			students = append(students, StudentSeed{
				ID:         studentID,
				NIS:        fmt.Sprintf("%s%d%04d", entryYear, digit, nisSeq),
				FullName:   fullName,
				Gender:     gender,
				GuardianID: fam.guardianID,
			})
			_ = r.uuid() // enrolment.id
		}
	}
	return students
}

func nextFamily(r *seededRandom) familyRef {
	roll := r.next()
	rel := "guardian"
	if roll < 0.5 {
		rel = "mother"
	} else if roll < 0.9 {
		rel = "father"
	}
	guardianGender := "male"
	if rel == "mother" || r.next() < 0.5 {
		guardianGender = "female"
	}
	if rel == "father" {
		guardianGender = "male"
	}
	_, famName := pickPerson(r, guardianGender, "")
	return familyRef{guardianID: r.uuid(), familyName: famName}
}

func buildUnitSavings(tenantID string, root *seededRandom, unitKey string, students []StudentSeed) ([]SavingsAccountSeed, []OpeningDepositBatch) {
	s := root.fork(unitKey + ":savings")
	accounts := make([]SavingsAccountSeed, len(students))
	rounds := make([][]OpeningDepositLine, openingDepositsLimit-1)
	for i, st := range students {
		accID := s.uuid()
		accounts[i] = SavingsAccountSeed{AccountID: accID, StudentID: st.ID}
		count := s.intN(openingDepositsLimit)
		for round := range count {
			amount := value.Rupiah((1 + s.intN(20)) * depositStep)
			_ = s.uuid() // deterministic entry stream parity with seed.ts
			rounds[round] = append(rounds[round], OpeningDepositLine{AccountID: accID, Amount: amount})
		}
	}
	var deposits []OpeningDepositBatch
	for roundIdx, lines := range rounds {
		for chunkIdx, start := 0, 0; start < len(lines); chunkIdx, start = chunkIdx+1, start+maxDepositLines {
			end := min(start+maxDepositLines, len(lines))
			deposits = append(deposits, OpeningDepositBatch{
				Key:   fmt.Sprintf("seed:%s:%s:r%d:c%d", tenantID, unitKey, roundIdx, chunkIdx),
				Note:  "Setoran awal demo",
				Lines: lines[start:end],
			})
		}
	}
	return accounts, deposits
}

func rollSizes(students, classGroups int) []int {
	base := students / classGroups
	rem := students % classGroups
	out := make([]int, classGroups)
	for i := range out {
		out[i] = base
		if i < rem {
			out[i]++
		}
	}
	return out
}

func pickPerson(r *seededRandom, gender, familyName string) (fullName, fam string) {
	if familyName == "" {
		familyName = familyNames[r.intN(len(familyNames))]
	}
	pool := maleNames
	if gender == "female" {
		pool = femaleNames
	}
	given := pool[r.intN(len(pool))]
	return given + " " + familyName, familyName
}

// seededRandom reproduces mulberry32 and FNV-1a from random.ts.
type seededRandom struct {
	seed  uint32
	state uint32
}

func newSeededRandom(seed uint32) *seededRandom {
	return &seededRandom{seed: seed, state: seed}
}

func (r *seededRandom) fork(label string) *seededRandom {
	h := uint32(2166136261) ^ r.seed
	for _, cu := range utf16.Encode([]rune(label)) {
		h = (h ^ uint32(cu)) * 16777619
	}
	return newSeededRandom(h)
}

func (r *seededRandom) next() float64 {
	r.state += 0x6d2b79f5
	t := r.state
	t = (t ^ (t >> 15)) * (t | 1)
	t ^= t + (t^(t>>7))*(t|61)
	return float64(t^(t>>14)) / 4294967296.0
}

func (r *seededRandom) intN(maxN int) int {
	return int(r.next() * float64(maxN))
}

func (r *seededRandom) uuid() value.ID {
	const hexDigits = "0123456789abcdef"
	const variant = "89ab"
	var b [36]byte
	writeHex := func(dst []byte) {
		for i := range dst {
			dst[i] = hexDigits[r.intN(16)]
		}
	}
	writeHex(b[0:8])
	b[8] = '-'
	writeHex(b[9:13])
	b[13] = '-'
	b[14] = '4'
	writeHex(b[15:18])
	b[18] = '-'
	b[19] = variant[r.intN(4)]
	writeHex(b[20:23])
	b[23] = '-'
	writeHex(b[24:36])
	id, err := uuid.Parse(string(b[:]))
	if err != nil {
		panic(fmt.Sprintf("invalid generated uuid %q: %v", string(b[:]), err))
	}
	return id
}

func parseDBMaxConns(lookup func(string) (string, bool)) int32 {
	raw, ok := lookup("DB_MAX_CONNS_PER_MODULE")
	if !ok || raw == "" {
		return 4
	}
	n, err := strconv.ParseInt(raw, 10, 32)
	if err != nil || n <= 0 {
		return 4
	}
	return int32(n)
}
