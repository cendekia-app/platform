import type { ExamItem, ExamPaper } from "@cendekia/api-client/exam";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardFooter } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Input } from "@cendekia/ui/components/input";
import { Tags } from "@cendekia/ui/components/tag";
import {
  ArrowDownIcon,
  ArrowUpIcon,
  ClipboardTextIcon,
  ListChecksIcon,
  PencilSimpleIcon,
  TrashIcon,
} from "@phosphor-icons/react";

import type { usePaper } from "../hooks/use-paper";
import { movePick, type Direction } from "../model/paper";
import { kindName, perLine } from "../model/question";
import { QuestionBody } from "./question-body";

/** The ways a question gets into an exam. */
export type Adding = "pick" | "write" | "paste";

/** The questions of an exam in order. While it is a draft each can move, change its points or go. */
export function PaperItems({
  paper,
  draft,
  editable,
  onAdd,
}: {
  paper: ExamPaper;
  draft: ReturnType<typeof usePaper>;
  editable: boolean;
  onAdd: (way: Adding) => void;
}) {
  const { picks, arrange, busy } = draft;
  const add = editable && (
    <>
      <Button variant={paper.items.length ? "secondary" : "primary"} onClick={() => onAdd("pick")}>
        <ListChecksIcon aria-hidden />
        {m.exm_pick()}
      </Button>
      <Button onClick={() => onAdd("write")}>
        <PencilSimpleIcon aria-hidden />
        {m.exm_write()}
      </Button>
      <Button onClick={() => onAdd("paste")}>
        <ClipboardTextIcon aria-hidden />
        {m.exm_paste()}
      </Button>
    </>
  );
  if (!paper.items.length)
    return (
      <Card>
        <EmptyState
          icon={<ListChecksIcon />}
          title={m.exm_items_empty()}
          description={editable ? m.exm_items_empty_hint() : undefined}
          action={add && <div className="flex flex-wrap justify-center gap-2">{add}</div>}
        />
      </Card>
    );
  return (
    <Card>
      <ol className="flex flex-col divide-y">
        {paper.items.map((item, index) => (
          <li key={item.question.id} className="flex flex-col gap-3 px-4 py-4 sm:flex-row sm:px-5">
            <div className="flex min-w-0 flex-1 gap-3">
              <span className="w-6 shrink-0 text-sm font-semibold tabular">{item.number}.</span>
              <div className="min-w-0 flex-1">
                <QuestionBody content={item.question} />
                <Tags
                  className="mt-2"
                  items={[
                    kindName(item.question.kind),
                    item.question.topic,
                    m.exm_points_of({ count: formatNumber(item.maxPoints) }),
                  ]}
                />
              </div>
            </div>
            {editable && (
              <ItemControls
                key={`${item.question.id}:${item.points}`}
                item={item}
                last={index === paper.items.length - 1}
                busy={busy}
                onMove={(to) => arrange(movePick(picks, index, to))}
                onRemove={() => arrange(picks.filter((_, i) => i !== index))}
                onPoints={(points) =>
                  arrange(
                    picks.map((pick, i) =>
                      i === index ? Object.assign({}, pick, { points }) : pick,
                    ),
                  )
                }
              />
            )}
          </li>
        ))}
      </ol>
      <CardFooter className="flex-wrap justify-between gap-3">
        <p className="text-sm text-muted-foreground tabular">
          {m.exm_total({
            count: formatNumber(paper.items.length),
            points: formatNumber(paper.maxPoints),
          })}
        </p>
        {add && <div className="flex flex-wrap gap-2">{add}</div>}
      </CardFooter>
    </Card>
  );
}

function ItemControls({
  item: { number, points, question },
  last,
  busy,
  onMove,
  onRemove,
  onPoints,
}: {
  item: ExamItem;
  last: boolean;
  busy: boolean;
  onMove: (to: Direction) => void;
  onRemove: () => void;
  onPoints: (points: number) => void;
}) {
  return (
    <div className="flex shrink-0 items-center gap-1 self-end sm:self-start">
      <label className="mr-1 flex items-center gap-2 text-sm text-muted-foreground">
        {perLine(question.kind) ? m.exm_points_line() : m.exm_points()}
        <Input
          aria-label={m.exm_points_for({ number })}
          inputMode="numeric"
          maxLength={3}
          disabled={busy}
          defaultValue={points}
          className="w-14 text-center tabular"
          onFocus={(event) => event.currentTarget.select()}
          onKeyDown={(event) => event.key === "Enter" && event.currentTarget.blur()}
          onBlur={(event) => {
            const next = Number(event.target.value);
            if (!Number.isInteger(next) || next < 1 || next > 100)
              event.target.value = String(points);
            else if (next !== points) onPoints(next);
          }}
        />
      </label>
      <Button
        variant="ghost"
        size="icon"
        aria-label={m.exm_move_up({ number })}
        disabled={busy || number === 1}
        onClick={() => onMove("up")}
      >
        <ArrowUpIcon aria-hidden />
      </Button>
      <Button
        variant="ghost"
        size="icon"
        aria-label={m.exm_move_down({ number })}
        disabled={busy || last}
        onClick={() => onMove("down")}
      >
        <ArrowDownIcon aria-hidden />
      </Button>
      <Button
        variant="ghost"
        size="icon"
        aria-label={m.exm_remove({ number })}
        disabled={busy}
        onClick={onRemove}
      >
        <TrashIcon aria-hidden />
      </Button>
    </div>
  );
}
