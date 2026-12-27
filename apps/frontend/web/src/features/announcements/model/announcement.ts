import type { Announcement, AnnouncementAudience } from "@cendekia/api-client/communication";
import { m } from "@cendekia/i18n/messages";

export type Can = { write: boolean; everyone: boolean };

type Addressed = Pick<Announcement, "audience" | "classGroupName">;

export const audienceName = ({ audience, classGroupName }: Addressed) =>
  audience === "class"
    ? m.ann_for_class({ name: classGroupName ?? "" })
    : { staff: m.ann_for_staff, school: m.ann_for_school }[audience]();

/** Who opens it in Cendekia. Families read the text in their class group. */
export const readersOf = ({ audience, classGroupName }: Addressed) =>
  audience === "class"
    ? m.ann_readers_class({ name: classGroupName ?? "" })
    : { staff: m.ann_readers_staff, school: m.ann_readers_school }[audience]();

export const audienceHints: Record<AnnouncementAudience, () => string> = {
  school: m.ann_school_hint,
  staff: m.ann_staff_hint,
  class: m.ann_class_hint,
};

/** The text as a class group gets it. WhatsApp shows words between asterisks in bold. */
export const shareText = ({ title, body }: Pick<Announcement, "title" | "body">, school: string) =>
  [`*${title.replaceAll("*", "")}*`, body, school].filter(Boolean).join("\n\n");
