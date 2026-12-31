import type { CorrectionRequest } from "@cendekia/api-client/attendance";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Card, CardBody, CardHeader } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { cn } from "@cendekia/ui/lib/utils";
import { CaretRightIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage } from "~/api/errors";
import { ListState, Pager } from "~/components/directory/directory-card";
import { usePages } from "~/hooks/use-pages";

import { heldRegisters, pendingRequests } from "../hooks/review-api";
import { longDay, schoolToday } from "../model/school-day";
import { ReviewSheet, type ReviewCan } from "./review-sheet";
import { SemesterSelect, useSemesters } from "./semester-picker";

type Target = {
  classGroup: { id: string; name: string };
  day: string;
  closed?: CorrectionRequest;
};

/** Requests that wait for a decision, and the registers that count nowhere until someone reviews them. */
export function ReviewPanel({
  unit,
  can,
  onDirty,
}: {
  unit: string;
  can: ReviewCan;
  onDirty: (dirty: boolean) => void;
}) {
  const [picked, setPicked] = useState("");
  const [target, setTarget] = useState<Target>();
  const { query: years, options, semester } = useSemesters(unit, schoolToday(), picked);
  const pages = usePages();
  const requests = useQuery({
    queryKey: ["attendance-requests", unit, pages.cursor],
    queryFn: () => pendingRequests(unit, pages.cursor),
    gcTime: 0,
  });
  const held = useQuery({
    queryKey: ["attendance-held", unit, semester?.id],
    queryFn: () => heldRegisters(unit, semester?.id ?? ""),
    enabled: !!semester,
  });
  return (
    <>
      <Card>
        <CardHeader title={m.review_requests()} />
        <ListState
          query={requests}
          explain={errorMessage}
          empty={
            requests.data?.items.length === 0 && <EmptyState title={m.review_requests_empty()} />
          }
        >
          {({ items }) => (
            <Rows
              items={items.map((item) => ({
                key: item.id,
                day: item.day,
                name: item.classGroupName,
                detail: item.mine
                  ? m.review_mine()
                  : m.review_from({ name: item.makerName ?? m.review_unnamed() }),
                badge: item.mine ? m.review_waiting() : m.review_to_decide(),
                open: () =>
                  setTarget({
                    classGroup: { id: item.classGroupId, name: item.classGroupName },
                    day: item.day,
                    closed: item.yearClosed ? item : undefined,
                  }),
              }))}
            />
          )}
        </ListState>
        <Pager {...pages.pager(requests.data?.nextCursor)} />
      </Card>
      <Card>
        <CardHeader
          title={m.review_held()}
          description={held.data?.yearClosed ? m.review_held_closed() : m.review_held_hint()}
        />
        {semester && options.length > 1 && (
          <CardBody>
            <SemesterSelect options={options} value={semester.id} onChange={setPicked} />
          </CardBody>
        )}
        {!semester ? (
          <ListState
            query={years}
            explain={errorMessage}
            empty={years.data && <EmptyState title={m.recap_no_semester()} />}
          >
            {() => null}
          </ListState>
        ) : (
          <ListState
            query={held}
            explain={errorMessage}
            empty={held.data?.items.length === 0 && <EmptyState title={m.review_held_empty()} />}
          >
            {(data) => (
              <>
                <Rows
                  items={data.items.map((item) => ({
                    key: item.registerId,
                    day: item.day,
                    name: item.classGroupName,
                    detail: item.state === "voided" ? m.review_voided() : m.review_is_held(),
                    badge: item.pending ? m.review_waiting() : undefined,
                    open: data.yearClosed
                      ? undefined
                      : () =>
                          setTarget({
                            classGroup: { id: item.classGroupId, name: item.classGroupName },
                            day: item.day,
                          }),
                  }))}
                />
                {data.more && (
                  <CardBody>
                    <p className="text-sm text-muted-foreground">{m.review_more()}</p>
                  </CardBody>
                )}
              </>
            )}
          </ListState>
        )}
      </Card>
      {target && (
        <ReviewSheet
          unit={unit}
          {...target}
          can={can}
          onDirty={onDirty}
          onClose={() => setTarget(undefined)}
        />
      )}
    </>
  );
}

function Rows({
  items,
}: {
  items: {
    key: string;
    day: string;
    name: string;
    detail: string;
    badge?: string;
    /** Absent for a day that can only be read about here. */
    open?: () => void;
  }[];
}) {
  const row = "flex min-h-14 w-full items-center gap-3 px-2 py-2 text-left";
  return (
    <ul className="divide-y divide-border px-2 pb-2">
      {items.map((item) => {
        const body = (
          <>
            <span className="flex min-w-0 flex-1 flex-col">
              <span className="font-medium">
                {m.presence_class({ name: item.name })}, {longDay(item.day)}
              </span>
              <span className="text-sm wrap-anywhere text-muted-foreground">{item.detail}</span>
            </span>
            {item.badge && <Badge tone="warning">{item.badge}</Badge>}
          </>
        );
        return (
          <li key={item.key}>
            {item.open ? (
              <button
                type="button"
                onClick={item.open}
                className={cn(
                  row,
                  "rounded-lg outline-none hover:bg-accent focus-visible:shadow-focus",
                )}
              >
                {body}
                <CaretRightIcon aria-hidden className="shrink-0 text-muted-foreground" />
              </button>
            ) : (
              <div className={row}>{body}</div>
            )}
          </li>
        );
      })}
    </ul>
  );
}
