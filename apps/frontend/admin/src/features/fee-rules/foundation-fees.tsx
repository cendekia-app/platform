import { listFeeAuthorities, type UnitSummary } from "@cendekia/api-client/org";
import { formatCalendarDay, formatIsoDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { OrgAvatar } from "@cendekia/ui/components/avatar";
import { Badge } from "@cendekia/ui/components/badge";
import { useQueries } from "@tanstack/react-query";
import { useState } from "react";

import { RecordList } from "~/components/record-list";
import { TwoLine } from "~/components/two-line";
import { ok, readOptions } from "~/lib/console-api";
import { useDirectory } from "~/lib/directory";

import { RuleSheet } from "./components/rule-sheet";
import { feeKinds, sortRules, standing } from "./model";

/** What each school may collect from families. A school without an approved rule cannot bill anyone. */
export function FoundationFees({ foundation }: { foundation: string }) {
  const { query, units } = useDirectory();
  const [today] = useState(() => formatIsoDate(new Date()));
  const [opened, setOpened] = useState<string>();
  const schools = units.filter((unit) => unit.foundationId === foundation);
  const rules = useQueries({
    queries: schools.map(({ id }) => ({
      queryKey: ["fee-rules", id],
      queryFn: async () => (await ok(listFeeAuthorities(id, readOptions))).items,
    })),
  });
  const failed = rules.find(({ error }) => error);
  const rows = schools.map((unit, index) => ({ unit, rules: rules[index]?.data ?? [] }));
  const picked = rows.find(({ unit }) => unit.id === opened);
  return (
    <>
      <RecordList<{ unit: UnitSummary; rules: (typeof rows)[number]["rules"] }>
        title={m.console_fee_rules()}
        pages={{
          items: rows,
          loading: query.isPending || rules.some(({ isPending }) => isPending),
          error: query.error ?? failed?.error ?? null,
          retry: () => {
            void query.refetch();
            for (const rule of rules) if (rule.error) void rule.refetch();
          },
          more: undefined,
          loadingMore: false,
        }}
        columns={[
          { label: m.console_unit(), main: true },
          { label: m.console_fee_rule_until(), width: "w-36", hide: "@2xl" },
          { label: m.console_status(), width: "w-44", hide: "@xl" },
        ]}
        row={({ unit, rules: found }) => {
          const { waiting, latest } = sortRules(found);
          const state = standing(waiting ?? latest, today);
          const kinds = latest?.allowedFeeKinds.map((kind) => feeKinds[kind]()).join(", ");
          return {
            key: unit.id,
            onClick: () => setOpened(unit.id),
            cells: [
              <span key="name" className="flex min-w-0 items-center gap-3">
                <OrgAvatar name={unit.name} size="md" />
                <span className="grid min-w-0 justify-items-start gap-1">
                  <TwoLine title={unit.name} note={kinds} />
                  <Badge tone={state.tone} className="@xl:hidden">
                    {state.label}
                  </Badge>
                </span>
              </span>,
              latest ? formatCalendarDay(latest.validThrough) : "–",
              <Badge key="state" tone={state.tone}>
                {state.label}
              </Badge>,
            ],
          };
        }}
        empty={{ title: m.console_units_none(), description: m.console_units_none_next() }}
      />
      {picked && (
        <RuleSheet
          unit={picked.unit}
          rules={picked.rules}
          today={today}
          onClose={() => setOpened(undefined)}
        />
      )}
    </>
  );
}
