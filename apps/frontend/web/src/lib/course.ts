import type {
  ChildCourseKind,
  CourseCertificate,
  CourseLoad,
  CourseMarkStatus,
  CourseProgress,
  CourseSessionMode,
} from "@cendekia/api-client/course";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import type { BadgeTone } from "@cendekia/ui/components/badge";

export const programmeKinds: Record<ChildCourseKind, () => string> = {
  skill: m.cou_kind_skill,
  tutoring: m.cou_kind_tutoring,
  life_skill: m.cou_kind_life_skill,
  paket_a: m.cou_kind_paket_a,
  paket_b: m.cou_kind_paket_b,
  paket_c: m.cou_kind_paket_c,
};

/** Paket A, B and C end with the ministry's equivalency test, so they have credits and no certificate here. */
export const isEquivalency = (kind: ChildCourseKind) => kind.startsWith("paket_");

export const meetingModes: Record<CourseSessionMode, () => string> = {
  face_to_face: m.cou_mode_face_to_face,
  tutorial: m.cou_mode_tutorial,
  independent: m.cou_mode_independent,
};

export const presences: Record<CourseMarkStatus, { name: () => string; tone: BadgeTone }> = {
  present: { name: m.cou_present, tone: "success" },
  excused: { name: m.cou_excused, tone: "info" },
  absent: { name: m.cou_absent, tone: "danger" },
};

export const certificateKinds: Record<CourseCertificate["kind"], () => string> = {
  competency: m.cou_certificate_competency,
  completion: m.cou_certificate_completion,
};

/** "08.00–09.30". */
export function meetingTime({ begins, minutes }: { begins: string; minutes: number }) {
  const [hour = 0, minute = 0] = begins.split(":").map(Number);
  const end = hour * 60 + minute + minutes;
  const two = (value: number) => String(value).padStart(2, "0");
  return `${begins.replace(":", ".")}–${two(Math.floor(end / 60) % 24)}.${two(end % 60)}`;
}

export const attendedText = ({ attended, held }: CourseProgress) =>
  held === 0
    ? m.cou_no_session_yet()
    : m.cou_attended_of({ attended: formatNumber(attended), held: formatNumber(held) });

/** "0,5 dari 115 SKK (18 jam pelajaran)": the hours come along, because one credit takes a year of weekly lessons. */
export function loadText({ creditTenths, hourTenths, credits }: CourseLoad) {
  const done = { credits: formatNumber(creditTenths / 10), hours: formatNumber(hourTenths / 10) };
  return credits === undefined
    ? m.cou_credits(done)
    : m.cou_credits_of({ ...done, all: formatNumber(credits) });
}
