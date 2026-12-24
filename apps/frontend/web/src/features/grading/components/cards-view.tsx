import type { ReportCard } from "@cendekia/api-client/grading";
import { formatDate, formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Notice } from "@cendekia/ui/components/notice";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Select } from "@cendekia/ui/components/select";
import { CaretLeftIcon, CaretRightIcon, PrinterIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage } from "~/api/errors";
import type { Semester } from "~/api/semesters";
import { ExportMenu } from "~/components/data-transfer/export-menu";
import { ListState } from "~/components/directory/directory-card";
import { PaperPreview, PrintJob } from "~/components/documents/paper";
import { BackTitle } from "~/components/page/back-title";
import { useHijri } from "~/hooks/use-hijri";

import { gradingApi, keys } from "../hooks/grading-api";
import { cardTable } from "../model/report";
import { ReportPaper } from "./report-paper";

/** The report cards of a class as they print, one pupil at a time. */
export function CardsView({
  unit,
  semester,
  classGroup,
  pupil,
  onPupil,
  onBack,
}: {
  unit: string;
  semester: Semester;
  classGroup: string;
  pupil: string;
  onPupil: (id: string) => void;
  onBack: () => void;
}) {
  const query = useQuery({
    queryKey: keys.cards(unit, semester.id, classGroup),
    queryFn: () => gradingApi.cards(unit, semester.id, classGroup),
    gcTime: 0,
    refetchOnWindowFocus: false,
  });
  const hijriOf = useHijri(unit);
  const [printing, print] = useState<readonly ReportCard[]>();
  const cards = query.data ?? [];
  const index = Math.max(
    0,
    cards.findIndex(({ studentId }) => studentId === pupil),
  );
  const card = cards[index];
  const name = card?.content.className ?? "";
  const go = (to: number) => {
    const next = cards[to];
    if (next) onPupil(next.studentId);
  };
  return (
    <Page className="wrap-anywhere">
      <PageHeader
        title={
          <BackTitle back={m.rep_cards_back({ name })} onBack={onBack}>
            {card ? m.rep_cards_title({ name }) : m.nav_report_cards()}
          </BackTitle>
        }
        meta={card ? [semester.name] : undefined}
        actions={
          card && (
            <>
              <ExportMenu subject={m.rep_export({ name })} table={() => cardTable(cards)} />
              <Button onClick={() => print(cards)}>
                {m.rep_print_all({ count: formatNumber(cards.length) })}
              </Button>
              <Button variant="primary" onClick={() => print([card])}>
                <PrinterIcon aria-hidden />
                {m.rep_print_one()}
              </Button>
            </>
          )
        }
      />
      {card?.revision === 0 && <Notice title={m.rep_draft_note()} />}
      <Block>
        <Card>
          <ListState
            query={query}
            explain={errorMessage}
            empty={query.data && !card ? <EmptyState title={m.grd_no_pupils()} /> : undefined}
          >
            {() =>
              card && (
                <>
                  <div className="flex flex-wrap items-center gap-2 border-b px-4 py-3">
                    <Button
                      size="icon"
                      aria-label={m.rep_previous()}
                      disabled={index === 0}
                      onClick={() => go(index - 1)}
                    >
                      <CaretLeftIcon aria-hidden />
                    </Button>
                    <Select
                      aria-label={m.rep_card_pupil()}
                      className="min-w-0 flex-1 sm:max-w-72"
                      value={card.studentId}
                      onValueChange={onPupil}
                      options={cards.map(({ studentId, content }) => ({
                        value: studentId,
                        label: content.name,
                      }))}
                    />
                    <Button
                      size="icon"
                      aria-label={m.rep_next()}
                      disabled={index === cards.length - 1}
                      onClick={() => go(index + 1)}
                    >
                      <CaretRightIcon aria-hidden />
                    </Button>
                    <span className="text-sm text-muted-foreground max-sm:basis-full sm:ml-auto">
                      {card.revision > 0 && card.issuedOn
                        ? m.rep_revision({
                            revision: card.revision,
                            date: formatDate(new Date(card.issuedOn)),
                          })
                        : m.rep_draft()}
                    </span>
                  </div>
                  <div className="bg-muted p-3 sm:p-6">
                    <PaperPreview draft={card.revision === 0}>
                      <ReportPaper card={card} hijriOf={hijriOf} />
                    </PaperPreview>
                  </div>
                </>
              )
            }
          </ListState>
        </Card>
      </Block>
      {printing && (
        <PrintJob
          draft={printing.some(({ revision }) => revision === 0)}
          onDone={() => print(undefined)}
        >
          {printing.map((one) => (
            <ReportPaper key={one.studentId} card={one} hijriOf={hijriOf} />
          ))}
        </PrintJob>
      )}
    </Page>
  );
}
