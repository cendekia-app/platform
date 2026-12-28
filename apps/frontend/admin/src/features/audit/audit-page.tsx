import { listPlatformAuditEntries, type AuditEntry } from "@cendekia/api-client/audit";
import { formatDateTime, formatIsoDate } from "@cendekia/i18n";
import { actionName, fieldName, valueText } from "@cendekia/i18n/audit";
import { m } from "@cendekia/i18n/messages";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { FactGrid } from "@cendekia/ui/components/detail-header";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { SearchSelect } from "@cendekia/ui/components/search-select";
import { Segmented } from "@cendekia/ui/components/segmented";
import { Tag } from "@cendekia/ui/components/tag";
import { Toolbar } from "@cendekia/ui/components/toolbar";
import { useState } from "react";

import { DetailSheet, Section } from "~/components/detail-sheet";
import { RecordList } from "~/components/record-list";
import { TwoLine } from "~/components/two-line";
import { ok, readOptions } from "~/lib/console-api";
import { useDirectory } from "~/lib/directory";
import { usePages } from "~/lib/use-pages";

import { ChainBreaks } from "./components/chain-breaks";

const actors = {
  staff: m.console_actor_staff,
  console: m.console_actor_console,
  system: m.console_actor_system,
  guardian: m.console_actor_guardian,
  guardian_pin: m.console_actor_guardian,
  student: m.console_actor_student,
};
const who = (entry: AuditEntry) => entry.actorName ?? actors[entry.actorKind]();

/** Who changed what on the platform and when, and any place where that record was broken. */
export function AuditPage() {
  const [view, setView] = useState<"entries" | "breaks">("entries");
  return (
    <Page>
      <PageHeader title={m.console_audit()}>
        <Segmented
          label={m.console_audit()}
          value={view}
          onChange={setView}
          options={[
            { value: "entries", label: m.console_audit_entries() },
            { value: "breaks", label: m.console_audit_breaks() },
          ]}
        />
      </PageHeader>
      <Block key={view}>{view === "entries" ? <Entries /> : <ChainBreaks />}</Block>
    </Page>
  );
}

function Entries() {
  const [today] = useState(() => formatIsoDate(new Date()));
  const [filter, setFilter] = useState({ from: "", to: "", unitId: "" });
  const [open, setOpen] = useState<string>();
  const { units, nameOf } = useDirectory();
  const set = (part: Partial<typeof filter>) => setFilter((old) => ({ ...old, ...part }));
  const pages = usePages<AuditEntry>(["audit", filter], (cursor) =>
    ok(
      listPlatformAuditEntries(
        {
          from: filter.from || undefined,
          to: filter.to || undefined,
          unitId: filter.unitId || undefined,
          cursor,
          limit: 50,
        },
        readOptions,
      ),
    ),
  );
  const picked = pages.items.find((entry) => entry.id === open);
  const filtered = Object.values(filter).some(Boolean);
  return (
    <>
      <RecordList<AuditEntry>
        toolbar={
          <Toolbar
            inset
            filters={
              <>
                <DatePicker
                  label={m.prepaid_from()}
                  placeholder={m.prepaid_from()}
                  clearable
                  value={filter.from}
                  max={filter.to || today}
                  onChange={(from) => set({ from })}
                  className="max-sm:grow max-sm:basis-2/5 sm:w-40"
                />
                <DatePicker
                  label={m.prepaid_to()}
                  placeholder={m.console_until()}
                  clearable
                  value={filter.to}
                  min={filter.from || undefined}
                  max={today}
                  onChange={(to) => set({ to })}
                  className="max-sm:grow max-sm:basis-2/5 sm:w-40"
                />
                <SearchSelect
                  aria-label={m.console_unit()}
                  className="w-full sm:w-56"
                  value={filter.unitId}
                  onValueChange={(unitId) => set({ unitId })}
                  placeholder={m.console_all_units()}
                  options={[
                    { value: "", label: m.console_all_units() },
                    ...units.map((unit) => ({ value: unit.id, label: unit.name })),
                  ]}
                />
              </>
            }
          />
        }
        pages={pages}
        columns={[
          { label: m.console_audit_action(), main: true },
          { label: m.console_audit_actor(), width: "w-36", hide: "@xl" },
          { label: m.console_unit(), width: "w-40", hide: "@2xl" },
          { label: m.console_time(), width: "w-36", strong: true },
        ]}
        row={(entry) => ({
          key: entry.id,
          onClick: () => setOpen(entry.id),
          cells: [
            <TwoLine
              key="action"
              title={actionName(entry.action)}
              note={entry.changes.map((change) => fieldName(change.field)).join(", ") || undefined}
            />,
            <span key="who" className="truncate">
              {who(entry)}
            </span>,
            <span key="unit" className="truncate">
              {entry.unitId ? nameOf(entry.unitId) : "–"}
            </span>,
            formatDateTime(new Date(entry.occurredAt)),
          ],
        })}
        empty={
          filtered
            ? { title: m.console_no_match(), description: m.console_no_match_next() }
            : { title: m.console_audit_none(), description: m.console_audit_none_next() }
        }
      />
      {picked && <EntrySheet entry={picked} onClose={() => setOpen(undefined)} />}
    </>
  );
}

function EntrySheet({ entry, onClose }: { entry: AuditEntry; onClose: () => void }) {
  const { nameOf } = useDirectory();
  return (
    <DetailSheet
      title={actionName(entry.action)}
      status={<Tag>{actors[entry.actorKind]()}</Tag>}
      onClose={onClose}
    >
      <FactGrid
        className="@lg:grid-cols-1"
        items={[
          { label: m.console_audit_actor(), value: who(entry) },
          { label: m.console_time(), value: formatDateTime(new Date(entry.occurredAt)) },
          { label: m.console_audit_code(), value: entry.action },
          ...(entry.unitId ? [{ label: m.console_unit(), value: nameOf(entry.unitId) }] : []),
          ...(entry.note ? [{ label: m.console_note(), value: entry.note }] : []),
          { label: m.console_audit_number(), value: entry.seq },
        ]}
      />
      {entry.changes.length > 0 && (
        <Section title={m.console_audit_changes()}>
          <ul className="divide-y text-sm">
            {entry.changes.map((change) => (
              <li key={change.field} className="grid gap-1 py-2.5">
                <span className="font-medium">{fieldName(change.field)}</span>
                {change.secret ? (
                  <span className="text-muted-foreground">{m.console_audit_secret()}</span>
                ) : (
                  <span className="grid grid-cols-2 gap-3 wrap-anywhere">
                    <span className="text-muted-foreground line-through decoration-border">
                      <span className="sr-only">{m.policy_old()}: </span>
                      {valueText(change.field, change.old)}
                    </span>
                    <span>
                      <span className="sr-only">{m.policy_new()}: </span>
                      {valueText(change.field, change.new)}
                    </span>
                  </span>
                )}
              </li>
            ))}
          </ul>
        </Section>
      )}
    </DetailSheet>
  );
}
