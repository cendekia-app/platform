// Package audit owns the tamper-evident audit trail: every write with actor, role, unit, time, source and old → new
// values, hash-chained per unit, plus the log of sensitive reads. Roadmap: EP-08.
package audit

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"

	"github.com/cendekia-app/platform/apps/backend/kernel/event"

	"github.com/cendekia-app/platform/apps/backend/modules/org"

	"github.com/cendekia-app/platform/apps/backend/modules/access"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/server"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit/internal/adapters/http"
	"github.com/cendekia-app/platform/apps/backend/modules/audit/internal/adapters/messaging"
	"github.com/cendekia-app/platform/apps/backend/modules/audit/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/audit/internal/application"
)

// Name is the module's name: its database schema, URL segment and log field.
const Name = "audit"

//go:embed migrations/*.sql
var migrations embed.FS

// Module is the audit module.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Platform, Requires: []string{"access", "org"}},
	fx.Provide(func(s Service) org.StructureAuditor { return officialAudit{s} }),
	fx.Provide(func(s Service) org.ProfileAuditor { return officialAudit{s} }),
	fx.Provide(func(s Service) org.OfficialAuditor { return officialAudit{s} }),
	fx.Provide(NewService, func(s Service) access.Auditor { return accessAudit{s} }),
	fx.Provide(newExports),
	app.ProvideRoutes(func(in viewIn, exports postgres.Exports) app.Routes {
		return app.Routes{
			Module: Name, Title: "Cendekia Audit API",
			Description: "The audit trail: every write with who made it, from where and what changed, hash-chained per unit " +
				"so no one can alter or remove an entry unnoticed, plus the log of reads of children's sensitive data.",
			Tags:      []*huma.Tag{{Name: "audit", Description: "Jejak audit"}},
			Contracts: func(c app.Contracts) { http.RegisterContracts(c, viewer(in), exports.Ready()) },
		}
	}),
	app.ProvideMigrations(Name, migrations),
	app.ProvideOutbox(Name),
	fx.Invoke(subscribe),
)

type subscribeIn struct {
	fx.In
	Bus     event.Bus     `optional:"true"`
	Pool    *pgxpool.Pool `optional:"true"`
	Exports postgres.Exports
}

// subscribe does nothing without a bus and a database, as when the API is only described.
func subscribe(in subscribeIn) error {
	if in.Bus == nil || in.Pool == nil {
		return nil
	}
	if err := in.Exports.Subscribe(in.Bus); err != nil {
		return fmt.Errorf("subscribe audit exports: %w", err)
	}
	return messaging.SubscribeGrants(in.Bus, in.Pool)
}

type viewIn struct {
	fx.In
	Pool    *pgxpool.Pool  `optional:"true"`
	Console db.ConsolePool `optional:"true"`
}

// viewer is nil without a database, which leaves the lists unavailable.
func viewer(in viewIn) http.Viewer {
	if in.Pool == nil {
		return nil
	}
	return postgres.Viewer{Pool: in.Pool, Console: in.Console.Or(in.Pool), Actor: actor}
}

// ErrNoActor means the context names nobody, so a write cannot be attributed and must fail.
var ErrNoActor = errors.New("audit: no actor in context")

// ErrNoUnit means a read has no unit to be logged under.
var ErrNoUnit = errors.New("audit: scope names no unit")

// maxReadTargets is how many target IDs a read entry keeps; the count is always kept.
const maxReadTargets = 200

type service struct {
	recorder *application.Recorder
	pool     *pgxpool.Pool
}

func peopleFields(fields map[string][]string) {
	fields["people.biodata.update"] = []string{"part"}
	fields["people.sensitive_biodata.update"] = []string{"part"}
	for _, op := range []string{"create", "block", "replace"} {
		fields["people.card."+op] = []string{"status", "reason"}
	}
}

