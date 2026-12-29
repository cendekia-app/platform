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
import { formatDate, formatIsoDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { DataList, NameCell, type DataColumn } from "@cendekia/ui/components/data-list";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { FactGrid } from "@cendekia/ui/components/detail-header";
import {
  Dialog,
  DialogBody,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@cendekia/ui/components/dialog";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Select } from "@cendekia/ui/components/select";
import { Toolbar } from "@cendekia/ui/components/toolbar";
import { useFormCheck } from "@cendekia/ui/lib/use-form-check";
import { useMutation, useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";

import { ListState, Pager } from "~/components/directory/directory-card";
import { PageMessage } from "~/components/states/page-message";

import { decide, offer, offers, transferUnits, type Decision } from "../hooks/student-status-api";
import { offerLabel, studentProblem } from "../model/student-status";
import { Waiting } from "./waiting";

type Access = { read: boolean; accept: boolean; decline: boolean };

const statuses = Object.entries(offerLabel).map(([value, label]) => ({ value, label: label() }));

const columns: DataColumn[] = [
  { label: m.staff_name(), main: true },
  { label: m.transfer_origin(), width: "w-52" },
  { label: m.transfer_moved_on(), width: "w-36" },
  { label: m.transfer_deadline(), width: "w-36", strong: true },
];

/** Students another unit of the foundation has sent here, waiting for this unit's answer. */
export function TransfersPage({ unit, can }: { unit: string | null; can: Access }) {
  return (
    <Page>
      <PageHeader title={m.nav_student_transfers()} />
      <Block>
        {unit && can.read ? (
          <Offers key={unit} unit={unit} can={can} />
        ) : (
          <PageMessage>{unit ? m.pupil_denied() : m.sub_pick_unit()}</PageMessage>
        )}
      </Block>
    </Page>
  );
}

function Offers({ unit, can }: { unit: string; can: Access }) {
  const [status, setStatus] = useState<IncomingTransferSummaryStatus>("pending");
  const [pages, setPages] = useState<string[]>([]);
  const [open, setOpen] = useState<string>();
  const query = useQuery({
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
  const next = query.data?.nextCursor;
  return (
    <Card>
      <Toolbar
        inset
        filters={
          <Select
            aria-label={m.transfer_status()}
            className="w-52"
            options={statuses}
            value={status}
            onValueChange={(value) => {
              setStatus(value as IncomingTransferSummaryStatus);
              setPages([]);
            }}
          />
        }
      />
      <ListState
        query={query}
        explain={studentProblem}
        empty={
          query.data?.items.length === 0 ? (
            <EmptyState
              title={m.transfer_empty()}
              description={status === "pending" ? m.transfer_empty_next() : undefined}
            />
          ) : undefined
        }
      >
        {(page) => (
          <DataList
            columns={columns}
            rows={page.items.map((row) => ({
              key: row.id,
              cells: cells(row, source(row.sourceUnitId)),
              onClick: row.status === "pending" ? () => setOpen(row.id) : undefined,
            }))}
          />
        )}
      </ListState>
      <Pager
        previous={pages.length ? () => setPages(pages.slice(0, -1)) : undefined}
        next={next ? () => setPages([...pages, next]) : undefined}
      />
      {open && (
        <OfferSheet
          unit={unit}
          id={open}
          can={can}
          source={source}
          close={(message) => {
            setOpen(undefined);
            if (!message) return;
            toast.success(message);
            void query.refetch();
          }}
        />
      )}
    </Card>
  );
}

const cells = (row: IncomingTransferSummary, source: string) => [
  // The snapshot is deleted once the offer is decided, so an old offer has no name.
  row.studentName ? <NameCell key="name" name={row.studentName} /> : m.transfer_nameless(),
  <span key="source" className="truncate">
    {source}
  </span>,
  formatDate(row.effectiveOn),
  row.status === "pending" ? formatDate(row.expiresAt) : offerLabel[row.status](),
];

type OfferProps = {
  unit: string;
  id: string;
  can: Access;
  source: (id: string) => string;
  close: (message?: string) => void;
};

function OfferSheet({ unit, id, can, source, close }: OfferProps) {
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
      <DialogContent aria-describedby={undefined}>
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
            <Waiting query={detail} explain={studentProblem} />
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
  const { errors, check, clear } = useFormCheck();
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
      <DialogBody className="flex flex-col gap-6">
        <Facts row={row} source={source} />
        {act && (
          <form
            key={String(declining)}
            id="transfer-decision"
            autoComplete="off"
            noValidate
            onChange={() => {
              clear();
              setKey(crypto.randomUUID());
              save.reset();
            }}
            onSubmit={(e) => {
              e.preventDefault();
              if (check(e.currentTarget) && !save.isPending)
                save.mutate(readDecision(!declining, new FormData(e.currentTarget)));
            }}
          >
            <fieldset disabled={save.isPending} className="flex min-w-0 flex-col gap-4">
              {declining ? (
                <DeclineFields error={errors.reason} />
              ) : (
                <AcceptFields from={row.effectiveOn} errors={errors} />
              )}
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
            variant="ghost"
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
            variant={declining ? "danger" : "primary"}
            className="sm:ml-auto"
            type="submit"
            form="transfer-decision"
            loading={save.isPending}
          >
            {declining ? m.transfer_send_decline() : m.transfer_accept()}
          </Button>
        )}
      </DialogFooter>
    </>
  );
}

function Facts({ row, source }: { row: IncomingTransfer; source: string }) {
  return (
    <FactGrid
      className="@lg:grid-cols-1"
      items={[
        { label: m.staff_name(), value: row.studentName || "-" },
        {
          label: m.pupil_birthday(),
          value: row.studentBirthDate ? formatDate(row.studentBirthDate) : "-",
        },
        { label: m.pupil_nisn(), value: row.studentNisn || "-" },
        { label: m.transfer_origin(), value: source },
        { label: m.transfer_moved_on(), value: formatDate(row.effectiveOn) },
        { label: m.transfer_guardians(), value: String(row.guardianCount ?? 0) },
      ]}
    />
  );
}

function AcceptFields({
  from,
  errors,
}: {
  from: string;
  errors: Readonly<Record<string, string>>;
}) {
  const [today] = useState(() => formatIsoDate(new Date()));
  return (
    <>
      <Field label={m.transfer_start()} error={errors.date}>
        <DatePicker name="date" required min={from} defaultValue={today > from ? today : from} />
      </Field>
      <Field label={m.transfer_nis()} optional hint={m.transfer_nis_hint()} error={errors.nis}>
        <Input
          name="nis"
          title={m.pupil_bad_nis()}
          pattern="[0-9A-Za-z.\/\-]+"
          maxLength={acceptIncomingTransferBodyNisMax}
        />
      </Field>
    </>
  );
}

function DeclineFields({ error }: { error?: string }) {
  return (
    <Field
      label={m.student_reason()}
      hint={m.student_reason_hint({ count: declineIncomingTransferBodyReasonMin })}
      error={error}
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
