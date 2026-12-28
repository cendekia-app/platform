import type { Club, ClubMark, ClubMeeting } from "@cendekia/api-client/affairs";
import { m } from "@cendekia/i18n/messages";

import type { ExportTable } from "~/lib/spreadsheet";
import { dayName } from "~/lib/week";

/** "Jumat, 14.00 sampai 15.30". */
export const clubTime = ({
  weekday,
  startsAt,
  endsAt,
}: Pick<Club, "weekday" | "startsAt" | "endsAt">) =>
  m.aff_club_when({
    day: dayName(weekday),
    from: startsAt.replace(":", "."),
    to: endsAt.replace(":", "."),
  });

/** A new meeting starts with every member present, so the coach only changes the exceptions. */
export const marksOf = (club: Club, meeting: ClubMeeting | undefined): ClubMark[] =>
  meeting?.marks ?? club.members.map(({ pupil }) => ({ pupil, state: "present" }));

export const memberTable = ({ members }: Club): ExportTable => ({
  header: [
    m.aff_pupil(),
    m.aff_nis(),
    m.aff_class(),
    m.aff_present(),
    m.aff_excused(),
    m.aff_absent(),
  ],
  rows: members.map(({ pupil, className, present, excused, absent }) => [
    pupil.name,
    pupil.nis,
    className,
    present,
    excused,
    absent,
  ]),
});