// Keep activation evidence, counts and custody state changes. Free text and personal
// fields remain redacted by default (0009 FR-005).
func NewService(pool *pgxpool.Pool) Service {
	fields := map[string][]string{
		"org.institution.create":       {"foundationId"},
		"org.unit.create":              {"institutionId", "level", "npsn", "nsm"},
		"org.unit.move":                {"institutionId"},
		"org.fee_authority.propose":    {"authorityId", "revision", "status", "ownership", "allowedFeeKinds", "validFrom", "validThrough"},
		"org.fee_authority.decide":     {"authorityId", "revision", "status", "ownership", "allowedFeeKinds", "validFrom", "validThrough"},
		"org.unit.update":              {"timeZone", "level", "npsn", "nsm"},
		"org.unit_identity.update":     {"npsn", "nsm"},
		"billing.client_report.create": {"foundationId", "month", "availability", "backupDaysSucceeded", "restoreDrillOutcome", "version"},
		"billing.client_report.update": {"sentAt", "sentChannel", "version"},
		"billing.activation_record.create": {
			"id", "unitId", "foundationId", "activatedOn", "studentsSubmitted", "studentsRecorded",
			"classGroupsSubmitted", "classGroupsRecorded", "studentCompleteness", "classGroupCompleteness",
			"regionalCheckId", "deploymentEvidenceId", "signedDocumentUploadId", "supersedes", "recordedBy", "createdAt",
		},
		"entitlement.agreement.create":  {"foundationId", "reference", "planCode", "studentQuota", "startsOn", "endsOn"},
		"entitlement.agreement.update":  {"reference", "planCode", "studentQuota", "startsOn", "endsOn"},
		"entitlement.activation.create": {"agreementId", "unitId", "module", "startsOn", "endsOn"},
		"entitlement.activation.update": {"startsOn", "endsOn"},
		"entitlement.flag.update":       {"key", "unitId", "enabled", "removed"},
	}
	for _, op := range []string{"create", "update"} {
		fields["privacy.incident."+op] = []string{
			"foundationId", "severity", "status", "processorAwareAt", "controllerAwareAt", "publicNoticeRequired", "affectedSubjectCount",
		}
	}
	fields["privacy.incident_notice.send"] = []string{"status", "recipient", "channel"}
	for _, action := range []string{"propose", "approve", "reject", "withdraw"} {
		fields["setting.policy."+action] = []string{
			"effectiveFrom", "value.choice", "value.choices[]", "value.amount", "value.noLimit", "value.timeOfDay",
			"value.dates[]", "value.denominations[].value", "value.denominations[].form", "value.weekdays[]", "value.integer", "value.boolean",
		}
	}
	for _, action := range []string{"handover.create", "handover.count", "handover.correct", "handover.resolve", "handover.cancel", "day_close.create", "day_close.recount", "day_close.lock", "shortage.settle", "bank_account.create", "cash_transfer.create"} {
		fields["finance."+action] = []string{"status", "version"}
	}
	for _, action := range []string{"payout_batch.create", "payout_batch.approve", "payout_batch.reject", "payout_batch.cancel", "payout_batch.close", "payout.pay", "payout.pin_failure"} {
		fields["finance."+action] = []string{"status", "version"}
	}
	for _, op := range []string{"create", "update", "cancel"} {
		fields["org.official."+op] = []string{"position", "effectiveFrom", "status", "identifierKind"}
	}
	commit := make([]string, 0, 7+4*6)
	commit = append(commit, "kind", "source", "created", "updated", "unchanged", "excluded", "labelSupplied")
	for _, sheet := range []string{"students", "guardians", "staff", "class_groups"} {
		for _, action := range []string{"create", "update", "unchanged", "excluded", "warning", "error"} {
			commit = append(commit, "counts."+sheet+"."+action)
		}
	}
	fields["importer.import.commit"] = commit
	admissionFields(fields)
	gradingFields(fields)
	examFields(fields)
	learningFields(fields)
	affairsFields(fields)
	administrationFields(fields)
	libraryFields(fields)
	integrationFields(fields)
	hrFields(fields)
	payrollFields(fields)
	preschoolFields(fields)
	tahfizhFields(fields)
	boardingFields(fields)
	fields["inclusive.support_teacher.update"] = []string{"teachers"}
	courseFields(fields)
	vocationalFields(fields)
	communicationFields(fields)
	peopleFields(fields)
	rosterFields(fields)
	for _, op := range []string{"create", "update", "revoke", "expire"} {
		fields["access.membership."+op] = []string{"roles"}
	}
	for _, kind := range []string{"invitation", "board_invitation", "account"} {
		for _, op := range []string{"create", "resend", "revoke", "accept", "expire", "deactivate", "reactivate", "reset", "relink"} {
			fields["auth."+kind+"."+op] = []string{"status"}
		}
	}
	return &service{recorder: application.NewRecorder(application.NewPolicy(fields)), pool: pool}
}

