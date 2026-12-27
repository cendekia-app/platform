import type { ConductPolicy } from "@cendekia/api-client/affairs";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { DataList } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { ArrowUpTrayIcon } from "@heroicons/react/20/solid";
import { ListChecksIcon, PencilSimpleIcon, StairsIcon } from "@phosphor-icons/react";
import { useQuery, useQueryClient, type UseQueryResult } from "@tanstack/react-query";
import { type ReactNode, useState } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { ExportMenu } from "~/components/data-transfer/export-menu";
import { ListState } from "~/components/directory/directory-card";
import { PickUnit } from "~/components/states/pick-unit";

import { affairsApi, keys } from "../hooks/affairs-api";
import { draftOf, type PolicyDraft } from "../model/policy";
import { RulesImport } from "./rules-import";
import { RulesSheet } from "./rules-sheet";

type Props = { unit: string | null; canWrite: boolean };

/** The school's own rules, their points and what follows from them (spec 0042 FR-001). */
export function RulesPage({ unit, canWrite }: Props) {
  if (!unit) return <PickUnit title={m.aff_rules()} />;
  return <Rules key={unit} {...{ unit, canWrite }} />;
}

function Rules({ unit, canWrite }: { unit: string; canWrite: boolean }) {
  const client = useQueryClient();
  const query = useQuery({ queryKey: keys.policy(unit), queryFn: () => affairsApi.policy(unit) });
  const [draft, edit] = useState<PolicyDraft>();
  const [importing, bring] = useState(false);
  const policy = query.data;
  const empty = policy?.rules.length === 0;
  const editable = canWrite ? policy : undefined;
  const change = editable && (
    <Button variant="primary" onClick={() => edit(draftOf(editable))}>
      <PencilSimpleIcon aria-hidden />
      {m.aff_rules_edit()}
    </Button>
  );
  return (
    <Page className="wrap-anywhere">
      <PageHeader
        title={m.aff_rules()}
        actions={
          <>
            {editable && (
              <Button onClick={() => bring(true)}>
                <ArrowUpTrayIcon aria-hidden />
                {m.kit_import()}
              </Button>
            )}
            {policy && !empty && (
              <ExportMenu
                subject={m.aff_rules().toLowerCase()}
                table={() => ({
                  header: [m.aff_rule(), m.aff_points_label()],
                  rows: policy.rules.map(({ title, points }) => [title, points]),
                })}
              />
            )}
            {!empty && change}
          </>
        }
      />
      <Block className="grid items-start gap-3 @4xl:grid-cols-[2fr_1fr]">
        <RuleCard {...{ query, canWrite, change }} />
        {policy && !empty && <Steps policy={policy} />}
      </Block>
      {importing && policy && (
        <RulesImport
          known={policy.rules.length ? draftOf(policy).rules : []}
          onBring={(rules) => {
            const now = draftOf(policy);
            edit({ ...now, rules: [...(empty ? [] : now.rules), ...rules] });
            bring(false);
          }}
          onClose={() => bring(false)}
        />
      )}
      {draft && policy && (
        <RulesSheet
          unit={unit}
          start={draft}
          version={policy.version}
          onSaved={(saved) => {
            client.setQueryData(keys.policy(unit), saved);
            edit(undefined);
            toast.success(m.aff_rules_saved());
          }}
          onClose={() => {
            edit(undefined);
            void query.refetch();
          }}
        />
      )}
    </Page>
  );
}

function RuleCard({
  query,
  canWrite,
  change,
}: {
  query: UseQueryResult<ConductPolicy>;
  canWrite: boolean;
  change: ReactNode;
}) {
  const empty = query.data?.rules.length === 0;
  return (
    <Card>
      <CardHeader title={m.aff_rules_list()} icon={<ListChecksIcon />} />
      <ListState
        query={query}
        explain={errorMessage}
        empty={
          empty ? (
            <EmptyState
              title={m.aff_rules_empty()}
              description={canWrite ? m.aff_rules_empty_hint() : m.aff_rules_empty_read()}
              action={change}
            />
          ) : undefined
        }
      >
        {({ rules }) => (
          <DataList
            columns={[
              { label: m.aff_rule(), main: true },
              { label: m.aff_points_label(), width: "w-16", align: "right", strong: true },
            ]}
            rows={rules.map(({ id, title, points }) => ({
              key: id,
              cells: [title, formatNumber(points)],
            }))}
          />
        )}
      </ListState>
    </Card>
  );
}

const Steps = ({ policy: { steps } }: { policy: ConductPolicy }) => (
  <Card>
    <CardHeader title={m.aff_steps()} icon={<StairsIcon />} />
    {steps.length ? (
      <ol className="flex flex-col divide-y px-5 pb-3 text-sm">
        {steps.map(({ points, action }) => (
          <li key={points} className="py-3">
            <p className="text-muted-foreground tabular">
              {m.aff_step_from({ count: formatNumber(points) })}
            </p>
            <p className="font-medium">{action}</p>
          </li>
        ))}
      </ol>
    ) : (
      <p className="px-5 pb-5 text-sm text-muted-foreground">{m.aff_steps_empty()}</p>
    )}
  </Card>
);
