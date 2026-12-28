import type { ReportCard } from "@cendekia/api-client/grading";
import { formatDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardBody, CardHeader } from "@cendekia/ui/components/card";
import { Field } from "@cendekia/ui/components/field";
import { Select } from "@cendekia/ui/components/select";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetDescription,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";
import { ExamIcon, PrinterIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { PaperPreview, PrintJob } from "~/components/documents/paper";
import { useHijri } from "~/hooks/use-hijri";

import { gradingApi } from "../hooks/grading-api";
import { ReportPaper } from "./report-paper";

const semesterOf = ({ content: c }: ReportCard) =>
  m.grd_semester_name({ number: c.semester, year: c.schoolYear });

/** The report cards one pupil was issued. Reading them is audited, so nothing loads until somebody asks. */
export function PupilCards({ unit, student }: { unit: string; student: string }) {
  const [open, setOpen] = useState(false);
  return (
    <Card>
      <CardHeader icon={<ExamIcon />} title={m.nav_report_cards()} />
      <CardBody className="flex flex-col items-start gap-3">
        <p className="text-sm text-muted-foreground">{m.rep_pupil_about()}</p>
        <Button onClick={() => setOpen(true)}>{m.rep_pupil_open()}</Button>
      </CardBody>
      {open && <CardsSheet unit={unit} student={student} onClose={() => setOpen(false)} />}
    </Card>
  );
}

function CardsSheet({
  unit,
  student,
  onClose,
}: {
  unit: string;
  student: string;
  onClose: () => void;
}) {
  const [chosen, choose] = useState<string>();
  const hijriOf = useHijri(unit);
  const [printing, print] = useState(false);
  const query = useQuery({
    queryKey: ["grading", unit, "pupil-cards", student],
    queryFn: () => gradingApi.pupilCards(unit, student),
    gcTime: 0,
    refetchOnWindowFocus: false,
  });
  const cards = query.data ?? [];
  const card = cards.find(({ semesterId }) => semesterId === chosen) ?? cards[0];
  return (
    <Sheet open onOpenChange={(next) => !next && onClose()}>
      <SheetContent width="lg">
        <SheetHeader>
          <SheetTitle>{m.nav_report_cards()}</SheetTitle>
          <SheetDescription>
            {card &&
              [
                card.content.name,
                card.issuedOn &&
                  m.rep_revision({
                    revision: card.revision,
                    date: formatDate(new Date(card.issuedOn)),
                  }),
              ]
                .filter(Boolean)
                .join(" · ")}
          </SheetDescription>
        </SheetHeader>
        <SheetBody>
          <ListState
            query={query}
            explain={errorMessage}
            empty={
              query.data && !card ? (
                <p className="text-sm text-muted-foreground">{m.rep_pupil_none()}</p>
              ) : undefined
            }
          >
            {(rows) =>
              card && (
                <div className="flex flex-col gap-4">
                  {rows.length > 1 && (
                    <Field label={m.grd_semester()}>
                      <Select
                        value={card.semesterId}
                        onValueChange={choose}
                        options={rows.map((row) => ({
                          value: row.semesterId,
                          label: semesterOf(row),
                        }))}
                      />
                    </Field>
                  )}
                  <div className="rounded-lg bg-muted p-3">
                    <PaperPreview draft={false}>
                      <ReportPaper card={card} hijriOf={hijriOf} />
                    </PaperPreview>
                  </div>
                </div>
              )
            }
          </ListState>
        </SheetBody>
        {card && (
          <SheetFooter>
            <Button variant="primary" onClick={() => print(true)}>
              <PrinterIcon aria-hidden />
              {m.rep_print_one()}
            </Button>
          </SheetFooter>
        )}
      </SheetContent>
      {printing && card && (
        <PrintJob draft={false} onDone={() => print(false)}>
          <ReportPaper card={card} hijriOf={hijriOf} />
        </PrintJob>
      )}
    </Sheet>
  );
}
