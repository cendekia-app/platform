import type {
  IncomingTransfer,
  IncomingTransferSummary,
  IncomingTransferSummaryStatus,
} from "@cendekia/api-client/people";
import {
  acceptIncomingTransferBodyNisMax,
  declineIncomingTransferBodyReasonMax,
  declineIncomingTransferBodyReasonMin,
} from "@cendekia/contracts/people";
import { formatIsoDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardBody } from "@cendekia/ui/components/card";
import {
  Dialog,
  DialogBody,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@cendekia/ui/components/dialog";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { useMutation, useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { Block, Page, PageHeader } from "~/components/page/page";
import { PageMessage } from "~/components/states/page-message";

import { decide, offer, offers, transferUnits, type Decision } from "../hooks/student-status-api";
import { day, offerLabel, studentProblem } from "../model/student-status";
import { control } from "./student-status-dialog";
import { Waiting } from "./waiting";

type Access = { read: boolean; accept: boolean; decline: boolean };

/** Students another unit of the foundation has sent here, waiting for this unit's answer. */
export function TransfersPage({ unit, can }: { unit: string | null; can: Access }) {
  return (
    <Page>
      <PageHeader title={m.nav_student_transfers()} />
      <Block className="flex flex-col gap-4">
        {!unit ? (
          <PageMessage>{m.pupil_choose()}</PageMessage>
        ) : can.read ? (
          <Offers unit={unit} can={can} />
        ) : (
          <PageMessage>{m.pupil_denied()}</PageMessage>
        )}
      </Block>
    </Page>
  );
}

function Offers({ unit, can }: { unit: string; can: Access }) {
  const [status, setStatus] = useState<IncomingTransferSummaryStatus>("pending");
  const [pages, setPages] = useState<string[]>([]);
  const [open, setOpen] = useState<string>();
  const [done, setDone] = useState("");
  const list = useQuery({
    queryKey: ["incoming-transfers", unit, status, pages.length, pages.at(-1)],
    queryFn: () => offers(unit, status, pages.at(-1)),
    gcTime: 0,
  });
  const units = useQuery({
    queryKey: ["transfer-units", unit],
    queryFn: () => transferUnits(unit),
  });
  const source = (id: string) =>
    units.data?.find((row) => row.id === id)?.name ?? m.transfer_unknown_source();
  const next = list.data?.nextCursor;
  return (
    <>
      <Field label={m.transfer_status()} htmlFor="transfer-status" className="sm:max-w-xs">
        <select
          id="transfer-status"
          className={control}
          value={status}
          onChange={(e) => {
            setStatus(e.target.value as IncomingTransferSummaryStatus);
            setPages([]);
            setDone("");
          }}
        >
          {Object.entries(offerLabel).map(([value, label]) => (
            <option key={value} value={value}>
              {label()}
            </option>
          ))}
        </select>
      </Field>
      {done && <output>{done}</output>}
      {!list.data ? (
        <Waiting query={list} />
      ) : list.data.items.length ? (
        <Card>
          <CardBody>
            <ul className="divide-y">
              {list.data.items.map((row) => (
                <Row key={row.id} row={row} source={source(row.sourceUnitId)} open={setOpen} />
              ))}
            </ul>
          </CardBody>
        </Card>
      ) : (
        <PageMessage>{m.transfer_empty()}</PageMessage>
      )}
      <div className="flex flex-wrap justify-between gap-2 empty:hidden">
        {!!pages.length && (
          <Button variant="secondary" onClick={() => setPages(pages.slice(0, -1))}>
            {m.pupil_prev()}
          </Button>
        )}
        {next && (
          <Button variant="secondary" onClick={() => setPages([...pages, next])}>
            {m.pupil_next()}
          </Button>
        )}
      </div>
      {open && (
        <OfferDialog
          unit={unit}
          id={open}
          can={can}
          source={source}
          close={(message) => {
            setOpen(undefined);
            setDone(message ?? "");
            if (message) void list.refetch();
          }}
        />
      )}
    </>
  );
}

function Row({
  row,
  source,
  open,
}: {
  row: IncomingTransferSummary;
  source: string;
  open: (id: string) => void;
}) {
  return (
    <li className="flex flex-wrap items-center justify-between gap-2 py-3">
      <div className="min-w-0 wrap-anywhere">
        {/* The snapshot is deleted once the offer is decided, so an old offer has no name. */}
        <h2 className="font-semibold">{row.studentName ?? offerLabel[row.status]()}</h2>
        <p className="text-sm text-muted-foreground">
          {m.transfer_from({ school: source, date: day(row.effectiveOn) })}
        </p>
        {row.status === "pending" && (
          <p className="text-sm">{m.transfer_until({ date: day(row.expiresAt) })}</p>
        )}
      </div>
      {row.status === "pending" && (
        <Button variant="secondary" onClick={() => open(row.id)}>
          {m.transfer_check()}
        </Button>
      )}
    </li>
  );
}

type OfferProps = {
  unit: string;
  id: string;
  can: Access;
  source: (id: string) => string;
  close: (message?: string) => void;
};

function OfferDialog({ unit, id, can, source, close }: OfferProps) {
  const [busy, setBusy] = useState(false);
  const detail = useQuery({
    queryKey: ["incoming-transfer", unit, id],
    queryFn: () => offer(unit, id),
    gcTime: 0,
    staleTime: Infinity,
  });
  const row = detail.data;
  return (
    <Dialog
      open
      onOpenChange={(visible) => {
        if (!visible && !busy) close();
      }}
    >
      <DialogContent>
        <DialogHeader>
          <DialogTitle>{m.transfer_title()}</DialogTitle>
        </DialogHeader>
        {row ? (
          <DecisionForm
            unit={unit}
            row={row}
            can={can}
            source={source(row.sourceUnitId)}
            setBusy={setBusy}
            close={close}
          />
        ) : (
          <DialogBody>
            <Waiting query={detail} />
          </DialogBody>
        )}
      </DialogContent>
    </Dialog>
  );
}

function readDecision(accept: boolean, form: FormData): Decision {
  const field = (name: string) => {
    const value = form.get(name);
    return typeof value === "string" ? value.trim() : "";
  };
  return accept
    ? { accept, body: { effectiveOn: field("date"), nis: field("nis") || undefined } }
    : { accept, body: { reason: field("reason") } };
}

function DecisionForm({
  unit,
  row,
  can,
  source,
  setBusy,
  close,
}: {
  unit: string;
  row: IncomingTransfer;
  can: Access;
  source: string;
  setBusy: (busy: boolean) => void;
  close: OfferProps["close"];
}) {
  const [declining, setDeclining] = useState(false);
  // One key per unchanged form, so a retry after a lost answer cannot create a second student.
  const [key, setKey] = useState(() => crypto.randomUUID());
  const save = useMutation({
    gcTime: 0,
    mutationFn: (d: Decision) => decide(unit, row, key, d),
    onMutate: () => setBusy(true),
    onSuccess: (_, d) => close(d.accept ? m.transfer_done() : m.transfer_refused()),
    onSettled: () => setBusy(false),
  });
  const act = declining ? can.decline : can.accept;
  return (
    <>
      <DialogBody className="grid gap-4">
        <Facts row={row} source={source} />
        {act && (
          <form
            key={String(declining)}
            id="transfer-decision"
            autoComplete="off"
            onChange={() => {
              setKey(crypto.randomUUID());
              save.reset();
            }}
            onSubmit={(e) => {
              e.preventDefault();
              if (!save.isPending)
                save.mutate(readDecision(!declining, new FormData(e.currentTarget)));
            }}
          >
            <fieldset disabled={save.isPending} className="grid min-w-0 gap-3">
              {declining ? <DeclineFields /> : <AcceptFields from={row.effectiveOn} />}
            </fieldset>
          </form>
        )}
        {save.error && (
          <p role="alert" className="text-sm text-destructive-ink">
            {studentProblem(save.error)}
          </p>
        )}
      </DialogBody>
      <DialogFooter>
        {can.decline && (
          <Button
            variant="secondary"
            disabled={save.isPending}
            onClick={() => {
              save.reset();
              setDeclining(!declining);
            }}
          >
            {declining ? m.student_back() : m.transfer_decline()}
          </Button>
        )}
        {act && (
          <Button
            variant="primary"
            type="submit"
            form="transfer-decision"
            disabled={save.isPending}
          >
            {declining ? m.transfer_send_decline() : m.transfer_accept()}
          </Button>
        )}
      </DialogFooter>
    </>
  );
}

function Facts({ row, source }: { row: IncomingTransfer; source: string }) {
  const facts = [
    [m.staff_name(), row.studentName],
    [m.pupil_birthday(), row.studentBirthDate && day(row.studentBirthDate)],
    [m.pupil_nisn(), row.studentNisn],
    [m.pupil_origin(), source],
    [m.transfer_guardians(), String(row.guardianCount ?? 0)],
  ] as const;
  return (
    <dl className="grid gap-3 wrap-anywhere sm:grid-cols-2">
      {facts.map(([label, value]) => (
        <div key={label}>
          <dt className="text-sm text-muted-foreground">{label}</dt>
          <dd>{value || "—"}</dd>
        </div>
      ))}
    </dl>
  );
}

function AcceptFields({ from }: { from: string }) {
  const [today] = useState(() => formatIsoDate(new Date()));
  return (
    <>
      <Field label={m.transfer_start()}>
        <Input
          type="date"
          name="date"
          required
          min={from}
          defaultValue={today > from ? today : from}
        />
      </Field>
      <Field label={m.transfer_nis()} optional hint={m.transfer_nis_hint()}>
        <Input
          name="nis"
          pattern="[0-9A-Za-z.\/\-]+"
          maxLength={acceptIncomingTransferBodyNisMax}
        />
      </Field>
    </>
  );
}

function DeclineFields() {
  return (
    <Field
      label={m.student_reason()}
      hint={m.student_reason_hint({ count: declineIncomingTransferBodyReasonMin })}
    >
      <Input
        name="reason"
        required
        minLength={declineIncomingTransferBodyReasonMin}
        maxLength={declineIncomingTransferBodyReasonMax}
      />
    </Field>
  );
}
