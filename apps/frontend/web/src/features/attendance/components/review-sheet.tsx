import type { CorrectionRequest, Proposal, RegisterPreview } from "@cendekia/api-client/attendance";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Notice } from "@cendekia/ui/components/notice";
import { Select } from "@cendekia/ui/components/select";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useEffect, useEffectEvent, useState } from "react";
import { toast } from "sonner";

import { errorMessage, isClientError, isNetworkError, problemCode } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { LeaveGuard } from "~/components/flow/leave-guard";

import { change, type Change } from "../hooks/review-api";
import { useRegisterPreview } from "../hooks/use-register-preview";
import { choiceLabel, draftOf, marksOf, openPupils, type Draft } from "../model/marks";
import { differences } from "../model/review";
import { longDay } from "../model/school-day";
import { RegisterTiles } from "./register-tiles";

export type ReviewCan = { request: boolean; decide: boolean };
type Kind = Proposal["kind"];
type Reason = Proposal["reason"];

const reasons: Record<Reason, () => string> = {
  entry_error: m.presence_reason_entry_error,
  guardian_confirmation: m.presence_reason_guardian_confirmation,
  reviewed_evidence: m.presence_reason_reviewed_evidence,
  roster_change: m.review_reason_roster_change,
  calendar_change: m.review_reason_calendar_change,
};
const kinds: Record<Kind, () => string> = {
  amend: m.review_kind_amend,
  rebase: m.review_kind_rebase,
  void: m.review_kind_void,
};

type Props = {
  unit: string;
  classGroup: { id: string; name: string };
  day: string;
  can: ReviewCan;
  queued?: CorrectionRequest;
  onDirty: (dirty: boolean) => void;
  onClose: () => void;
};

function canOnlyReject({ queued, can }: Props, error: unknown) {
  const withdrawn =
    isClientError(error) &&
    error.status === 409 &&
    problemCode(error) === "attendance-calendar-unconfirmed";
  return !!queued && (queued.yearClosed || (withdrawn && can.decide && !queued.mine));
}

/** One class day under review: what waits for a decision, or what can be asked for. */
export function ReviewSheet(props: Props) {
  const { unit, classGroup, day, queued, onClose } = props;
  const query = useRegisterPreview(unit, classGroup.id, day, !queued?.yearClosed);
  const rejectOnly = canOnlyReject(props, query.error);
  const write = useChange(props, query.isSuccess && !!query.data, rejectOnly);
  const dirty = !!write.proposal || !!write.decision || write.locked;
  const report = useEffectEvent(props.onDirty);
  useEffect(() => {
    if (!dirty) return undefined;
    report(true);
    return () => report(false);
  }, [dirty]);
  const [leaving, setLeaving] = useState(false);
  return (
    <Sheet
      open
      onOpenChange={(open) => {
        if (!open) {
          if (dirty) setLeaving(true);
          else onClose();
        }
      }}
    >
      {dirty && (
        <LeaveGuard
          active={false}
          moved={leaving}
          hint={m.grd_leave_hint()}
          onStay={() => setLeaving(false)}
          onLeave={onClose}
        />
      )}
      <SheetContent>
        <SheetHeader>
          <SheetTitle>{m.presence_class({ name: classGroup.name })}</SheetTitle>
          <SheetDescription>{longDay(day)}</SheetDescription>
        </SheetHeader>
        <SheetBody className="flex flex-col gap-4">
          {queued && rejectOnly ? (
            <RejectOnly {...props} request={queued} write={write} />
          ) : query.data && (!query.isError || isNetworkError(query.error)) ? (
            <Body {...props} data={query.data} write={write} />
          ) : (
            <ListState query={query} explain={errorMessage}>
              {() => null}
            </ListState>
          )}
        </SheetBody>
      </SheetContent>
    </Sheet>
  );
}