// rosterFields keeps names of years, grades and classes, days and states; what an event says stays out of the trail.
func rosterFields(fields map[string][]string) {
	for _, op := range []string{"create", "update", "activate"} {
		fields["roster.school_year."+op] = []string{
			"label", "startsOn", "endsOn", "status",
			"semester1StartsOn", "semester1EndsOn", "semester2StartsOn", "semester2EndsOn",
		}
	}
	for _, op := range []string{"create", "update", "archive", "homeroom"} {
		fields["roster.class_group."+op] = []string{"schoolYearId", "gradeLevelId", "label", "capacity", "archived", "staffId", "effectiveFrom"}
	}
	for _, op := range []string{"create", "decide", "submit", "return", "lock"} {
		fields["roster.rollover."+op] = []string{"sourceYearId", "targetYearId", "status"}
	}
	for _, op := range []string{"create", "update", "remove"} {
		fields["roster.school_event."+op] = []string{"kind", "startsOn", "endsOn", "removed"}
	}
	for _, op := range []string{"create", "update", "archive"} {
		fields["roster.grade_level."+op] = []string{"code", "label", "position", "archived"}
	}
	fields["roster.semester.update"] = []string{"startsOn", "endsOn"}
}

// admissionFields keeps the counts, days and states of an intake; names and reasons stay redacted.
func admissionFields(fields map[string][]string) {
	for _, op := range []string{"create", "update", "publish"} {
		fields["admission.intake."+op] = []string{"status", "seats", "order", "opensOn", "endsOn"}
	}
	for _, action := range []string{"admission.application.create", "admission.application.review", "admission.application.convert"} {
		fields[action] = []string{"number", "status", "from", "documentsSeen", "studentId"}
	}
	fields["admission.application.review"] = append(fields["admission.application.review"], "codeRenewed")
	fields["admission.portal.update"] = []string{"address", "published"}
	fields["admission.ranking.preview"] = []string{"status", "rows", "offerUntil", "tieBroken"}
	fields["admission.ranking.publish"] = []string{"status", "rows", "offerUntil", "tieBroken", "number", "from", "documentsSeen"}
}

// communicationFields keeps who an announcement was for; and who wrote a message; the text stays out of the trail.
func communicationFields(fields map[string][]string) {
	for _, op := range []string{"create", "update", "publish", "withdraw"} {
		fields["communication.announcement."+op] = []string{"audience", "status"}
	}
	fields["communication.message.create"] = []string{"author"}
}

// gradingFields keeps the counts and states of subjects, scores and reports; names, scores and texts stay redacted.
func gradingFields(fields map[string][]string) {
	for _, op := range []string{"create", "update"} {
		fields["academic.subject."+op] = []string{"code", "category", "reporting", "sequence", "archived"}
	}
	fields["academic.teaching.update"] = []string{"subjects"}
	fields["academic.lesson_hour.update"] = []string{"days"}
	fields["academic.timetable.update"] = []string{"lessons"}
	fields["academic.journal.create"] = []string{"outcome"}
	fields["academic.journal.update"] = []string{"outcome"}
	fields["grading.gradebook.plan"] = []string{"assessments", "removed", "method", "passing"}
	fields["grading.gradebook.score"] = []string{"scores", "descriptions"}
	fields["grading.gradebook.receive"] = []string{"scores", "assessments"}
	fields["grading.gradebook.submit"] = []string{"status", "pupils"}
	fields["grading.gradebook.return"] = []string{"status"}
	fields["grading.gradebook.rubric"] = []string{"attached"}
	fields["grading.rubric.create"] = []string{"criteria", "retired"}
	fields["grading.rubric.update"] = []string{"criteria", "retired"}
	fields["grading.report_card.update"] = []string{"pupils"}
	fields["grading.report_card.submit"] = []string{"status", "pupils"}
	fields["grading.report_card.publish"] = []string{"status", "pupils", "issued"}
	fields["grading.report_card.return"] = []string{"status", "from"}
}

