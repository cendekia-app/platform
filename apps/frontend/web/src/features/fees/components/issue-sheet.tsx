import type { FeeBillPreview, FeeBillRun, FeePlan } from "@cendekia/api-client/finance";
import { formatIsoDate, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import {
  Dialog,
  DialogBody,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@cendekia/ui/components/dialog";
import { Field } from "@cendekia/ui/components/field";
import { Notice } from "@cendekia/ui/components/notice";
import { Progress } from "@cendekia/ui/components/progress";
import { Segmented } from "@cendekia/ui/components/segmented";
import { Select } from "@cendekia/ui/components/select";
import { StepTrail } from "@cendekia/ui/components/wizard";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";

import { errorMessage, FormError, isClientError } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { Facts } from "~/components/display/fact-list";
import { CheckList } from "~/components/forms/check-list";
import { Failure } from "~/components/forms/form-sheet";
import { useCommand } from "~/components/forms/use-command";

import { activePlans, classGroups, issueRun, previewRun } from "../hooks/fees-api";
import { currentPeriod, dayText, dueOf, periodsOf, periodText } from "../model/periods";

type Choice = {
  plan: FeePlan;
  period: string;
  classes: string[] | undefined;
  dueOn: string | undefined;
};
type Checked = { choice: Choice; preview: FeeBillPreview };

function choose(plan: FeePlan, today: string, period = currentPeriod(plan, today) ?? ""): Choice {
  return { plan, period, classes: undefined, dueOn: undefined };
}

/** The steps the server takes: check who is billed, then issue the bills; trying again goes on where issuing stopped. */
function useBillRun(unit: string, onIssued: () => void) {
  const [checked, setChecked] = useState<Checked>();
  const [run, setRun] = useState<FeeBillRun>();
  const [refused, setRefused] = useState<string>();
  const check = useCommand<Choice, Checked>({
    send: async (key, { plan, period, classes, dueOn }) => {
      if (classes?.length === 0) throw new FormError(m.fee_run_classes_pick());
      const preview = await previewRun(unit, key, {
        feePlanId: plan.id,
        occurrence: period,
        scopeMode: classes ? "class_groups" : "plan_eligible",
        classGroupIds: classes,
        dueOn,
      });
      return { choice: { plan, period, classes, dueOn }, preview };
    },
    done: (next) => {
      issue.changed();
      setRefused(undefined);
      setChecked(next);
    },
  });
  const issue = useCommand<Checked, FeeBillRun>({
    send: (key, { choice: { plan, period }, preview }) =>
      issueRun(
        unit,
        key,
        {
          feePlanId: plan.id,
          occurrence: period,
          previewId: preview.previewId,
          previewDigest: preview.previewDigest,
        },
        preview,
        setRun,
      ).catch(stopped),
    done: settle,
  });
  // A refusal means something changed since the review, so the treasurer reviews what is left. Without an answer the run
  // stays on screen, and trying again picks it up where it stopped.
  function stopped(error: unknown): never {
    if (isClientError(error)) {
      setRun(undefined);
      setChecked(undefined);
      setRefused(errorMessage(error));
    }
    throw error;
  }
  function settle(result: FeeBillRun) {
    toast.success(m.fee_run_done({ count: result.issuedCount }));
    onIssued();
  }
  return { checked, setChecked, run, check, issue, refused };
}

/** Bills a whole period in two steps: choose, then see who will and will not be billed before anything is issued. */
export function IssueSheet({
  unit,
  onIssued,
  onClose,
}: {
  unit: string;
  onIssued: () => void;
  onClose: () => void;
}) {
  const [today] = useState(() => formatIsoDate(new Date()));
  const [choice, setChoice] = useState<Choice>();
  const { checked, setChecked, run, check, issue, refused } = useBillRun(unit, onIssued);
  const query = useQuery({
    queryKey: ["fees", unit, "active-plans"],
    queryFn: () => activePlans(unit),
    gcTime: 0,
  });
  const first = query.data?.[0];
  const now = choice ?? (first && choose(first, today));
  const busy = check.busy || issue.busy;
  const set = (patch: Partial<Choice>) => {
    if (!now) return;
    check.changed();
    setChoice({ ...now, ...patch });
  };
  return (
    <Dialog open onOpenChange={(visible) => !visible && !busy && onClose()}>
      <DialogContent size="lg" aria-describedby={undefined}>
        <DialogHeader>
          <DialogTitle>{m.fee_invoice_issue()}</DialogTitle>
        </DialogHeader>
        <div className="@container border-b px-6 py-3">
          <StepTrail
            steps={[
              { key: "choose", label: m.fee_step_choose() },
              { key: "review", label: m.step_review() },
            ]}
            current={checked ? 1 : 0}
            onStep={(step) => {
              if (step || busy || run) return;
              issue.changed();
              setChecked(undefined);
            }}
          />
        </div>
        <DialogBody>
          {run ? (
            <Running run={run} busy={busy} failure={issue.failure} />
          ) : checked ? (
            <Preview {...checked} failure={issue.failure} />
          ) : (
            <ListState
              query={query}
              explain={errorMessage}
              empty={
                query.data?.length === 0 ? (
                  <p className="text-sm text-muted-foreground">{m.fee_run_no_plan()}</p>
                ) : undefined
              }
            >
              {(plans) =>
                now && (
                  <fieldset disabled={busy} className="flex min-w-0 flex-col gap-5">
                    <Choose
                      unit={unit}
                      plans={plans}
                      choice={now}
                      today={today}
                      set={set}
                      pick={(plan) => {
                        check.changed();
                        setChoice(choose(plan, today));
                      }}
                    />
                    <Failure text={check.failure ?? refused} />
                  </fieldset>
                )
              }
            </ListState>
          )}
        </DialogBody>
        <DialogFooter>
          {run ? (
            <Button
              className="sm:ml-auto"
              variant="primary"
              loading={busy}
              onClick={() => checked && issue.run(checked)}
            >
              {m.fee_run_resume()}
            </Button>
          ) : checked ? (
            <Confirm
              preview={checked.preview}
              busy={busy}
              issuing={issue.busy}
              onBack={() => {
                issue.changed();
                setChecked(undefined);
              }}
              onIssue={() => issue.run(checked)}
            />
          ) : (
            <Review
              ready={!!now}
              busy={busy}
              onReview={() => now && check.run(now)}
              onClose={onClose}
            />
          )}
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}

function Review({
  ready,
  busy,
  onReview,
  onClose,
}: {
  ready: boolean;
  busy: boolean;
  onReview: () => void;
  onClose: () => void;
}) {
  return (
    <>
      <Button variant="ghost" disabled={busy} onClick={onClose}>
        {m.period_cancel()}
      </Button>
      <Button
        className="sm:ml-auto"
        variant="primary"
        disabled={!ready}
        loading={busy}
        onClick={onReview}
      >
        {m.fee_run_check()}
      </Button>
    </>
  );
}

/** Issues what was reviewed, or goes back to choose again. */
function Confirm({
  preview,
  busy,
  issuing,
  onBack,
  onIssue,
}: {
  preview: Checked["preview"];
  busy: boolean;
  issuing: boolean;
  onBack: () => void;
  onIssue: () => void;
}) {
  return (
    <>
      <Button variant="ghost" disabled={busy} onClick={onBack}>
        {m.fee_run_back()}
      </Button>
      <Button
        className="sm:ml-auto"
        variant="primary"
        disabled={!preview.totalEligibleCount && !preview.openRun}
        loading={issuing}
        onClick={onIssue}
      >
        {preview.totalEligibleCount
          ? m.fee_run_submit({ count: preview.totalEligibleCount })
          : preview.openRun
            ? m.fee_run_close()
            : m.fee_run_submit({ count: 0 })}
      </Button>
    </>
  );
}

function Choose({
  unit,
  plans,
  choice,
  today,
  set,
  pick,
}: {
  unit: string;
  plans: FeePlan[];
  choice: Choice;
  today: string;
  set: (patch: Partial<Choice>) => void;
  pick: (plan: FeePlan) => void;
}) {
  const { plan, period, classes, dueOn } = choice;
  const groups = useQuery({
    queryKey: ["fees", unit, "classes", plan.schoolYearId],
    queryFn: () => classGroups(unit, plan.schoolYearId),
    enabled: classes !== undefined,
  });
  // Until a day is chosen the server settles it: the schedule, or the first day the books are open for.
  const scheduled = dueOf(plan, period) ?? today;
  const levels = plan.targetScope?.gradeLevelIds;
  const periods = periodsOf(plan);
  return (
    <>
      <Field label={m.fee_type()}>
        <Select
          value={plan.id}
          onValueChange={(id) => {
            const next = plans.find((row) => row.id === id);
            if (next) pick(next);
          }}
          options={plans.map(({ id, title, amount }) => ({
            value: id,
            label: title,
            hint: formatRupiah(amount),
          }))}
        />
      </Field>
      {periods.length > 1 && (
        <Field label={m.fee_period()}>
          <Select
            value={period}
            onValueChange={(to) => set({ ...choose(plan, today, to), classes })}
            options={periods.map((value) => ({ value, label: periodText(value) }))}
          />
        </Field>
      )}
      <Field label={m.fee_due()}>
        <DatePicker
          value={dueOn ?? (scheduled < today ? today : scheduled)}
          onChange={(day) => set({ dueOn: day })}
          min={scheduled < today ? today : scheduled}
        />
      </Field>
      <div className="flex flex-col gap-1.5">
        <span className="text-sm font-medium">{m.fee_run_who()}</span>
        <Segmented
          fill
          label={m.fee_run_who()}
          value={classes ? "classes" : "plan"}
          onChange={(to) => set({ classes: to === "classes" ? [] : undefined })}
          options={[
            { value: "plan", label: m.fee_run_plan() },
            { value: "classes", label: m.fee_run_classes() },
          ]}
        />
      </div>
      {classes && (
        <ListState query={groups} explain={errorMessage}>
          {(rows) => (
            <CheckList
              label={m.fee_run_classes()}
              options={rows
                .filter((row) => !row.archived && (!levels || levels.includes(row.gradeLevelId)))
                .map(({ id, name }) => ({ value: id, label: name }))}
              value={classes}
              onChange={(next) => set({ classes: next })}
            />
          )}
        </ListState>
      )}
    </>
  );
}

function Preview({ choice, preview, failure }: Checked & { failure: string | undefined }) {
  const billed = preview.rows.filter(({ rowStatus }) => rowStatus === "eligible");
  const skipped = [
    { label: m.fee_run_already(), count: preview.alreadyBilledCount },
    { label: m.fee_run_not_eligible(), count: preview.notEligibleCount },
    { label: m.fee_run_refused(), count: preview.processingRefusedCount },
  ].filter(({ count }) => count > 0);
  return (
    <div className="flex flex-col gap-5">
      {preview.openRun && (
        <Notice
          tone="info"
          title={m.fee_run_open({
            done: preview.openRun.issuedCount,
            total: preview.openRun.totalEligibleCount,
          })}
        />
      )}
      <div className="flex flex-col gap-1 rounded-lg bg-subtle p-4">
        <span className="text-sm text-muted-foreground">
          {choice.plan.title}
          {choice.period !== "once" && `, ${periodText(choice.period)}`}
        </span>
        <strong className="text-2xl font-semibold tabular">
          {formatRupiah(preview.totalNetAmount)}
        </strong>
        <span className="text-sm">
          {preview.totalEligibleCount
            ? m.fee_run_ready({ count: preview.totalEligibleCount })
            : m.fee_run_none()}
        </span>
      </div>
      <Facts items={[{ label: m.fee_due(), value: dayText(preview.dueOn) }]} className="-my-2.5" />
      {skipped.length > 0 && (
        <section className="flex flex-col gap-1">
          <h3 className="text-sm font-semibold">{m.fee_run_skipped()}</h3>
          <Facts
            items={skipped.map(({ label, count }) => ({
              label,
              value: m.fee_run_count({ count }),
            }))}
          />
        </section>
      )}
      {preview.processingRefusedCount > 0 && (
        <Notice tone="warning" title={m.fee_run_refused_next()} />
      )}
      {billed.length > 0 && (
        <details className="group rounded-lg border">
          <summary className="flex min-h-11 cursor-pointer items-center px-3 text-sm font-medium outline-none focus-visible:shadow-focus">
            {m.fee_run_show()}
          </summary>
          <ul className="max-h-80 divide-y overflow-y-auto border-t text-sm">
            {billed.map((row) => (
              <li key={row.studentId} className="flex items-center justify-between gap-3 px-3 py-2">
                <span className="min-w-0 truncate">{row.studentDisplay ?? "–"}</span>
                <span className="flex shrink-0 flex-col items-end tabular">
                  <span className="font-medium">{formatRupiah(row.netAmount ?? 0)}</span>
                  {Boolean(row.reliefAmount) && (
                    <span className="text-xs text-muted-foreground">
                      {m.fee_relief_amount()} {formatRupiah(row.reliefAmount ?? 0)}
                    </span>
                  )}
                </span>
              </li>
            ))}
          </ul>
        </details>
      )}
      <Failure text={failure} />
    </div>
  );
}

function Running({
  run,
  busy,
  failure,
}: {
  run: FeeBillRun;
  busy: boolean;
  failure: string | undefined;
}) {
  const label = m.fee_run_working({ done: run.issuedCount, total: run.totalEligibleCount });
  return (
    <div className="flex flex-col gap-4">
      {!busy && <Notice tone="warning" title={m.fee_run_paused()} />}
      <p aria-live="polite" className="text-sm font-medium tabular">
        {label}
      </p>
      <Progress
        aria-label={label}
        value={(run.issuedCount / Math.max(run.totalEligibleCount, 1)) * 100}
      />
      {busy && <p className="text-sm text-muted-foreground">{m.fee_run_keep_open()}</p>}
      <Failure text={failure} />
    </div>
  );
}