function Body({ data, write, ...props }: Props & { data: RegisterPreview; write: Write }) {
  if (data.pending) return <Waiting {...props} data={data} request={data.pending} write={write} />;
  if (!data.setAside && !data.accepted)
    return <p className="text-sm text-muted-foreground">{m.review_nothing()}</p>;
  if (!props.can.request)
    return <p className="text-sm text-muted-foreground">{m.review_read_only()}</p>;
  return <Ask {...props} data={data} write={write} />;
}

function RejectOnly({
  request,
  write,
  ...props
}: Props & { request: CorrectionRequest; write: Write }) {
  return (
    <>
      <Notice tone="warning" title={kinds[request.kind]()}>
        {m.review_because({ reason: reasons[request.reason]() })}
      </Notice>
      <p className="text-sm">
        {request.yearClosed ? m.review_year_closed() : m.review_calendar_withdrawn()}
      </p>
      <Verdict request={request} can={props.can} write={write} rejectOnly />
    </>
  );
}

type CorrectionDraft = {
  register: string;
  kind?: Kind;
  reason: Reason | "";
  marks: Draft;
};

/** One write with one key; without an answer the same command is sent again. */
function useChange(
  { unit, classGroup, day, onClose, queued, can }: Props,
  ready: boolean,
  rejectOnly: boolean,
) {
  const [proposal, setProposal] = useState<CorrectionDraft>();
  const [decision, setDecision] = useState<{ id: string; reason: Reason }>();
  const cache = useQueryClient();
  const refresh = () =>
    Promise.all(
      [
        ["attendance-register", unit, classGroup.id, day],
        ["attendance-requests", unit],
        ["attendance-held", unit],
        ["attendance-classes", unit],
        ["attendance-month", unit, classGroup.id],
        ["attendance-semester", unit],
      ].map((queryKey) => cache.invalidateQueries({ queryKey })),
    );
  const mutation = useMutation({
    gcTime: 0,
    networkMode: "always",
    mutationFn: (command: Change) => change(unit, command),
    onSuccess: async (answer) => {
      await refresh();
      toast.success(
        answer.status === "stale"
          ? m.review_stale()
          : answer.status === "pending"
            ? m.review_asked()
            : answer.status === "approved"
              ? m.review_approved()
              : m.review_rejected(),
      );
    },
    onError: (error) => isClientError(error) && void refresh(),
  });
  const unanswered = mutation.isError && !isClientError(mutation.error);
  const canSend = (command: Change) => {
    if (command.kind === "propose") return can.request && ready && !rejectOnly;
    if (!can.decide) return false;
    if (!rejectOnly) return ready;
    return !queued?.mine && command.request.id === queued?.id && command.body.decision === "reject";
  };
  const send = (command: Change) => {
    if (canSend(command)) mutation.mutate(command, { onSuccess: onClose });
  };
  const resend = () => unanswered && mutation.variables && send(mutation.variables);
  const resume = useEffectEvent(resend);
  useEffect(() => {
    window.addEventListener("online", resume);
    return () => window.removeEventListener("online", resume);
  }, []);
  return {
    proposal,
    setProposal,
    decision,
    setDecision,
    blocked: !ready && !rejectOnly,
    retryBlocked: !!mutation.variables && !canSend(mutation.variables),
    send,
    resend,
    locked: mutation.isPending || unanswered,
    busy: mutation.isPending,
    unanswered,
    refusal: mutation.isError && !unanswered ? mutation.error : null,
  };
}
type Write = ReturnType<typeof useChange>;

function Outcome({ write }: { write: Write }) {
  if (write.unanswered)
    return (
      <output className="flex flex-col gap-2 text-sm text-warning-ink">
        {m.review_unsure()}
        <Button
          className="min-h-11"
          loading={write.busy}
          disabled={write.retryBlocked}
          onClick={write.resend}
        >
          {m.presence_resend()}
        </Button>
      </output>
    );
  return (
    write.refusal && (
      <p role="alert" className="text-sm text-destructive-ink">
        {errorMessage(write.refusal)}
      </p>
    )
  );
}

