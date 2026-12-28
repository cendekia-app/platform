//go:build integration

package integration

import (
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

const cardsPath = "/people/cards"

func issueBody(kind string, holders ...value.ID) string {
	ids := make([]string, len(holders))
	for i, id := range holders {
		ids[i] = `"` + id.String() + `"`
	}
	return fmt.Sprintf(`{"holderKind":%q,"holderIds":[%s]}`, kind, strings.Join(ids, ","))
}

func TestIdentityCardsAreOffByDefault(t *testing.T) {
	t.Parallel()
	w := reportWorld{savingsWorld: savingsWorldOn(t, nil)}
	w.refused(w.call(w.subjects["operator"], "POST", cardsPath, issueBody("student", w.students["a1"])), 409, "cards-off")
}

// Spec 0026, first slice: one card per holder, blocked for good, read at the savings desk.
func TestIdentityCardFromIssueToReplacement(t *testing.T) {
	t.Parallel()
	w := reportWorld{savingsWorld: savingsWorldOn(t, nil)}
	w.exec(`INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ('people.cards',$1,true)`, w.unit)
	operator, teller, homeroom := w.subjects["operator"], w.subjects["teller"], w.subjects["homeroom_a"]
	child, stranger := w.students["a1"], value.NewID()
	list := cardsPath + "?holderKind=student&holderId=" + child.String() + "&holderId=" + stranger.String()

	if got := rows(w.must(w.call(operator, "GET", list, ""), 200), "items"); len(got) != 0 {
		t.Fatalf("a card before one was issued: %d", len(got))
	}
	first := rows(w.must(w.call(operator, "POST", cardsPath, issueBody("student", child, child, stranger)), 200), "items")
	again := rows(w.must(w.call(operator, "POST", cardsPath, issueBody("student", child)), 200), "items")
	if len(first) != 1 || len(again) != 1 || first[0]["code"] != again[0]["code"] {
		t.Fatalf("issued %d, then %d cards, or another code", len(first), len(again))
	}
	code := fmt.Sprint(first[0]["code"])
	listed := w.must(w.call(teller, "GET", list, ""), 200)
	if strings.Contains(fmt.Sprint(listed), code) {
		t.Error("the list shows a card code")
	}
	card := cardsPath + "/" + fmt.Sprint(rows(listed, "items")[0]["id"])

	// The savings desk opens the account with it, and nobody else learns whose it is.
	scan := func(code string) map[string]any {
		t.Helper()
		return rows(w.must(w.call(teller, "POST", "/finance/savings/cards/lookup", `{"cardCode":"`+code+`"}`), 200), "items")[0]
	}
	if got := scan(code); got["studentId"] != child.String() || got["card"] != nil {
		t.Errorf("scanned %v with card %v", got["studentId"], got["card"])
	}
	lookup := `{"cardCode":"` + code + `"}`
	w.must(w.call(homeroom, "POST", "/finance/savings/cards/lookup", lookup), 200)
	w.must(w.call(w.subjects["homeroom_b"], "POST", "/finance/savings/cards/lookup", lookup), 404)

	// Who may do what.
	w.must(w.call(homeroom, "GET", list, ""), 403)
	w.must(w.call(homeroom, "POST", cardsPath, issueBody("student", child)), 403)
	w.must(w.call(homeroom, "POST", card+"/block", `{"reason":"lost"}`, "If-Match", `"1"`), 403)
	w.must(w.call(teller, "POST", cardsPath, issueBody("student", child)), 403)
	w.must(w.call(teller, "POST", card+"/replace", `{"reason":"lost"}`, "If-Match", `"1"`), 403)
	w.must(w.call(teller, "POST", card+"/block", `{"reason":"lost"}`), 428)
	w.must(w.call(teller, "POST", card+"/block", `{"reason":"lost"}`, "If-Match", `"9"`), 412)
	w.must(w.call(teller, "POST", card+"/block", `{"reason":"lost"}`, "If-Match", `"1"`), 200)
	w.refused(w.call(operator, "POST", card+"/replace", `{"reason":"lost"}`, "If-Match", `"2"`), 409, "card-blocked")
	if got, _ := scan(code)["card"].(map[string]any); got["status"] != "blocked" {
		t.Errorf("a blocked card scans as %v", got)
	}

	// The next card has another code. Replacing in one step does the same.
	second := rows(w.must(w.call(operator, "POST", cardsPath, issueBody("student", child)), 200), "items")[0]
	inner, _ := second["card"].(map[string]any)
	third := w.must(w.call(operator, "POST", cardsPath+"/"+fmt.Sprint(inner["id"])+"/replace", `{"reason":"damaged"}`, "If-Match", `"1"`), 200)
	if third["code"] == second["code"] || second["code"] == code {
		t.Error("a code was used twice")
	}
	if got := scan(fmt.Sprint(third["code"])); got["card"] != nil {
		t.Errorf("the replacement scans as %v", got["card"])
	}

	// Somebody who leaves takes no working card along.
	w.exec(`UPDATE people.student SET status='graduated' WHERE id=$1`, child)
	left := rows(w.must(w.call(operator, "GET", list, ""), 200), "items")[0]
	if left["blockedReason"] != "holder_left" {
		t.Errorf("the card of a graduate: %v", left["blockedReason"])
	}
	if got := rows(w.must(w.call(operator, "POST", cardsPath, issueBody("student", child)), 200), "items"); len(got) != 0 {
		t.Error("a graduate got a card")
	}
	w.refused(w.call(operator, "POST", cardsPath+"/"+fmt.Sprint(left["id"])+"/replace", `{"reason":"lost"}`, "If-Match", `"1"`), 409, "card-holder-left")

	// Every write is in the trail once, without a code.
	if n := w.count(`SELECT count(*) FROM audit.entry WHERE unit_id=$1 AND action LIKE 'people.card.%'`, w.unit); n != 5 {
		t.Errorf("%d card entries in the trail, want 5", n)
	}
	if n := w.count(`SELECT count(*) FROM audit.entry WHERE unit_id=$1 AND action LIKE 'people.card.%' AND changes::text LIKE '%'||$2||'%'`, w.unit, code); n != 0 {
		t.Errorf("%d card entries in the trail, want 0", n)
	}
}

// Another unit neither reads nor writes a card (spec 0026, AC-008).
func TestIdentityCardIsolation(t *testing.T) {
	t.Parallel()
	w := reportWorld{savingsWorld: savingsWorldOn(t, nil)}
	w.exec(`INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ('people.cards',$1,true)`, w.unit)
	w.must(w.call(w.subjects["operator"], "POST", cardsPath, issueBody("student", w.students["a1"])), 200)
	keptApart(t, w.db, w.unit, pgx.Identifier{"people", "card"})
}

// Two desks pressing at once leave the holder one working card, and a card row is never deleted (spec 0026, AC-019, AC-026).
func TestIdentityCardTwoDesksAtOnce(t *testing.T) {
	t.Parallel()
	w := reportWorld{savingsWorld: savingsWorldOn(t, nil)}
	w.exec(`INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ('people.cards',$1,true)`, w.unit)
	child := w.students["a1"]
	var codes [6]string
	var desks sync.WaitGroup
	for i := range codes {
		desks.Go(func() {
			got := rows(w.must(w.call(w.subjects["operator"], "POST", cardsPath, issueBody("student", child)), 200), "items")
			codes[i] = fmt.Sprint(got[0]["code"])
		})
	}
	desks.Wait()
	for _, code := range codes {
		if code != codes[0] {
			t.Error("two desks handed out two codes")
		}
	}
	if n := w.count(`SELECT count(*) FROM people.card WHERE unit_id=$1 AND holder_id=$2`, w.unit, child); n != 1 {
		t.Errorf("%d cards, want 1", n)
	}
	if n := w.count(`SELECT count(*) FROM information_schema.role_table_grants WHERE grantee='cendekia_app' AND table_schema='people' AND table_name='card' AND privilege_type IN ('DELETE','TRUNCATE')`); n != 0 {
		t.Error("the application may delete a card")
	}
}