// examFields keeps counts and states; questions, answers and marks stay out of the trail.
func examFields(fields map[string][]string) {
	fields["exam.question.create"] = []string{"questions"}
	fields["exam.question.update"] = []string{"shared", "archived"}
	fields["exam.paper.create"] = []string{"minutes"}
	fields["exam.paper.update"] = []string{"questions", "minutes", "shared"}
	fields["exam.paper.finalize"] = []string{"status", "questions"}
	fields["exam.paper.reopen"] = []string{"status"}
	fields["exam.sitting.create"] = []string{"heldOn", "onScreen", "guard"}
	fields["exam.sitting.update"] = []string{"heldOn", "onScreen", "guard"}
	fields["exam.sitting.release"] = nil
	fields["exam.sitting.extend"] = []string{"minutes"}
	fields["exam.sitting.answer"] = []string{"pupils", "answers"}
	fields["exam.sitting.send"] = []string{"pupils"}
	fields["exam.sitting.rubric"] = []string{"attached"}
}

// learningFields keeps counts, days and states; texts and scores stay out of the trail.
func learningFields(fields map[string][]string) {
	fields["learning.plan.create"] = []string{"shared"}
	fields["learning.plan.update"] = []string{"shared", "archived"}
	fields["learning.schedule.update"] = []string{"meetings", "planned"}
	fields["learning.assignment.create"] = []string{"classes", "dueOn", "onScreen"}
	fields["learning.assignment.update"] = []string{"dueOn", "scored", "onScreen"}
	fields["learning.assignment.record"] = []string{"pupils"}
	fields["learning.assignment.send"] = []string{"pupils"}
	fields["learning.assignment.rubric"] = []string{"attached"}
}

// affairsFields keeps counts, days and outcomes. Names, texts and points stay out, and a counselling note says nothing at all.
func affairsFields(fields map[string][]string) {
	fields["affairs.policy.update"] = []string{"rules", "steps"}
	fields["affairs.incident.create"] = []string{"happenedOn"}
	fields["affairs.incident.update"] = []string{"happenedOn"}
	fields["affairs.incident.conclude"] = []string{"outcome"}
	fields["affairs.achievement.create"] = []string{"pupils"}
	fields["affairs.achievement.update"] = []string{"pupils"}
	fields["affairs.club.create"] = []string{"archived"}
	fields["affairs.club.update"] = []string{"archived"}
	fields["affairs.club.members"] = []string{"members"}
	fields["affairs.club.meeting"] = []string{"day", "members"}
}

// administrationFields keeps kinds, counts and states; names, texts, numbers and marks stay out.
func administrationFields(fields map[string][]string) {
	fields["administration.letter.create"] = []string{"kind"}
	fields["administration.graduation.create"] = []string{"pupils"}
	for _, op := range []string{"update", "submit", "return", "issue", "void", "diplomas"} {
		fields["administration.letter."+op] = []string{"status"}
		fields["administration.graduation."+op] = []string{"status", "pupils"}
	}
}

// libraryFields keeps counts, days and states. Who reads what stays out.
func libraryFields(fields map[string][]string) {
	fields["library.book.create"] = []string{"copies"}
	fields["library.book.update"] = []string{"copies", "lendable"}
	fields["library.book.import"] = []string{"books", "copies", "skipped"}
	fields["library.copy.update"] = []string{"status"}
	fields["library.rules.update"] = []string{"pupilBooks", "pupilDays", "staffBooks", "staffDays"}
	fields["library.loan.create"] = []string{"dueOn", "againstRules"}
	fields["library.loan.renew"] = []string{"dueOn"}
	fields["library.loan.end"] = []string{"status"}
}

// integrationFields keeps who may read what, until when and why, so that a school can account for it. No secret enters the trail.
func integrationFields(fields map[string][]string) {
	fields["integration.key.create"] = []string{"receiver", "purpose", "data", "test", "expiresOn"}
	fields["integration.key.approve"] = []string{"status"}
	fields["integration.key.revoke"] = []string{"status"}
	fields["integration.webhook.create"] = []string{"address", "events"}
	fields["integration.webhook.update"] = []string{"on"}
}