function ReasonSelect({
  label,
  value,
  options,
  disabled,
  onChange,
}: {
  label: string;
  value: Reason | "";
  options: readonly Reason[];
  disabled: boolean;
  onChange: (reason: Reason) => void;
}) {
  return (
    <Select
      aria-label={label}
      disabled={disabled}
      placeholder={label}
      value={value}
      onValueChange={(next) => onChange(next as Reason)}
      options={options.map((reason) => ({ value: reason, label: reasons[reason]() }))}
    />
  );
}

function Waiting({
  data,
  request,
  can,
  write,
}: Props & { data: RegisterPreview; request: CorrectionRequest; write: Write }) {
  const now = (data.accepted ?? data.setAside)?.marks ?? [];
  const changed = differences(data.pupils, now, request.marks ?? [], data.departed);
  return (
    <>
      <Notice tone="warning" title={kinds[request.kind]()}>
        {m.review_because({ reason: reasons[request.reason]() })}
      </Notice>
      {request.kind === "void" ? (
        <p className="text-sm">{m.review_void_effect()}</p>
      ) : (
        <ul className="divide-y divide-border text-sm">
          {changed.map(({ id, name, before, after }) => (
            <li key={id} className="flex items-center justify-between gap-3 py-2">
              <span className="min-w-0 wrap-anywhere">{name}</span>
              <span className="max-w-3/5 text-right">
                {before && after
                  ? m.review_change({ before: choiceLabel[before](), after: choiceLabel[after]() })
                  : after
                    ? choiceLabel[after]()
                    : before && m.review_departed({ before: choiceLabel[before]() })}
              </span>
            </li>
          ))}
          {!changed.length && <li className="py-2">{m.review_no_change()}</li>}
        </ul>
      )}
      <Verdict key={request.id} request={request} can={can} write={write} />
    </>
  );
}

/** The decision, for a principal who did not ask. */
function Verdict({
  request,
  can,
  write,
  rejectOnly = false,
}: {
  request: CorrectionRequest;
  can: ReviewCan;
  write: Write;
  rejectOnly?: boolean;
}) {
  const reason = write.decision?.id === request.id ? write.decision.reason : request.reason;
  if (request.mine) return <p className="text-sm text-muted-foreground">{m.review_mine_hint()}</p>;
  if (!can.decide)
    return <p className="text-sm text-muted-foreground">{m.review_principal_decides()}</p>;
  const decide = (decision: "approve" | "reject") =>
    write.send({
      kind: "decide",
      key: crypto.randomUUID(),
      request: { id: request.id, version: request.version },
      body: { decision, reason },
    });
  const waits = write.locked;
  return (
    <>
      <ReasonSelect
        label={m.review_decision_reason()}
        disabled={waits}
        value={reason}
        options={Object.keys(reasons) as Reason[]}
        onChange={(next) => write.setDecision({ id: request.id, reason: next })}
      />
      <Outcome write={write} />
      <div className="flex gap-2 *:min-h-11 *:flex-1">
        <Button disabled={waits || write.blocked} onClick={() => decide("reject")}>
          {m.review_reject()}
        </Button>
        {!rejectOnly && (
          <Button
            variant="primary"
            disabled={waits || write.blocked}
            onClick={() => decide("approve")}
          >
            {m.review_approve()}
          </Button>
        )}
      </div>
    </>
  );
}

/** Which kinds of request this register allows. A closed day can only be voided. */
function allowed({ setAside, voided, eligible }: RegisterPreview): Kind[] {
  if (!setAside) return ["amend"];
  return [...(eligible ? ["rebase" as const] : []), ...(voided ? [] : ["void" as const])];
}

