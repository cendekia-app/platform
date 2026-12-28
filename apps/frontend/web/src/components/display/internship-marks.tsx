import type { InternshipAssessment, InternshipEntry } from "@cendekia/api-client/vocational";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";

import { shortPlainDay } from "~/lib/day-text";
import { daysOffText } from "~/lib/vocational";

import { Facts } from "./fact-list";

/** What the mentor judged goal by goal, the days missed, and who signed it (0066 FR-009). */
export const InternshipMarks = ({
  assessment: { goals, absent, mentor, on, certificate, note },
  journal,
}: {
  assessment: InternshipAssessment;
  journal: readonly InternshipEntry[];
}) => (
  <>
    <ul className="divide-y divide-border border-b text-sm">
      {goals.map(({ text, score, description }) => (
        <li key={text} className="flex items-baseline justify-between gap-4 py-2.5">
          <span className="flex min-w-0 flex-col gap-1">
            {text}
            {description && (
              <span className="whitespace-pre-line text-muted-foreground">{description}</span>
            )}
          </span>
          <span className="shrink-0 font-medium tabular">{formatNumber(score)}</span>
        </li>
      ))}
    </ul>
    <Facts
      items={[
        { label: m.pkl_days_off(), value: daysOffText(journal, absent) },
        { label: m.pkl_assessor(), value: mentor },
        { label: m.pkl_assessed_on(), value: shortPlainDay(on) },
        { label: m.pkl_certificate(), value: certificate },
        { label: m.pkl_note(), value: note },
      ].filter(({ value }) => value !== "")}
    />
  </>
);
