import type { ChildCourse, ChildCourseSession } from "@cendekia/api-client/course";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { CertificateIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";

import { Facts } from "~/components/display/fact-list";
import {
  attendedText,
  certificateKinds,
  creditText,
  isEquivalency,
  meetingModes,
  meetingTime,
  presences,
  programmeKinds,
} from "~/lib/course";
import { shortDay, shortPlainDay } from "~/lib/day-text";

import { childCoursesQuery } from "../hooks/child-api";
import { PartCard, PartNote } from "./part-card";
import { ReaderRow } from "./reader-row";

/** The groups the child learns in: next sessions, attendance, scores and the certificate (0065 FR-014). */
export function ChildCourses({ child }: { child: string }) {
  const query = useQuery(childCoursesQuery(child));
  return (
    <PartCard title={m.cou_title()} icon={<CertificateIcon />} query={query} only>
      {({ items, today }) => (
        <ul className="divide-y divide-border">
          {items.map((course) => (
            <Course key={course.id} course={course} today={today} />
          ))}
        </ul>
      )}
    </PartCard>
  );
}

function standingOf({ certificate, left, ends }: ChildCourse, today: string) {
  if (certificate) return <Badge tone="success">{m.cou_certified()}</Badge>;
  if (left && left <= today) return <Badge>{m.cou_left()}</Badge>;
  return ends && ends < today ? (
    <Badge>{m.cou_ended()}</Badge>
  ) : (
    <Badge tone="info">{m.cou_learning()}</Badge>
  );
}

function Course({ course, today }: { course: ChildCourse; today: string }) {
  const { programmeName, cohortName, kind, certificate, materials, pass, share, progress } = course;
  const coming = course.sessions.filter(({ day, status }) => day >= today && !status);
  const held = course.sessions.filter(({ status }) => status).toReversed();
  const next = coming[0];
  return (
    <ReaderRow
      title={programmeName}
      about={
        next
          ? m.cou_next({ day: shortDay(next.day), time: meetingTime(next) })
          : attendedText(progress)
      }
      subtitle={cohortName}
      badge={standingOf(course, today)}
    >
      <div className="flex flex-col gap-6">
        <Facts
          items={[
            { label: m.cou_kind(), value: programmeKinds[kind]() },
            { label: m.cou_joined(), value: shortPlainDay(course.joined) },
            { label: m.cou_attendance(), value: attendedText(progress) },
            { label: m.cou_share(), value: `${formatNumber(share)}%` },
            ...(progress.creditTenths === undefined
              ? []
              : [{ label: m.cou_credit(), value: creditText(progress.creditTenths) }]),
          ]}
        />
        {certificate && (
          <section>
            <h3 className="font-medium">{m.cou_certificate()}</h3>
            <Facts
              items={[
                { label: m.cou_kind(), value: certificateKinds[certificate.kind]() },
                { label: m.cou_number(), value: certificate.number },
                { label: m.cou_issued(), value: shortPlainDay(certificate.issuedOn) },
              ]}
            />
          </section>
        )}
        <section>
          <h3 className="font-medium">{m.cou_scores()}</h3>
          <PartNote>{m.cou_pass({ pass: formatNumber(pass) })}</PartNote>
          <Facts
            items={materials.map(({ name, score }) => ({
              label: name,
              value: score === undefined ? "–" : formatNumber(score),
            }))}
          />
        </section>
        {isEquivalency(kind) && <PartNote>{m.cou_equivalency()}</PartNote>}
        {coming.length > 0 && <Sessions title={m.cou_coming()} items={coming} />}
        {held.length > 0 && <Sessions title={m.cou_held()} items={held} />}
      </div>
    </ReaderRow>
  );
}

const Sessions = ({ title, items }: { title: string; items: readonly ChildCourseSession[] }) => (
  <section aria-label={title}>
    <h3 className="font-medium">{title}</h3>
    <ul className="divide-y divide-border">
      {items.map((session) => (
        <li key={session.id} className="flex items-start justify-between gap-3 py-2.5 text-sm">
          <span className="min-w-0 wrap-anywhere">
            <span className="block font-medium">{shortDay(session.day)}</span>
            <span className="block text-muted-foreground tabular">{meetingTime(session)}</span>
            <span className="block text-muted-foreground">
              {[meetingModes[session.mode](), session.topic, session.place]
                .filter(Boolean)
                .join(", ")}
            </span>
          </span>
          {session.status && (
            <Badge tone={presences[session.status].tone}>{presences[session.status].name()}</Badge>
          )}
        </li>
      ))}
    </ul>
  </section>
);
