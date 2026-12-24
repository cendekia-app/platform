import type { ExamQuestion } from "@cendekia/api-client/exam";
import { m } from "@cendekia/i18n/messages";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";
import { Tags } from "@cendekia/ui/components/tag";

import { kindName } from "../model/question";
import { QuestionBody } from "./question-body";

/** A colleague's question: read, not changed. */
export function QuestionReader({
  question,
  onClose,
}: {
  question: ExamQuestion;
  onClose: () => void;
}) {
  return (
    <Sheet open onOpenChange={(open) => !open && onClose()}>
      <SheetContent width="lg" aria-describedby={undefined}>
        <SheetHeader>
          <SheetTitle>{m.exm_question()}</SheetTitle>
        </SheetHeader>
        <SheetBody className="flex flex-col gap-4">
          <Tags
            items={[
              question.grade,
              question.topic,
              kindName(question.kind),
              question.authorName && m.exm_by({ name: question.authorName }),
            ]}
          />
          <QuestionBody content={question} />
        </SheetBody>
      </SheetContent>
    </Sheet>
  );
}
