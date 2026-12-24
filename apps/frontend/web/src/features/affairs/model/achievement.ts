import type { Achievement } from "@cendekia/api-client/affairs";
import { formatDate, formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";

import type { ExportTable } from "~/lib/spreadsheet";

export const levels: Record<Achievement["level"], () => string> = {
  school: m.aff_level_school,
  subdistrict: m.aff_level_subdistrict,
  district: m.aff_level_district,
  province: m.aff_level_province,
  national: m.aff_level_national,
  international: m.aff_level_international,
};

export const fields: Record<Achievement["field"], () => string> = {
  academic: m.aff_field_academic,
  sport: m.aff_field_sport,
  art: m.aff_field_art,
  religion: m.aff_field_religion,
  other: m.aff_field_other,
};

/** "Aisyah Rahmawati dan 3 murid lain". */
export function achievers({ pupils: [first, ...others] }: Achievement) {
  const name = first?.pupil.name || m.aff_gone();
  return others.length ? m.aff_ach_others({ name, count: formatNumber(others.length) }) : name;
}

/** A row for every pupil, so a school can sort and count by pupil. */
export const achievementTable = (items: readonly Achievement[]): ExportTable => ({
  header: [
    m.aff_date(),
    m.aff_ach_title(),
    m.aff_ach_organiser(),
    m.aff_ach_level(),
    m.aff_ach_field(),
    m.aff_pupil(),
    m.aff_class(),
  ],
  rows: items.flatMap(({ achievedOn, title, organiser, level, field, pupils }) =>
    pupils.map(({ pupil, className }) => [
      formatDate(new Date(achievedOn)),
      title,
      organiser,
      levels[level](),
      fields[field](),
      pupil.name,
      className,
    ]),
  ),
});