function proposalReasons(kind: Kind): Reason[] {
  return kind === "amend"
    ? ["entry_error", "guardian_confirmation", "reviewed_evidence"]
    : ["roster_change", "calendar_change", "entry_error", "reviewed_evidence"];
}

function proposalFor(id: string, options: Kind[], previous?: CorrectionDraft) {
  const draft: CorrectionDraft =
    previous?.register === id
      ? previous
      : {
          register: id,
          kind: options[0] === "void" ? undefined : options[0],
          reason: "",
          marks: {},
        };
  const kind = draft.kind && options.includes(draft.kind) ? draft.kind : undefined;
  const choose = options.length > 1 || !kind || kind === "void";
  return { draft, kind, choose };
}

function Ask({ classGroup, day, data, write }: Props & { data: RegisterPreview; write: Write }) {
  const options = allowed(data);
  const register = data.setAside ?? data.accepted;
  const [problem, setProblem] = useState("");
  if (!register || !options.length)
    return <p className="text-sm text-muted-foreground">{m.review_closed_day()}</p>;
  const { draft, kind, choose } = proposalFor(register.id, options, write.proposal);
  const { reason } = draft;
  const saved = draftOf(register.marks);
  // A pupil who joined the class since is open until someone marks them.
  const shown: Draft = { ...saved, ...draft.marks };

  function submit() {
    if (!register || !kind) return;
    const marks = kind === "void" ? undefined : (marksOf(data.pupils, shown) ?? undefined);
    if (kind !== "void" && !marks) {
      setProblem(m.presence_missing({ count: openPupils(data.pupils, shown).length }));
      return;
    }
    if (kind === "amend" && !differences(data.pupils, register.marks, marks ?? []).length) {
      setProblem(m.presence_unchanged());
      return;
    }
    if (!reason) {
      setProblem(m.review_reason_needed());
      return;
    }
    setProblem("");
    write.send({
      kind: "propose",
      key: crypto.randomUUID(),
      register: { id: register.id, version: register.version },
      body: { classGroupId: classGroup.id, day, basis: data.basis, kind, reason, marks },
    });
  }
  return (
    <>
      {data.setAside && (
        <Notice tone="warning" title={data.voided ? m.review_voided() : m.presence_held()}>
          {data.voided ? m.review_voided_why() : m.presence_held_why()}
        </Notice>
      )}
      {choose && (
        <Select
          aria-label={m.review_action()}
          disabled={write.locked}
          placeholder={m.review_action()}
          value={kind ?? ""}
          onValueChange={(next) => {
            write.setProposal({ ...draft, kind: next as Kind, reason: "" });
            setProblem("");
          }}
          options={options.map((value) => ({ value, label: kinds[value]() }))}
        />
      )}
      {!kind ? null : kind === "void" ? (
        <p className="text-sm">{m.review_void_effect()}</p>
      ) : (
        <div className="@container -mx-3 sm:-mx-5">
          <RegisterTiles
            pupils={data.pupils}
            draft={shown}
            accepted={saved}
            editing
            locked={write.locked}
            onPick={(pupil, choice) => {
              setProblem("");
              write.setProposal({ ...draft, marks: { ...draft.marks, [pupil]: choice } });
            }}
          />
        </div>
      )}
      {kind && (
        <ReasonSelect
          label={m.presence_reason()}
          disabled={write.locked}
          value={reason}
          options={proposalReasons(kind)}
          onChange={(next) => {
            setProblem("");
            write.setProposal({ ...draft, reason: next });
          }}
        />
      )}
      {problem && (
        <p role="alert" className="text-sm text-destructive-ink">
          {problem}
        </p>
      )}
      <Outcome write={write} />
      <p className="text-sm text-muted-foreground">{m.review_needs_second()}</p>
      <Button
        variant="primary"
        className="min-h-11"
        loading={write.busy}
        disabled={write.unanswered || write.blocked || !kind}
        onClick={submit}
      >
        {m.review_ask()}
      </Button>
    </>
  );
}
