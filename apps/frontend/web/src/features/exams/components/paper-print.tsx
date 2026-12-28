import type { ExamPaper } from "@cendekia/api-client/exam";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Segmented } from "@cendekia/ui/components/segmented";
import { PrinterIcon } from "@phosphor-icons/react";
import { useState, type ReactNode } from "react";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { PaperPreview, PrintJob } from "~/components/documents/paper";
import { BackTitle } from "~/components/page/back-title";
import { useLetterhead } from "~/hooks/use-letterhead";

import { AnswerForm, Blueprint, KeyPaper, QuestionPaper, type SheetProps } from "./print-sheets";

const sheets = {
  questions: { name: m.exm_sheet_questions, Sheet: QuestionPaper },
  answers: { name: m.exm_sheet_answers, Sheet: AnswerForm },
  key: { name: m.exm_sheet_key, Sheet: KeyPaper },
  blueprint: { name: m.exm_sheet_blueprint, Sheet: Blueprint },
} satisfies Record<string, { name: () => string; Sheet: (props: SheetProps) => ReactNode }>;
type SheetName = keyof typeof sheets;
const names = Object.keys(sheets) as SheetName[];

/** What a teacher hands out or files for one exam, shown as it prints. A draft says so on every page. */
export function PaperPrint({
  unit,
  paper,
  subject,
  onBack,
}: {
  unit: string;
  paper: ExamPaper;
  subject: string;
  onBack: () => void;
}) {
  const school = useLetterhead(unit);
  const [name, show] = useState<SheetName>("questions");
  const [printing, print] = useState(false);
  const { Sheet } = sheets[name];
  const draft = paper.status === "draft";
  const sheet = school.data && <Sheet paper={paper} subject={subject} school={school.data} />;
  return (
    <Page className="wrap-anywhere">
      <PageHeader
        title={
          <BackTitle back={m.exm_paper_back()} onBack={onBack}>
            {m.exm_print_title({ title: paper.title })}
          </BackTitle>
        }
        actions={
          <Button variant="primary" disabled={!sheet} onClick={() => print(true)}>
            <PrinterIcon aria-hidden />
            {m.exm_print()}
          </Button>
        }
      />
      <Block className="flex flex-col gap-3">
        <Segmented
          className="self-start"
          label={m.exm_sheets()}
          value={name}
          onChange={show}
          options={names.map((value) => ({ value, label: sheets[value].name() }))}
        />
        <Card>
          <ListState query={school} explain={errorMessage}>
            {() => (
              <div className="bg-muted p-3 sm:p-6">
                <PaperPreview draft={draft}>{sheet}</PaperPreview>
              </div>
            )}
          </ListState>
        </Card>
      </Block>
      {printing && (
        <PrintJob draft={draft} onDone={() => print(false)}>
          {sheet}
        </PrintJob>
      )}
    </Page>
  );
}
