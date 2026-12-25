import type { GrantItem } from "@cendekia/api-client/quality";
import { formatDate, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { FigureStrip } from "@cendekia/ui/components/figure-strip";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { useState } from "react";

import { ExportMenu } from "~/components/data-transfer/export-menu";

import type { PlanAccess } from "../model/access";
import { money, planTable } from "../model/grant";
import { LimitsCard } from "./limits-card";
import { PlanCard } from "./plan-card";
import { PlanDialogs, type PlanStep } from "./plan-dialogs";
import { WithGrant, type OneGrant } from "./with-grant";

/** What a year of grant money will buy, beside the limits of the regulation (spec 0056, FR-020 to FR-023). */
export function PlanPage({ unit, can }: { unit: string | null; can: PlanAccess }) {
  return (
    <WithGrant unit={unit} title={m.nav_school_budget_plan()} canPlan={can.plan}>
      {(one) => <Plan key={one.grant.id} {...one} can={can} />}
    </WithGrant>
  );
}

function Plan({ unit, grant, picker, onAdd, settle, can }: OneGrant & { can: PlanAccess }) {
  const [asking, ask] = useState<PlanStep>();
  const { items, totals, approved, metOn } = grant;
  const left = money(grant) - totals.planned;
  const drafts = can.plan && !approved;
  return (
    <Page className="wrap-anywhere">
      <PageHeader
        title={m.nav_school_budget_plan()}
        actions={<PlanActions {...{ grant, picker, onAdd, can }} onAsk={ask} />}
      />
      <Block>
        <FigureStrip
          items={[
            {
              label: m.bos_money(),
              value: formatRupiah(money(grant)),
              foot: grant.carried
                ? m.bos_money_carried({ amount: formatRupiah(grant.carried) })
                : m.bos_money_plain(),
            },
            {
              label: m.bos_planned(),
              value: formatRupiah(totals.planned),
              foot: m.bos_planned_count({ count: items.length }),
            },
            {
              label: left < 0 ? m.bos_overplanned() : m.bos_unplanned(),
              value: formatRupiah(Math.abs(left)),
              warn: left < 0,
              foot: (
                <Badge tone={approved ? "success" : "warning"}>
                  {approved && metOn
                    ? m.bos_approved_on({ date: formatDate(new Date(metOn), { month: "short" }) })
                    : m.bos_draft()}
                </Badge>
              ),
            },
          ]}
        />
      </Block>
      <Block>
        <LimitsCard grant={grant} measure="planned" />
      </Block>
      <Block>
        <PlanCard
          grant={grant}
          {...(drafts && {
            onAdd: () => ask({ kind: "item" }),
            onEdit: (item: GrantItem) => ask({ kind: "item", item }),
            onRemove: (item: GrantItem) => ask({ kind: "remove", item }),
          })}
        />
      </Block>
      {asking && (
        <PlanDialogs
          {...{ unit, grant, asking }}
          onSaved={(saved, message) => {
            settle(saved, message);
            ask(undefined);
          }}
          onClose={() => ask(undefined)}
        />
      )}
    </Page>
  );
}

function PlanActions({
  grant,
  picker,
  onAdd,
  can,
  onAsk,
}: Pick<OneGrant, "grant" | "picker" | "onAdd"> & {
  can: PlanAccess;
  onAsk: (step: PlanStep) => void;
}) {
  const { title, year, items, approved } = grant;
  const drafts = can.plan && !approved;
  return (
    <>
      {picker}
      {items.length > 0 && (
        <ExportMenu subject={m.bos_plan_export({ title, year })} table={() => planTable(grant)} />
      )}
      {onAdd && <Button onClick={onAdd}>{m.bos_add()}</Button>}
      {drafts && <Button onClick={() => onAsk({ kind: "money" })}>{m.bos_edit()}</Button>}
      {approved && can.approve && (
        <Button onClick={() => onAsk({ kind: "reopen" })}>{m.bos_reopen()}</Button>
      )}
      {!approved && can.approve && items.length > 0 && (
        <Button variant="primary" onClick={() => onAsk({ kind: "approve" })}>
          {m.bos_approve()}
        </Button>
      )}
    </>
  );
}
