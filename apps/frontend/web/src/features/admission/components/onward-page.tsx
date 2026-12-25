import type { OnwardPupil } from "@cendekia/api-client/admission";
import { m } from "@cendekia/i18n/messages";
import { ActionDock } from "@cendekia/ui/components/action-dock";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { DataList, type DataColumn } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Tags } from "@cendekia/ui/components/tag";
import { PaperPlaneTiltIcon } from "@phosphor-icons/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { PageMessage } from "~/components/states/page-message";
import { standingOf } from "~/lib/admission-standing";

import { centralApi, centralKeys } from "../hooks/central-api";
import { day } from "../model/intake";
import { OnwardCodes } from "./onward-codes";
import { OnwardDialog, type Sending } from "./onward-dialog";

/** Pupils on the way to the next school of the foundation (spec 0057), and where each of them stands. */
export function OnwardPage({ unit, canSend }: { unit: string | null; canSend: boolean }) {
  if (!unit)
    return (
      <Page>
        <PageHeader title={m.onward_title()} />
        <Block>
          <PageMessage>{m.adm_pick_unit()}</PageMessage>
        </Block>
      </Page>
    );
  return <Sent unit={unit} canSend={canSend} />;
}

const columns: DataColumn[] = [
  { label: m.adm_child(), main: true },
  { label: m.onward_to(), width: "w-56", hide: "@2xl" },
  { label: m.online_sent_at(), width: "w-36", hide: "@xl" },
  { label: m.withdrawal_col_status(), width: "w-40 @2xl:w-60", strong: true },
];

function Sent({ unit, canSend }: { unit: string; canSend: boolean }) {
  const client = useQueryClient();
  const query = useQuery({
    queryKey: centralKeys.onward(unit),
    queryFn: () => centralApi.sent(unit),
    gcTime: 0,
  });
  const [asking, ask] = useState<"send" | Sending>();
  const none = query.data?.length === 0;
  const action = canSend && query.data && (
    <Button variant="primary" onClick={() => ask("send")}>
      <PaperPlaneTiltIcon aria-hidden />
      {m.onward_send()}
    </Button>
  );
  return (
    <Page className="wrap-anywhere">
      <PageHeader
        title={m.onward_title()}
        actions={!none && action && <span className="contents max-sm:hidden">{action}</span>}
      >
        <p className="text-sm text-muted-foreground">{m.onward_about()}</p>
      </PageHeader>
      <Block>
        <Card>
          <ListState
            query={query}
            explain={errorMessage}
            empty={
              none && (
                <EmptyState
                  icon={<PaperPlaneTiltIcon />}
                  title={m.onward_none()}
                  description={m.onward_none_hint()}
                  action={action || undefined}
                />
              )
            }
          >
            {(rows) => (
              <DataList
                columns={columns}
                rows={rows.map((row) => ({ key: row.id, cells: cells(row) }))}
              />
            )}
          </ListState>
        </Card>
      </Block>
      {!none && action && <ActionDock>{action}</ActionDock>}
      {asking === "send" && (
        <OnwardDialog
          unit={unit}
          onSent={(sending) => {
            ask(sending);
            void client.invalidateQueries({ queryKey: centralKeys.onward(unit) });
          }}
          onClose={() => ask(undefined)}
        />
      )}
      {typeof asking === "object" && (
        <OnwardCodes sending={asking} onClose={() => ask(undefined)} />
      )}
    </Page>
  );
}

function cells(row: OnwardPupil) {
  const { title, tone } = standingOf(row);
  return [
    <span key="name" className="min-w-0">
      <span className="block font-medium wrap-anywhere">{row.studentName}</span>
      <span className="@2xl:hidden">
        <Tags items={[row.schoolName, row.gradeLevel]} />
      </span>
      {row.byFamily && <Tags items={[m.onward_by_family()]} />}
      {row.reason && <span className="mt-1 block text-sm text-muted-foreground">{row.reason}</span>}
    </span>,
    <span key="to" className="min-w-0">
      <span className="block wrap-anywhere">{row.schoolName}</span>
      <Tags items={[row.waveName, row.gradeLevel]} />
    </span>,
    day(row.sentAt),
    <span key="state" className="flex flex-col items-start gap-1">
      <Badge tone={tone} className="h-auto py-1 text-left leading-tight whitespace-normal">
        {title}
      </Badge>
      {row.state === "offered" && row.offerUntil && (
        <span className="text-xs text-muted-foreground">
          {m.onward_until({ date: day(row.offerUntil) })}
        </span>
      )}
    </span>,
  ];
}
