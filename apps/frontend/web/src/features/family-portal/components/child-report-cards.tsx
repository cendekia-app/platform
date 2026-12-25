import type { CardContent, CardSubject, ReportCard } from "@cendekia/api-client/grading";
import { formatDate, formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { getLocale } from "@cendekia/i18n/runtime";
import { ExamIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import type { ReactNode } from "react";

import { mannerRows, standing } from "~/lib/diniyah";
import { scales } from "~/lib/grade-scales";

import { childReportCardsQuery } from "../hooks/child-api";
import { PartCard, PartNote } from "./part-card";
import { ReaderRow } from "./reader-row";

/** A corrected card says so, because the family may hold the earlier one on paper. */
function issued({ issuedOn, revision, content }: ReportCard) {
  const date = issuedOn ? formatDate(new Date(issuedOn)) : "";
  return revision > 1
    ? m.child_card_revised({ name: content.className, date, revision })
    : m.child_card_issued({ name: content.className, date });
}

export function ChildReportCards({ child }: { child: string }) {
  const query = useQuery(childReportCardsQuery(child));
  return (
    <PartCard title={m.nav_report_cards()} icon={<ExamIcon />} query={query}>
      {({ items }) =>
        items.length === 0 ? (
          <PartNote>{m.child_card_none()}</PartNote>
        ) : (
          <ul className="divide-y divide-border">
            {items.map((card) => (
              <ReaderRow
                key={card.semesterId}
                title={m.grd_semester_name({
                  number: card.content.semester,
                  year: card.content.schoolYear,
                })}
                about={issued(card)}
              >
                <CardText content={card.content} />
              </ReaderRow>
            ))}
          </ul>
        )
      }
    </PartCard>
  );
}

/** What a family reads of a subject: in English where the school wrote English, else as the school wrote it. */
const read = ({ name, nameEnglish, description, descriptionEnglish }: CardSubject) =>
  getLocale() === "en" && nameEnglish
    ? { title: nameEnglish, text: descriptionEnglish ?? description }
    : { title: name, text: description };

/** The report card as text for a narrow screen. The printed sheet comes from the school. */
function CardText({ content: c }: { content: CardContent }) {
  const manners = mannerRows(c);
  const growth: [string, string][] = [];
  if (c.height !== undefined)
    growth.push([m.rcd_height(), m.rcd_cm({ value: formatNumber(c.height) })]);
  if (c.weight !== undefined)
    growth.push([m.rcd_weight(), m.rcd_kg({ value: formatNumber(c.weight) })]);
  return (
    <div className="flex flex-col gap-6">
      <ul className="divide-y divide-border">
        {c.subjects.map((subject) => (
          <li key={subject.name} className="py-3 first:pt-0">
            <div className="flex items-baseline justify-between gap-3">
              <h3 className="min-w-0 font-medium wrap-anywhere">
                {read(subject).title}
                {subject.nameArabic && (
                  <span lang="ar" dir="rtl" className="ml-2 inline-block font-normal">
                    {subject.nameArabic}
                  </span>
                )}
              </h3>
              {subject.score !== undefined && (
                <span className="text-lg font-semibold tabular">{formatNumber(subject.score)}</span>
              )}
            </div>
            {subject.grade && subject.scale && (
              <p className="text-sm">
                {m.rcd_grade_of({ grade: subject.grade, scale: scales[subject.scale].name })}
              </p>
            )}
            {standing(subject) && <p className="text-sm">{standing(subject)}</p>}
            <Text>{read(subject).text}</Text>
          </li>
        ))}
      </ul>
      {c.cocurricular && (
        <Section title={m.rcd_cocurricular()}>
          <Text>{c.cocurricular}</Text>
        </Section>
      )}
      {c.activities.length > 0 && (
        <Section title={m.rcd_activities()}>
          <Pairs rows={c.activities.map(({ name, remark }) => [name, remark])} />
        </Section>
      )}
      {manners.length > 0 && (
        <Section title={m.mdt_manners()}>
          <Pairs rows={manners} />
        </Section>
      )}
      <Section title={m.rcd_absence()}>
        <Pairs
          rows={[
            [m.rcd_sick(), m.rcd_days({ count: c.sick })],
            [m.rcd_excused(), m.rcd_days({ count: c.excused })],
            [m.rcd_unexcused(), m.rcd_days({ count: c.unexcused })],
          ]}
        />
      </Section>
      {growth.length > 0 && (
        <Section title={m.rcd_growth()}>
          <Pairs rows={growth} />
        </Section>
      )}
      {c.note && (
        <Section title={m.rcd_note()}>
          <Text>{c.note}</Text>
        </Section>
      )}
    </div>
  );
}

const Text = ({ children }: { children: string }) => (
  <p className="text-sm wrap-anywhere whitespace-pre-line text-muted-foreground">{children}</p>
);

const Section = ({ title, children }: { title: string; children: ReactNode }) => (
  <section className="flex flex-col gap-1.5">
    <h3 className="font-semibold">{title}</h3>
    {children}
  </section>
);

const Pairs = ({ rows }: { rows: [string, string][] }) => (
  <dl className="flex flex-col gap-1.5 text-sm">
    {rows.map(([label, value]) => (
      <div key={label} className="flex justify-between gap-4">
        <dt className="text-muted-foreground">{label}</dt>
        <dd className="text-right wrap-anywhere">{value}</dd>
      </div>
    ))}
  </dl>
);
