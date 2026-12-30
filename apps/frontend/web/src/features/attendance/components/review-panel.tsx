import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Card, CardBody, CardHeader } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { CaretRightIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";

import { heldRegisters, pendingRequests } from "../hooks/review-api";
import { longDay, schoolToday } from "../model/school-day";
import { ReviewSheet, type ReviewCan } from "./review-sheet";
import { SemesterSelect, useSemesters } from "./semester-picker";

type Target = { classGroup: { id: string; name: string }; day: string };

/** Requests that wait for a decision, and the registers that count nowhere until someone reviews them. */
export function ReviewPanel({ unit, can }: { unit: string; can: ReviewCan }) {
  const [picked, setPicked] = useState("");
  const [target, setTarget] = useState<Target>();
  const { query: years, options, semester } = useSemesters(unit, schoolToday(), picked);
  const requests = useQuery({
    queryKey: ["attendance-requests", unit],
    queryFn: () => pendingRequests(unit),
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
                  }),
              }))}
            />
          )}
        </ListState>
      </Card>
      <Card>
        <CardHeader title={m.review_held()} description={m.review_held_hint()} />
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
                    open: () =>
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
        <ReviewSheet unit={unit} {...target} can={can} onClose={() => setTarget(undefined)} />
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
    open: () => void;
  }[];
}) {
  return (
    <ul className="divide-y divide-border px-2 pb-2">
      {items.map((item) => (
        <li key={item.key}>
          <button
            type="button"
            onClick={item.open}
            className="flex min-h-14 w-full items-center gap-3 rounded-lg px-2 py-2 text-left outline-none hover:bg-accent focus-visible:shadow-focus"
          >
            <span className="flex min-w-0 flex-1 flex-col">
              <span className="font-medium">
                {m.presence_class({ name: item.name })}, {longDay(item.day)}
              </span>
              <span className="text-sm wrap-anywhere text-muted-foreground">{item.detail}</span>
            </span>
            {item.badge && <Badge tone="warning">{item.badge}</Badge>}
            <CaretRightIcon aria-hidden className="shrink-0 text-muted-foreground" />
          </button>
        </li>
      ))}
    </ul>
  );
}