// hrFields keeps states and days. What kind of leave somebody takes can be about their health, so it stays out.
func hrFields(fields map[string][]string) {
	fields["hr.credential.update"] = []string{"kind"}
	fields["hr.employment.update"] = []string{"status"}
	for _, op := range []string{"create", "update", "end"} {
		fields["hr.contract."+op] = []string{"kind", "startsOn", "endsOn"}
	}
	for _, op := range []string{"create", "decide", "withdraw"} {
		fields["hr.leave."+op] = []string{"status", "startsOn", "endsOn", "days"}
	}
	fields["hr.leave_rule.update"] = []string{"annualDays", "afterMonths"}
}

// payrollFields keeps months, states and counts. No amount of a person enters the trail.
func payrollFields(fields map[string][]string) {
	fields["payroll.component.create"] = []string{"kind"}
	fields["payroll.component.update"] = []string{"archived"}
	fields["payroll.setup.update"] = []string{"components"}
	fields["payroll.rate.update"] = []string{"month"}
	for _, op := range []string{"create", "rebuild", "adjust", "submit", "decide", "pay"} {
		fields["payroll.run."+op] = []string{"month", "status"}
	}
}

// preschoolFields keeps counts, days and ways; names of collectors, notes and observations stay out of the trail.
func preschoolFields(fields map[string][]string) {
	fields["preschool.arrival.create"] = []string{"pupils"}
	fields["preschool.pickup.create"] = []string{"byGuardian"}
	fields["preschool.gate_record.void"] = []string{"kind"}
	fields["preschool.collector.create"] = []string{"firstDay", "lastDay", "via"}
	fields["preschool.diary.update"] = []string{"day", "sent"}
	fields["preschool.observation.create"] = []string{"aspects"}
	fields["preschool.observation.update"] = []string{"aspects"}
	fields["preschool.observation.discard"] = []string{"aspects"}
}

// tahfizhFields keeps counts, kinds and results; names of circles and notes stay out of the trail.
func tahfizhFields(fields map[string][]string) {
	fields["tahfizh.halaqah.create"] = []string{"pupils", "archived"}
	fields["tahfizh.halaqah.update"] = []string{"pupils", "archived"}
	fields["tahfizh.deposit.create"] = []string{"kind"}
	fields["tahfizh.exam.create"] = []string{"passed"}
	fields["tahfizh.goal.update"] = []string{"juz"}
}

// courseFields keeps kinds, days and counts; names, reasons and scores stay out of the trail.
func courseFields(fields map[string][]string) {
	for _, op := range []string{"create", "update"} {
		fields["course.programme."+op] = []string{"kind", "materials", "pass", "share", "archived"}
		fields["course.cohort."+op] = []string{"programme", "starts"}
	}
	fields["course.accreditation.update"] = []string{"until"}
	fields["course.learner.create"] = []string{"cohort", "joined"}
	fields["course.learner.end"] = []string{"left"}
	fields["course.session.create"] = []string{"sessions", "first"}
	fields["course.attendance.update"] = []string{"learners"}
	fields["course.score.update"] = []string{"materials"}
	fields["course.certificate.create"] = []string{"kind"}
}

// vocationalFields keeps days, kinds and counts; names, notes, scores and outcomes stay out of the trail.
func vocationalFields(fields map[string][]string) {
	for _, op := range []string{"create", "update"} {
		fields["vocational.partner."+op] = []string{"kind", "archived"}
		fields["vocational.vacancy."+op] = []string{"partner", "until", "closed"}
		fields["vocational.placement."+op] = []string{"partner", "starts", "ends", "mode"}
		fields["vocational.test."+op] = []string{"on", "pattern", "students"}
	}
	fields["vocational.result.update"] = []string{"on", "pattern", "students"}
	fields["vocational.journal.read"] = []string{"entries"}
	fields["vocational.journal.update"] = []string{"day"}
	fields["vocational.visit.update"] = []string{"day", "way"}
	fields["vocational.assessment.update"] = []string{"on"}
}

