import type { ExamAnalysis, ExamItemFacts, ExamPaper } from "@cendekia/api-client/exam";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Card } from "@cendekia/ui/components/card";
import { DataList } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { FigureStrip } from "@cendekia/ui/components/figure-strip";
import { Progress } from "@cendekia/ui/components/progress";
import { Select } from "@cendekia/ui/components/select";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";
import { Toolbar } from "@cendekia/ui/components/toolbar";
import { ChartBarIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage } from "~/api/errors";
import { ExportMenu } from "~/components/data-transfer/export-menu";
import { ListState } from "~/components/directory/directory-card";
import { plainWords } from "~/lib/rich-text";

import { examApi, keys } from "../hooks/exam-api";
import { advice, levelName } from "../model/analysis";
import { analysisTable } from "../model/export";
import { QuestionBody } from "./question-body";

const all = "all";
const percent = (value: number) => m.exm_percent({ value: formatNumber(value) });

/** How hard each question was, whether it told strong from weak pupils, and which options did their work. */
export function AnalysisView({ unit, paper }: { unit: string; paper: ExamPaper }) {
  const [sitting, choose] = useState(all);
  const [open, setOpen] = useState<ExamItemFacts>();
  const id = sitting === all ? undefined : sitting;
  const query = useQuery({
    queryKey: keys.analysis(unit, paper.id, id),
    queryFn: () => examApi.analysis(unit, paper.id, id),
  });
  const found = query.data;
  const question = paper.items.find(({ number }) => number === open?.number)?.question;
  return (
    <>
      {found && found.pupils > 0 && <Figures found={found} />}
      <Card>
        {paper.sittings.length > 0 && (
          <Toolbar
            inset
            className="border-b"
            filters={
              <Select
                aria-label={m.exm_class()}
                className="w-44"
                value={sitting}
                onValueChange={choose}
                options={[
                  { value: all, label: m.exm_any_class() },
                  ...paper.sittings.map((one) => ({ value: one.id, label: one.classGroupName })),
                ]}
              />
            }
            actions={
              found &&
              found.pupils > 0 && (
                <ExportMenu
                  subject={m.exm_analysis_export({ title: paper.title })}
                  table={() => analysisTable(found)}
                />
              )
            }
          />
        )}
        <ListState
          query={query}
          explain={errorMessage}
          empty={
            found?.pupils === 0 ? (
              <EmptyState
                icon={<ChartBarIcon />}
                title={m.exm_analysis_empty()}
                description={m.exm_analysis_empty_hint()}
              />
            ) : undefined
          }
        >
          {({ items }) => (
            <DataList
              columns={[
                { label: m.exm_question(), main: true },
                { label: m.exm_earned(), width: "w-24", align: "right", strong: true },
                { label: m.exm_level(), width: "w-24", hide: "@lg" },
                { label: m.exm_separation(), width: "w-28", align: "right", hide: "@xl" },
                { label: m.exm_note(), width: "w-36", hide: "@2xl" },
              ]}
              rows={items.map((item) => ({
                key: String(item.number),
                onClick: () => setOpen(item),
                cells: [
                  <span key="text" className="line-clamp-2">
                    {item.number}. {plainWords(paper.items[item.number - 1]?.question.text ?? "")}
                  </span>,
                  percent(item.earned),
                  levelName(item.level),
                  item.separation === undefined ? "–" : formatNumber(item.separation),
                  advice(item).length > 0 && (
                    <Badge key="note" tone="warning">
                      {m.exm_check()}
                    </Badge>
                  ),
                ],
              }))}
            />
          )}
        </ListState>
      </Card>
      {open && question && found && (
        <Sheet open onOpenChange={(visible) => !visible && setOpen(undefined)}>
          <SheetContent width="lg" aria-describedby={undefined}>
            <SheetHeader>
              <SheetTitle>{m.exm_question_nth({ number: open.number })}</SheetTitle>
            </SheetHeader>
            <SheetBody className="flex flex-col gap-5">
              <QuestionBody content={question} />
              <ItemUse item={open} pupils={found.pupils} />
            </SheetBody>
          </SheetContent>
        </Sheet>
      )}
    </>
  );
}

function Figures({ found }: { found: ExamAnalysis }) {
  return (
    <FigureStrip
      items={[
        {
          label: m.exm_average(),
          value: formatNumber(found.average),
          of: m.exm_average_of({ count: formatNumber(found.pupils) }),
        },
        { label: m.exm_highest(), value: formatNumber(found.highest) },
        { label: m.exm_lowest(), value: formatNumber(found.lowest) },
      ]}
    />
  );
}

function ItemUse({ item, pupils }: { item: ExamItemFacts; pupils: number }) {
  const notes = advice(item);
  return (
    <>
      <dl className="grid grid-cols-3 gap-3 text-sm">
        {[
          [m.exm_earned(), percent(item.earned)],
          [m.exm_level(), levelName(item.level)],
          [m.exm_separation(), item.separation === undefined ? "–" : formatNumber(item.separation)],
        ].map(([name, value]) => (
          <div key={name}>
            <dt className="text-muted-foreground">{name}</dt>
            <dd className="font-semibold tabular">{value}</dd>
          </div>
        ))}
      </dl>
      {item.separation === undefined && (
        <p className="text-sm text-muted-foreground">{m.exm_separation_few()}</p>
      )}
      {item.options.length > 0 && (
        <ul className="flex flex-col gap-2 text-sm">
          {item.options.map(({ letter, correct, pupils: count }) => (
            <li key={letter} className="flex items-center gap-3">
              <span className="w-16 shrink-0 font-medium">
                {correct ? m.exm_key_letter({ letter }) : letter}
              </span>
              <Progress
                className="flex-1"
                aria-label={m.exm_chose({ letter })}
                value={count}
                max={pupils}
                tone={correct ? "success" : "primary"}
              />
              <span className="w-20 shrink-0 text-right text-muted-foreground tabular">
                {m.exm_pupils({ count: formatNumber(count) })}
              </span>
            </li>
          ))}
        </ul>
      )}
      {notes.length > 0 && (
        <ul className="flex flex-col gap-1 text-sm text-warning-ink">
          {notes.map((note) => (
            <li key={note}>{note}</li>
          ))}
        </ul>
      )}
    </>
  );
}
