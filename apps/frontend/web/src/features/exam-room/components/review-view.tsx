import type { StudentExamQuestion } from "@cendekia/api-client/exam";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Card, CardBody } from "@cendekia/ui/components/card";

import { NumberGrid, NumberLegend } from "./number-grid";

/** The last look before handing in: what is open, what is in doubt, and a way back to each question. */
export function ReviewView({
  questions,
  open,
  unsure,
  onPick,
}: {
  questions: readonly StudentExamQuestion[];
  open: readonly number[];
  unsure: readonly string[];
  onPick: (index: number) => void;
}) {
  return (
    <section
      aria-labelledby="exam-review"
      className="min-h-0 flex-1 px-4 py-6 lg:overflow-y-auto lg:px-6"
    >
      <div className="mx-auto flex w-full max-w-3xl flex-col gap-4">
        <div>
          <h2 id="exam-review" className="text-xl font-semibold">
            {m.exr_review()}
          </h2>
          <p className="text-sm text-muted-foreground">
            {open.length
              ? m.exr_review_open({ count: formatNumber(open.length) })
              : m.exr_review_full()}
          </p>
        </div>
        <Card>
          <CardBody className="grid gap-6 pt-5 sm:grid-cols-[1fr_12rem]">
            <NumberGrid {...{ questions, open, unsure, onPick }} />
            <NumberLegend total={questions.length} open={open.length} unsure={unsure.length} />
          </CardBody>
        </Card>
      </div>
    </section>
  );
}