// boardingFields keeps counts, kinds and who goes along; names, reasons and health data stay out of the trail.
func boardingFields(fields map[string][]string) {
	fields["boarding.dormitory.create"] = []string{"rooms", "archived"}
	fields["boarding.dormitory.update"] = []string{"rooms", "archived"}
	fields["boarding.resident.update"] = []string{"resident"}
	fields["boarding.leave.create"] = []string{"kind", "company"}
	for _, state := range []string{"approved", "refused", "cancelled", "outside", "returned"} {
		fields["boarding.leave."+state] = []string{"kind"}
	}
	fields["boarding.health_keeper.update"] = []string{"keepers"}
}

// actor reads who acts from ctx: tenancy.ActorFrom, else the signed-in subject as staff. Console scope is a console
// actor.
func actor(ctx context.Context) (application.Actor, error) {
	a, ok := tenancy.ActorFrom(ctx)
	if !ok {
		subject, signedIn := tenancy.SubjectFrom(ctx)
		if !signedIn {
			return application.Actor{}, ErrNoActor
		}
		a = tenancy.Actor{Kind: tenancy.ActorUser, Subject: subject}
	}
	out := application.Actor{Subject: a.Subject, Role: a.Role, IP: a.IP, UserAgent: a.UserAgent}
	if !out.IP.IsValid() {
		out.IP = server.ClientIP(ctx)
	}
	switch {
	case a.Kind == tenancy.ActorSystem:
		out.Kind = "system"
	case tenancy.IsConsoleIdentity(ctx) || tenancy.IsConsole(ctx) && !tenancy.HasTenantOrigin(ctx):
		// A tenant scope wins over the console flag: the entry is staff work in that unit.
		out.Kind = "console"
	case a.Role == "guardian", a.Role == "student":
		out.Kind = a.Role
	default:
		out.Kind = "staff"
	}
	return out, nil
}

// Record appends e in tx. In a tenant scope the entry joins the scope unit's chain whatever e.Unit says (FR-004).
func (s *service) Record(ctx context.Context, tx pgx.Tx, e Entry) error {
	who, err := actor(ctx)
	if err != nil {
		return err
	}
	changes := make([]application.Change, len(e.Changes))
	for i, c := range e.Changes {
		changes[i] = application.Change{Field: c.Field, Old: c.Old, New: c.New, Secret: c.Secret}
	}
	var unit *value.ID
	// A tenant transaction always writes to its scope unit's chain; only console and system writes may name a unit.
	if e.Unit != nil && !tenancy.HasTenantOrigin(ctx) {
		u := *e.Unit
		unit = &u
	}
	if err := s.recorder.Record(ctx, postgres.NewChain(tx), who, unit, e.Action, e.TargetType, e.TargetID, changes, e.Note); err != nil {
		return fmt.Errorf("record %s: %w", e.Action, err)
	}
	return nil
}

// readUnits is where a read is logged: the scope's unit, or each unit a foundation scope may read, so every unit's
// principal sees the reads of its data.
func readUnits(ctx context.Context) ([]value.ID, error) {
	scope, ok := tenancy.From(ctx)
	switch {
	case !ok:
		return nil, ErrNoUnit
	case scope.Unit != (value.ID{}):
		return []value.ID{scope.Unit}, nil
	case len(scope.Units) > 0:
		return scope.Units, nil
	}
	return nil, ErrNoUnit
}

// RecordRead commits r in its own transaction, so the entry stays even when the caller's read fails afterwards.
func (s *service) RecordRead(ctx context.Context, r Read) error {
	who, err := actor(ctx)
	if err != nil {
		return err
	}
	scope, _ := tenancy.From(ctx)
	if scope.Support != "" || scope.SupportGrantID != (value.ID{}) {
		if scope.SupportGrantID == (value.ID{}) || scope.Support == "" {
			return ErrNoActor
		}
		r.Purpose = "support"
		r.SupportGrantID = &scope.SupportGrantID
	} else if r.Purpose == "support" || r.SupportGrantID != nil {
		return ErrNoActor
	}
	// An empty slice, never nil: a nil slice is SQL NULL and violates NOT NULL on a count-only read.
	ids := make([]value.ID, min(len(r.TargetIDs), maxReadTargets))
	copy(ids, r.TargetIDs)
	count := max(r.TargetCount, int32(min(len(r.TargetIDs), math.MaxInt32)))
	units, err := readUnits(ctx)
	if err != nil {
		return err
	}
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if err := db.ScopeTx(ctx, tx); err != nil {
			return err
		}
		row := postgres.ReadRow{Operation: r.Operation, Purpose: r.Purpose, TargetType: r.TargetType, Targets: ids, Count: count, Grant: r.SupportGrantID}
		if r.Export != nil {
			row.Export = r.Export
		}
		for _, unit := range units {
			if err := postgres.LogRead(ctx, tx, who, unit, row); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("record read %s: %w", r.Operation, err)
	}
	return nil
}

