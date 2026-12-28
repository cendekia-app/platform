import type { Agreement } from "@cendekia/api-client/entitlement";
import { formatDate, formatIsoDate, formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Toolbar } from "@cendekia/ui/components/toolbar";
import { useState } from "react";

import { AgreementBadge } from "~/components/agreement-badge";
import { RecordList } from "~/components/record-list";
import { agreementState, type AgreementState } from "~/lib/agreement-state";
import { useDirectory } from "~/lib/directory";
import { useAgreements } from "~/lib/use-agreements";
import { usePlans } from "~/lib/use-plans";

import { AgreementForm } from "./agreement-form";
import { AgreementSheet } from "./agreement-sheet";

const filters = {
  all: m.console_all,
  active: m.console_state_active,
  ending: m.console_state_ending,
  upcoming: m.console_state_upcoming,
  ended: m.console_state_ended,
};
type Filter = "all" | AgreementState;

/** Licences, the ones that end first on top; with a `foundation`, that foundation's own. */
export function AgreementList({ foundation }: { foundation?: string }) {
  const query = useAgreements();
  const { planName } = usePlans();
  const { nameOf } = useDirectory();
  const [today] = useState(() => formatIsoDate(new Date()));
  const [filter, setFilter] = useState<Filter>("all");
  const [search, setSearch] = useState("");
  const [open, setOpen] = useState<string>();
  const [adding, setAdding] = useState(false);
  const items = (query.data ?? [])
    .filter((item) => !foundation || item.foundationId === foundation)
    .toSorted((a, b) => a.endsOn.localeCompare(b.endsOn));
  const needle = search.trim().toLowerCase();
  const matches = items.filter((item) =>
    `${item.reference} ${nameOf(item.foundationId)}`.toLowerCase().includes(needle),
  );
  const inState = (value: Filter) =>
    matches.filter((item) => value === "all" || agreementState(item, today) === value);
  const picked = items.find((item) => item.id === open);
  return (
    <>
      <RecordList<Agreement>
        title={foundation ? m.console_agreements() : undefined}
        actions={
          foundation && <Button onClick={() => setAdding(true)}>{m.console_agreement_new()}</Button>
        }
        toolbar={
          !foundation && (
            <Toolbar
              inset
              search={search}
              onSearch={setSearch}
              placeholder={m.console_agreement_search()}
              status={{
                value: filter,
                onChange: setFilter,
                label: m.console_status(),
                options: (Object.keys(filters) as Filter[]).map((value) => ({
                  value,
                  label: filters[value](),
                  count: inState(value).length,
                })),
              }}
            />
          )
        }
        pages={{
          items,
          loading: query.isPending,
          error: query.error,
          retry: () => void query.refetch(),
          more: undefined,
          loadingMore: false,
        }}
        shown={inState(filter)}
        columns={[
          { label: foundation ? m.console_reference() : m.console_foundation(), main: true },
          { label: m.prepaid_plan(), width: "w-28", hide: "@2xl" },
          { label: m.console_quota(), width: "w-24", align: "right", hide: "@xl" },
          { label: m.console_ends(), width: "w-32", hide: "@lg" },
          { label: m.console_status(), width: "w-32", strong: true },
        ]}
        row={(item) => ({
          key: item.id,
          onClick: () => setOpen(item.id),
          cells: [
            <span key="name" className="grid min-w-0">
              <span className="truncate">
                {foundation ? item.reference : nameOf(item.foundationId)}
              </span>
              {!foundation && (
                <span className="truncate text-xs font-normal text-muted-foreground">
                  {item.reference}
                </span>
              )}
            </span>,
            planName(item.planCode),
            formatNumber(item.studentQuota),
            formatDate(new Date(item.endsOn)),
            <AgreementBadge key="state" state={agreementState(item, today)} />,
          ],
        })}
        empty={{
          title: m.console_agreements_none(),
          description: m.console_agreements_none_next(),
          action: <Button onClick={() => setAdding(true)}>{m.console_agreement_new()}</Button>,
        }}
      />
      {picked && <AgreementSheet agreement={picked} onClose={() => setOpen(undefined)} />}
      {adding && <AgreementForm foundation={foundation} onClose={() => setAdding(false)} />}
    </>
  );
}
