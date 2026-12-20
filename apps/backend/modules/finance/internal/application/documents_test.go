package application_test

import (
	"bytes"
	"context"
	"errors"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
)

type documentAccess struct{ *readPolicy }

func (documentAccess) Can(context.Context, string, access.Target) error { return nil }

type school struct{ org.Service }

func (school) Unit(context.Context, value.ID) (org.UnitInfo, error) {
	return org.UnitInfo{Name: "Sekolah"}, nil
}
func (school) ClassName(context.Context, value.ID) (string, error) { return "7A", nil }

type sheetCards struct{ application.CardRepository }

func (sheetCards) ActiveCodes(_ context.Context, ids []value.ID) (map[value.ID]string, error) {
	out := map[value.ID]string{}
	for _, id := range ids {
		out[id] = domain.NewCardCode()
	}
	return out, nil
}

func TestSheetFiltersAndAudits(t *testing.T) {
	ctx := tenancy.With(t.Context(), tenancy.Scope{Unit: value.NewID()})
	group, other := value.NewID(), value.NewID()
	students := names{byID: map[value.ID]string{}}
	classes := groups{byID: map[value.ID]value.ID{}}
	rows := make([]application.AccountView, 32)
	for i := range rows {
		id := value.NewID()
		students.byID[id] = "Contoh"
		classes.byID[id] = group
		rows[i] = application.AccountView{Account: domain.Account{ID: value.NewID(), StudentID: id}, CardID: value.NewID(), CardStatus: "active"}
	}
	classes.byID[rows[30].StudentID] = other
	rows[31].CardStatus = "blocked"
	log := &readLog{}
	policy := documentAccess{&readPolicy{filter: access.Filter{ClassGroups: []value.ID{group}}}}
	reads := &application.AccountReads{Store: readAccounts{rows: rows}, Access: policy, Roster: classes, People: students, Audit: log, Clock: value.SystemClock{}}
	d := application.Documents{Reads: reads, Org: school{}, Classes: school{}, Cards: sheetCards{}}
	pdf, err := d.Sheet(ctx, group)
	if err != nil || bytes.Count(pdf, []byte("(Contoh)")) != 30 || log.entry.TargetCount != 30 || log.entry.Purpose != "print" {
		t.Fatal("sheet scope", err, log.entry.TargetCount)
	}
	log.err = errors.New("audit unavailable")
	if pdf, err = d.Sheet(ctx, group); err == nil || pdf != nil {
		t.Fatal("returned unaudited cards")
	}
}