type accessAudit struct{ Service }

func (a accessAudit) RecordAccess(ctx context.Context, tx pgx.Tx, action string, id value.ID, before, after []string) error {
	entry := Entry{Action: action, TargetType: action[:strings.LastIndexByte(action, '.')], TargetID: id}
	if before != nil || after != nil {
		old, err := json.Marshal(before)
		if err != nil {
			return fmt.Errorf("encode old roles: %w", err)
		}
		next, err := json.Marshal(after)
		if err != nil {
			return fmt.Errorf("encode new roles: %w", err)
		}
		entry.Changes = []Change{{Field: "roles", Old: old, New: next}}
	}
	return a.Record(ctx, tx, entry)
}

type officialAudit struct{ Service }

func (a officialAudit) RecordOfficial(ctx context.Context, tx pgx.Tx, action string, id value.ID, before, after map[string]string) error {
	entry := Entry{Action: action, TargetType: "org.official", TargetID: id}
	return a.recordFields(ctx, tx, entry, before, after, []string{"position", "effectiveFrom", "status", "name", "staffId", "identifierKind", "identifier", "identifierEvidenceRef"})
}
func (a officialAudit) RecordProfile(ctx context.Context, tx pgx.Tx, id value.ID, before, after map[string]string) error {
	return a.recordFields(ctx, tx, Entry{Action: "org.unit.update", TargetType: "org.unit", TargetID: id}, before, after, []string{"address", "phone", "email", "website", "letterheadTagline", "timeZone", "logoKey"})
}
func (a officialAudit) recordFields(ctx context.Context, tx pgx.Tx, entry Entry, before, after map[string]string, fields []string) error {
	for _, field := range fields {
		if before[field] == after[field] {
			continue
		}
		old, err := json.Marshal(before[field])
		if err != nil {
			return fmt.Errorf("encode prior field: %w", err)
		}
		next, err := json.Marshal(after[field])
		if err != nil {
			return fmt.Errorf("encode updated field: %w", err)
		}
		entry.Changes = append(entry.Changes, Change{Field: field, Old: old, New: next, Secret: field == "staffId" || field == "phone" || field == "email" || field == "address" || field == "name" || field == "identifier" || field == "identifierEvidenceRef"})
	}
	return a.Record(ctx, tx, entry)
}

func (a officialAudit) RecordStructure(ctx context.Context, tx pgx.Tx, action string, id value.ID, before, after map[string]string) error {
	entry := Entry{Action: action, TargetID: id}
	switch action {
	case "org.foundation.create", "org.foundation.update":
		entry.TargetType = "org.foundation"
	case "org.institution.create", "org.institution.update":
		entry.TargetType = "org.institution"
	case "org.unit.create", "org.unit.update", "org.unit.move", "org.unit_identity.update", "org.fee_authority.propose", "org.fee_authority.decide":
		entry.TargetType = "org.unit"
		entry.Unit = &id
	default:
		return fmt.Errorf("unknown structure action %q", action)
	}
	return a.recordFields(ctx, tx, entry, before, after, []string{"foundationId", "institutionId", "name", "level", "npsn", "nsm", "regency", "authorityId", "revision", "status", "ownership", "allowedFeeKinds", "validFrom", "validThrough"})
}

type exportOptions struct {
	fx.In
	Pool    *pgxpool.Pool `optional:"true"`
	Files   TrailFiles    `optional:"true"`
	Service Service       `optional:"true"`
}

func newExports(in exportOptions) postgres.Exports {
	return postgres.Exports{Pool: in.Pool, Files: in.Files, Audit: func(ctx context.Context, tx pgx.Tx, id value.ID) error {
		return in.Service.Record(ctx, tx, Entry{Action: "audit.entry.export", TargetType: "audit.export", TargetID: id})
	}}
}
