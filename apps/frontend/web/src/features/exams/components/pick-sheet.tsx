import type { ExamPaper, ExamQuestion } from "@cendekia/api-client/exam";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Checkbox } from "@cendekia/ui/components/checkbox";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";
import { Tags } from "@cendekia/ui/components/tag";
import { useState } from "react";

import { errorMessage } from "~/api/errors";
import { DirectoryCard } from "~/components/directory/directory-card";
import { plainWords } from "~/lib/rich-text";

import { useQuestionList } from "../hooks/use-question-list";
import { kindName } from "../model/question";
import { BankFilters } from "./bank-filters";

/** Picks questions of the exam's subject from the bank. A pick stays while the search or the page changes. */
export function PickSheet({
  unit,
  paper,
  onPick,
  onClose,
}: {
  unit: string;
  paper: ExamPaper;
  onPick: (questions: ExamQuestion[]) => void;
  onClose: () => void;
}) {
  const bank = useQuestionList(unit, paper.subjectId);
  const [picked, pick] = useState<readonly ExamQuestion[]>([]);
  const used = new Set(paper.items.map(({ question }) => question.id));
  const toggle = (question: ExamQuestion, on: boolean) =>
    pick((now) => (on ? [...now, question] : now.filter(({ id }) => id !== question.id)));
  return (
    <Sheet open onOpenChange={(open) => !open && onClose()}>
      <SheetContent width="lg" aria-describedby={undefined}>
        <SheetHeader>
          <SheetTitle>{m.exm_pick()}</SheetTitle>
        </SheetHeader>
        <SheetBody>
          <DirectoryCard
            list={bank.list}
            query={bank.query}
            placeholder={m.exm_search()}
            explain={errorMessage}
            filters={<BankFilters bank={bank} />}
            empty={
              bank.filtered
                ? { title: m.exm_no_match() }
                : { title: m.exm_pick_empty(), description: m.exm_pick_empty_hint() }
            }
          >
            {(items) => (
              <ul className="flex flex-col divide-y">
                {items.map((question) => (
                  <li key={question.id}>
                    <label
                      htmlFor={`pick-${question.id}`}
                      className="flex cursor-pointer gap-3 px-4 py-3 text-sm hover:bg-subtle has-disabled:cursor-default has-disabled:opacity-60"
                    >
                      <Checkbox
                        id={`pick-${question.id}`}
                        className="mt-0.5"
                        disabled={used.has(question.id)}
                        checked={
                          used.has(question.id) || picked.some(({ id }) => id === question.id)
                        }
                        onCheckedChange={(on) => toggle(question, on === true)}
                      />
                      <span className="min-w-0 flex-1 wrap-anywhere">
                        <span className="line-clamp-3 font-medium">
                          {plainWords(question.text)}
                        </span>
                        <Tags
                          items={[
                            question.grade,
                            question.topic,
                            kindName(question.kind),
                            question.authorName && m.exm_by({ name: question.authorName }),
                            used.has(question.id) && m.exm_used(),
                          ]}
                        />
                      </span>
                    </label>
                  </li>
                ))}
              </ul>
            )}
          </DirectoryCard>
        </SheetBody>
        <SheetFooter>
          <Button variant="ghost" onClick={onClose}>
            {m.period_cancel()}
          </Button>
          <Button
            className="sm:ml-auto"
            variant="primary"
            disabled={picked.length === 0}
            onClick={() => onPick([...picked])}
          >
            {picked.length
              ? m.exm_pick_add({ count: formatNumber(picked.length) })
              : m.exm_pick_add_none()}
          </Button>
        </SheetFooter>
      </SheetContent>
    </Sheet>
  );
}
