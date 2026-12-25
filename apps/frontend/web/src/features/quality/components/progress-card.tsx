import type { Evaluation } from "@cendekia/api-client/quality";
import { formatDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardFooter } from "@cendekia/ui/components/card";
import { Progress } from "@cendekia/ui/components/progress";

import type { EvaluationAccess } from "../model/access";
import { judged, nextOpen } from "../model/evaluation";

/** How far the evaluation is, with the one step that comes next. */
export function ProgressCard({
  evaluation: { items, finishedOn, source },
  can,
  onOpen,
  onFinish,
}: {
  evaluation: Evaluation;
  can: EvaluationAccess;
  onOpen: (number: number) => void;
  onFinish: () => void;
}) {
  const done = judged(items);
  const next = nextOpen(items);
  return (
    <Card>
      <div className="flex flex-wrap items-center gap-x-6 gap-y-4 p-5">
        <div className="min-w-56 flex-1">
          <p className="mb-2 flex flex-wrap items-center gap-2 font-medium">
            {next === undefined
              ? m.evl_progress_all()
              : m.evl_progress({ done, total: items.length })}
            {finishedOn && (
              <Badge tone="success">
                {m.evl_finished_on({ date: formatDate(new Date(finishedOn)) })}
              </Badge>
            )}
          </p>
          <Progress
            value={done}
            max={items.length}
            tone={next === undefined ? "success" : "primary"}
            aria-label={m.evl_progress({ done, total: items.length })}
          />
        </div>
        {can.edit && next !== undefined && !finishedOn && (
          <Button variant="primary" className="max-sm:w-full" onClick={() => onOpen(next)}>
            {done ? m.evl_continue() : m.evl_start()}
          </Button>
        )}
        {can.finish && next === undefined && !finishedOn && (
          <Button variant="primary" className="max-sm:w-full" onClick={onFinish}>
            {m.evl_finish()}
          </Button>
        )}
      </div>
      <CardFooter>
        <p className="text-sm text-muted-foreground">{m.evl_source({ source: source })}</p>
      </CardFooter>
    </Card>
  );
}
