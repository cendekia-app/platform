import type {
  FeeStatementLine,
  ListFeeStatementLinesStatus as Status,
} from "@cendekia/api-client/finance";
import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import type { DataColumn } from "@cendekia/ui/components/data-list";
import { Input } from "@cendekia/ui/components/input";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { UploadSimpleIcon } from "@phosphor-icons/react";
import { useState } from "react";
import { toast } from "sonner";

import { allPages } from "~/api/all-pages";
import { ExportMenu } from "~/components/data-transfer/export-menu";
import { PageMessage } from "~/components/states/page-message";

import { statementLines } from "../hooks/fees-api";
import { shortDay } from "../model/periods";
import { FeeList, useListView, useRefresh } from "./fee-list";
import { PaymentDone, type Saved } from "./payment-done";
import { StatementImport } from "./statement-import";
import { StatementReview } from "./statement-review";

const states = {
  gateway: m.fee_statement_gateway,
  pending: m.fee_statement_pending,
  claimed: m.fee_statement_claimed,
  conflict: m.fee_statement_conflict,
};
function state(line: FeeStatementLine) {
  return (
    <Badge
      tone={
        line.status === "conflict" ? "danger" : line.status === "claimed" ? "success" : "neutral"
      }
    >
      {states[line.status]()}
    </Badge>
  );
}
const account = (line: FeeStatementLine) => `${line.bankLabel} •••• ${line.accountLast4}`;

async function exportLines(unit: string, status: Status, suffix: string) {
  const items = await allPages((cursor) => statementLines(unit, status, suffix, cursor));
  return {
    header: [
      m.fee_bank(),
      m.fee_received_on(),
      m.fee_statement_suffix(),
      m.fee_amount(),
      m.fee_statement_status(),
    ],
    rows: items.map((line) => [
      account(line),
      line.receivedOn,
      `…${line.referenceSuffix}`,
      line.amount,
      states[line.status](),
    ]),
    text: [0, 2],
  };
}

function statementRow(line: FeeStatementLine, onOpen?: (line: FeeStatementLine) => void) {
  return {
    key: line.id,
    ...(onOpen && line.status === "pending" ? { onClick: () => onOpen(line) } : {}),
    cells: [
      <span
        key="bank"
        className="flex w-full min-w-0 flex-col items-start gap-1 wrap-anywhere whitespace-normal"
      >
        <span>{account(line)}</span>
        <span className="text-xs font-normal text-muted-foreground">
          {m.fee_statement_suffix()} …{line.referenceSuffix}
        </span>
        <span className="text-xs font-normal @2xl:hidden">{shortDay(line.receivedOn)}</span>
        {line.suggested && (
          <span className="text-xs font-normal @3xl:hidden">
            {m.fee_statement_suggestion()} — {line.suggested.studentDisplay}
          </span>
        )}
        <span className="flex w-full flex-wrap items-center justify-between gap-1 @xl:hidden">
          {state(line)}
          <span className="tabular-nums @md:hidden">
            <span className="sr-only">{m.fee_amount()} </span>
            {formatRupiah(line.amount)}
          </span>
        </span>
        {line.status === "conflict" && (
          <span className="text-xs font-normal text-destructive-ink">{m.fee_statement_diff()}</span>
        )}
      </span>,
      shortDay(line.receivedOn),
      line.suggested?.studentDisplay ?? "—",
      state(line),
      formatRupiah(line.amount),
    ],
  };
}

const columns: DataColumn[] = [
  { main: true, label: m.fee_bank() },
  { label: m.fee_received_on(), width: "w-32", hide: "@2xl" },
  { label: m.fee_statement_possible(), width: "w-48", hide: "@3xl" },
  { label: m.fee_statement_status(), width: "w-40", hide: "@xl" },
  { label: m.fee_amount(), width: "w-32", align: "right", strong: true, hide: "@md" },
];

function emptyStatement(view: Status, suffix: string, canImport: boolean) {
  return {
    title: suffix
      ? m.fee_statement_empty_search()
      : view === "pending"
        ? m.fee_statement_empty()
        : m.fee_statement_empty_read(),
    ...(canImport && !suffix && view !== "claimed"
      ? { description: m.fee_statement_empty_next() }
      : {}),
  };
}

function suffixSearch(suffix: string, onChange: (suffix: string) => void) {
  return (
    <Input
      type="search"
      className="w-full sm:w-48"
      aria-label={m.fee_statement_suffix()}
      placeholder={m.fee_statement_find()}
      maxLength={4}
      value={suffix}
      onChange={(e) => {
        onChange(e.target.value.replace(/[^a-zA-Z0-9_-]/g, ""));
      }}
    />
  );
}

export function StatementPage({
  unit,
  canImport,
  canConfirm,
}: {
  unit: string | null;
  canImport: boolean;
  canConfirm: boolean;
}) {
  const [saved, setSaved] = useState<Saved>();
  const [importing, setImporting] = useState(false);
  const [open, setOpen] = useState<FeeStatementLine>();
  const [suffix, setSuffix] = useState("");
  const list = useListView<Status>("pending");
  const refresh = useRefresh(unit ?? "");
  if (!unit) return <PageMessage>{m.fee_choose()}</PageMessage>;
  const load = (view: Status, cursor?: string) => statementLines(unit, view, suffix, cursor);
  const filters = suffix !== "" || list.view !== "all";
  return (
    <Page>
      <PageHeader
        title={m.fee_statement_title()}
        actions={
          !saved && (
            <>
              <ExportMenu
                subject={m.fee_statement_title()}
                filtered={filters}
                table={(filtered) =>
                  exportLines(unit, filtered ? list.view : "all", filtered ? suffix : "")
                }
              />
              {canImport && (
                <Button variant="primary" onClick={() => setImporting(true)}>
                  <UploadSimpleIcon aria-hidden />
                  {m.fee_statement_import()}
                </Button>
              )}
            </>
          )
        }
      />
      <Block>
        {saved ? (
          <PaymentDone
            saved={saved}
            unit={unit}
            onNext={() => setSaved(undefined)}
            nextLabel={m.fee_statement_back()}
          />
        ) : (
          <FeeList<FeeStatementLine, Status>
            name="statements"
            unit={unit}
            list={list}
            load={load}
            filter={suffix}
            viewLabel={m.fee_statement_status()}
            views={[
              { value: "pending", label: m.fee_statement_pending() },
              { value: "claimed", label: m.fee_statement_claimed() },
              { value: "all", label: m.fee_statement_all() },
            ]}
            filters={suffixSearch(suffix, (value) => {
              list.restart();
              setSuffix(value);
            })}
            columns={columns}
            row={(line) => statementRow(line, canConfirm ? setOpen : undefined)}
            empty={emptyStatement(list.view, suffix, canImport)}
          />
        )}
      </Block>
      {importing && canImport && (
        <StatementImport
          unit={unit}
          onClose={() => setImporting(false)}
          onSaved={(result) => {
            setImporting(false);
            setSuffix("");
            list.show("pending");
            refresh();
            toast.success(m.fee_statement_done({ added: result.added, repeated: result.repeated }));
          }}
        />
      )}
      {open && canConfirm && (
        <StatementReview
          unit={unit}
          line={open}
          onClose={() => {
            setOpen(undefined);
            refresh();
          }}
          onSaved={(result) => {
            setOpen(undefined);
            list.restart();
            refresh();
            setSaved(result);
          }}
        />
      )}
    </Page>
  );
}
