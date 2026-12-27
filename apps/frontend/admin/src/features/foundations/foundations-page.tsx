import type { Foundation } from "@cendekia/api-client/org";
import { formatDate, formatIsoDate, formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { OrgAvatar } from "@cendekia/ui/components/avatar";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Toolbar } from "@cendekia/ui/components/toolbar";
import { PlusIcon } from "@heroicons/react/20/solid";
import { useNavigate } from "@tanstack/react-router";
import { useState } from "react";

import { AgreementBadge } from "~/components/agreement-badge";
import { RecordList } from "~/components/record-list";
import { TwoLine } from "~/components/two-line";
import { agreementState, type AgreementState, currentAgreement } from "~/lib/agreement-state";
import { useDirectory } from "~/lib/directory";
import { useAgreements } from "~/lib/use-agreements";
import { usePlans } from "~/lib/use-plans";

import { FoundationForm } from "./components/name-form";

type Filter = "all" | "none" | AgreementState;
const filters: Record<Filter, () => string> = {
  all: m.console_all,
  active: m.console_state_active,
  ending: m.console_state_ending,
  upcoming: m.console_state_upcoming,
  ended: m.console_state_ended,
  none: m.console_state_none,
};

/** Every customer, with the licence that speaks for them today. */
export function FoundationsPage() {
  const { query, foundations, units } = useDirectory();
  const agreements = useAgreements();
  const { planName } = usePlans();
  const navigate = useNavigate();
  const [today] = useState(() => formatIsoDate(new Date()));
  const [filter, setFilter] = useState<Filter>("all");
  const [search, setSearch] = useState("");
  const [adding, setAdding] = useState(false);
  const rows = foundations.map((foundation) => {
    const agreement = currentAgreement(
      (agreements.data ?? []).filter((item) => item.foundationId === foundation.id),
      today,
    );
    return {
      foundation,
      agreement,
      state: agreement ? agreementState(agreement, today) : ("none" as const),
      schools: units.filter((unit) => unit.foundationId === foundation.id).length,
    };
  });
  const needle = search.trim().toLowerCase();
  const matches = rows.filter((row) => row.foundation.name.toLowerCase().includes(needle));
  const inState = (value: Filter) => matches.filter((r) => value === "all" || r.state === value);
  const byId = new Map(rows.map((row) => [row.foundation.id, row]));
  const add = (
    <Button variant="primary" onClick={() => setAdding(true)}>
      <PlusIcon aria-hidden />
      {m.console_foundation_new()}
    </Button>
  );
  return (
    <Page>
      <PageHeader title={m.console_foundations()} actions={add} />
      <Block>
        <RecordList<Foundation>
          toolbar={
            <Toolbar
              inset
              search={search}
              onSearch={setSearch}
              placeholder={m.console_foundation_search()}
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
          }
          pages={{
            items: foundations,
            loading: query.isPending,
            error: query.error,
            retry: () => void query.refetch(),
            more: undefined,
            loadingMore: false,
          }}
          shown={inState(filter).map((row) => row.foundation)}
          columns={[
            { label: m.console_foundation(), main: true },
            { label: m.prepaid_plan(), width: "w-28", hide: "@2xl" },
            { label: m.console_quota(), width: "w-24", align: "right", hide: "@2xl" },
            { label: m.console_ends(), width: "w-32", hide: "@xl" },
            { label: m.console_status(), width: "w-32", strong: true },
          ]}
          row={({ id, name }) => {
            const row = byId.get(id);
            const agreement = row?.agreement;
            return {
              key: id,
              onClick: () =>
                void navigate({
                  to: "/foundations/$foundationId",
                  params: { foundationId: id },
                }),
              cells: [
                <span key="name" className="flex min-w-0 items-center gap-3">
                  <OrgAvatar name={name} size="md" />
                  <TwoLine
                    title={name}
                    note={m.console_schools({ count: formatNumber(row?.schools ?? 0) })}
                  />
                </span>,
                agreement ? planName(agreement.planCode) : "–",
                agreement ? formatNumber(agreement.studentQuota) : "–",
                agreement ? formatDate(new Date(agreement.endsOn)) : "–",
                row && row.state !== "none" ? (
                  <AgreementBadge key="state" state={row.state} />
                ) : (
                  <Badge key="state">{m.console_state_none()}</Badge>
                ),
              ],
            };
          }}
          empty={{
            title: m.console_foundations_none(),
            description: m.console_foundations_none_next(),
            action: add,
          }}
        />
      </Block>
      {adding && <FoundationForm onClose={() => setAdding(false)} />}
    </Page>
  );
}
