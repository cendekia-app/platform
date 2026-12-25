import type { ExamQuestion } from "@cendekia/api-client/exam";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { DataList } from "@cendekia/ui/components/data-list";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { ClipboardTextIcon, PlusIcon } from "@phosphor-icons/react";
import { useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { firstPlace } from "~/api/lessons";
import { DirectoryCard } from "~/components/directory/directory-card";
import { QuestionFiles } from "~/components/questions/files";
import { PickUnit } from "~/components/states/pick-unit";
import { useLessons } from "~/hooks/use-lessons";
import { plainWords } from "~/lib/rich-text";

import { examApi, keys } from "../hooks/exam-api";
import { useQuestionList } from "../hooks/use-question-list";
import { kindName } from "../model/question";
import { BankFilters } from "./bank-filters";
import { PasteSheet } from "./paste-sheet";
import { QuestionReader } from "./question-reader";
import { QuestionSheet } from "./question-sheet";

type Props = { unit: string | null; canWrite: boolean };

/** The questions a teacher keeps, and those colleagues of the same subject share. */
export function BankPage({ unit, canWrite }: Props) {
  return unit ? (
    <QuestionFiles key={unit} scope={unit} load={(file) => examApi.file(unit, file)}>
      <Bank unit={unit} canWrite={canWrite} />
    </QuestionFiles>
  ) : (
    <PickUnit title={m.exm_bank()} />
  );
}

type Open = "add" | "paste" | ExamQuestion;

function Bank({ unit, canWrite }: Props & { unit: string }) {
  const client = useQueryClient();
  const lessons = useLessons(unit);
  const bank = useQuestionList(unit);
  const [open, setOpen] = useState<Open>();
  const close = () => setOpen(undefined);
  const writes = canWrite && lessons.mine.length > 0;
  const saved = (questions: ExamQuestion[]) => {
    void client.invalidateQueries({ queryKey: keys.questions(unit) });
    close();
    toast.success(m.exm_questions_saved({ count: formatNumber(questions.length) }));
  };
  const actions = writes && (
    <>
      <Button onClick={() => setOpen("paste")}>
        <ClipboardTextIcon aria-hidden />
        {m.exm_paste()}
      </Button>
      <Button variant="primary" onClick={() => setOpen("add")}>
        <PlusIcon aria-hidden />
        {m.exm_question_add()}
      </Button>
    </>
  );
  const sheet = { unit, lessons: lessons.mine, onSaved: saved, onClose: close };
  return (
    <Page className="wrap-anywhere">
      <PageHeader title={m.exm_bank()} actions={actions} />
      <Block>
        <DirectoryCard
          list={bank.list}
          query={bank.query}
          placeholder={m.exm_search()}
          explain={errorMessage}
          filters={<BankFilters bank={bank} subjects={lessons.subjects} />}
          empty={
            bank.filtered
              ? { title: m.exm_no_match() }
              : {
                  title: m.exm_bank_empty(),
                  description: writes ? m.exm_bank_empty_hint() : m.exm_bank_empty_read(),
                }
          }
        >
          {(items) => (
            <DataList
              columns={[
                { label: m.exm_question(), main: true },
                { label: m.exm_topic(), width: "w-40", hide: "@2xl" },
                { label: m.exm_subject(), width: "w-36", hide: "@xl" },
                { label: m.exm_grade(), width: "w-20", hide: "@xl" },
                { label: m.exm_author(), width: "w-36", hide: "@3xl" },
                { label: m.exm_kind(), width: "w-36" },
              ]}
              rows={items.map((question) => ({
                key: question.id,
                onClick: () => setOpen(question),
                cells: [
                  <span key="text" className="line-clamp-2">
                    {plainWords(question.text)}
                  </span>,
                  <span key="topic" className="line-clamp-2">
                    {question.topic}
                  </span>,
                  lessons.subjectName(question.subjectId),
                  question.grade,
                  question.mine
                    ? question.shared
                      ? m.exm_mine_shared()
                      : m.exm_mine()
                    : (question.authorName ?? ""),
                  kindName(question.kind),
                ],
              }))}
            />
          )}
        </DirectoryCard>
      </Block>
      {open === "add" && <QuestionSheet {...sheet} place={firstPlace(lessons.mine)} />}
      {open === "paste" && <PasteSheet {...sheet} place={firstPlace(lessons.mine)} />}
      {typeof open === "object" &&
        (writes && open.mine ? (
          <QuestionSheet {...sheet} question={open} place={open} />
        ) : (
          <QuestionReader question={open} onClose={close} />
        ))}
    </Page>
  );
}
