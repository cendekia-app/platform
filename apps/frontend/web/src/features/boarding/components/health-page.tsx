import { ApiError } from "@cendekia/api-client";
import type { HealthVisits } from "@cendekia/api-client/boarding";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { DataList, type DataColumn } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { FirstAidKitIcon, PlusIcon } from "@phosphor-icons/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { PickUnit } from "~/components/states/pick-unit";
import { momentText } from "~/lib/boarding-leave";
import { outcomes } from "~/lib/health-visit";

import { boardingApi, keys } from "../hooks/boarding-api";
import { restingNow } from "../model/visits";
import { PupilHealthSheet } from "./pupil-health-sheet";
import { VisitSheet } from "./visit-sheet";

/** The health post, for its keepers only (0063 FR-013). */
export function HealthPage({ unit }: { unit: string | null }) {
  return unit ? <Post key={unit} unit={unit} /> : <PickUnit title={m.nav_health_post()} />;
}

const columns: DataColumn[] = [
  { label: m.lvo_pupil(), main: true },
  { label: m.hps_time(), width: "w-44", hide: "@lg" },
  { label: m.hpo_complaint(), width: "w-64", hide: "@2xl" },
  { label: m.hpo_result(), width: "w-44", align: "right", strong: true },
];

const isRefused = (error: unknown) => error instanceof ApiError && error.status === 403;

type Asked = { sheet: "visit" | "pupil"; student?: string };

const visitRow = (visit: HealthVisits["items"][number], onClick: () => void) => ({
  key: visit.id,
  onClick,
  cells: [
    <span key="pupil" className="flex min-w-0 flex-col gap-0.5">
      <span>{visit.studentName}</span>
      <span className="text-sm font-normal text-muted-foreground @lg:hidden">
        {momentText(visit.visitedAt)}
      </span>
    </span>,
    momentText(visit.visitedAt),
    <span key="complaint" className="line-clamp-2">
      {visit.complaint}
    </span>,
    visit.voidReason ? (
      <Badge key="result">{m.brd_state_cancelled()}</Badge>
    ) : (
      <Badge key="result" tone={outcomes[visit.outcome].tone}>
        {outcomes[visit.outcome].name()}
      </Badge>
    ),
  ],
});

function Post({ unit }: { unit: string }) {
  const client = useQueryClient();
  const [asked, ask] = useState<Asked>();
  const query = useQuery({
    queryKey: keys.visits(unit),
    queryFn: () => boardingApi.visits(unit),
    gcTime: 0,
  });
  const post = query.data;
  const settle = (text: string, next?: Asked) => {
    void client.invalidateQueries({ queryKey: keys.all(unit) });
    toast.success(text);
    ask(next);
  };
  const add = post && post.residents.length > 0 && (
    <Button
      variant="primary"
      className="pointer-coarse:min-h-11"
      onClick={() => ask({ sheet: "visit" })}
    >
      <PlusIcon aria-hidden />
      {m.hps_new()}
    </Button>
  );
  return (
    <Page className="wrap-anywhere">
      <PageHeader title={m.nav_health_post()} actions={!!post?.items.length && add} />
      <Block>
        <Card>
          <CardHeader
            icon={<FirstAidKitIcon />}
            title={m.hps_visits()}
            description={
              post &&
              post.items.length > 0 &&
              `${m.hps_resting()}: ${formatNumber(restingNow(post))}`
            }
          />
          {isRefused(query.error) ? (
            <EmptyState title={errorMessage(query.error)} description={m.hps_closed_hint()} />
          ) : (
            <ListState
              query={query}
              explain={errorMessage}
              empty={
                post?.items.length === 0 ? (
                  <EmptyState
                    title={m.hps_none()}
                    description={post.residents.length ? m.hps_none_hint() : m.lvo_no_resident()}
                    action={add || undefined}
                  />
                ) : undefined
              }
            >
              {({ items }) => (
                <DataList
                  columns={columns}
                  rows={items.map((visit) =>
                    visitRow(visit, () => ask({ sheet: "pupil", student: visit.studentId })),
                  )}
                />
              )}
            </ListState>
          )}
        </Card>
      </Block>
      <Sheets unit={unit} asked={asked} residents={post?.residents} ask={ask} onSaved={settle} />
    </Page>
  );
}

/** The sheet asked for, over the visits. */
function Sheets({
  unit,
  asked,
  residents,
  ask,
  onSaved,
}: {
  unit: string;
  asked: Asked | undefined;
  residents: Awaited<ReturnType<typeof boardingApi.visits>>["residents"] | undefined;
  ask: (next: Asked | undefined) => void;
  onSaved: (text: string, next?: Asked) => void;
}) {
  return (
    <>
      {asked?.sheet === "visit" && residents && (
        <VisitSheet
          unit={unit}
          residents={residents}
          student={asked.student}
          onSaved={() => onSaved(m.hps_saved())}
          onClose={() => ask(undefined)}
        />
      )}
      {asked?.sheet === "pupil" && asked.student && (
        <PupilHealthSheet
          unit={unit}
          student={asked.student}
          onVisit={
            residents?.some(({ id }) => id === asked.student)
              ? () => ask({ sheet: "visit", student: asked.student })
              : undefined
          }
          onSaved={(text) => onSaved(text, asked)}
          onClose={() => ask(undefined)}
        />
      )}
    </>
  );
}
