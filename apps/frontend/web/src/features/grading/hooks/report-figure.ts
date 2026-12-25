import { m } from "@cendekia/i18n/messages";

import { readSemesters } from "~/hooks/use-semester";

import { gradingApi } from "./grading-api";

/** How many classes have their report cards out this semester. Null between semesters and before classes have subjects. */
export async function reportFigure(unit: string) {
  const { current } = await readSemesters(unit);
  const classes = current ? await gradingApi.reports(unit, current) : [];
  if (classes.length === 0) return null;
  const at = (wanted: string) => classes.filter(({ status }) => status === wanted).length;
  const out = at("published");
  return {
    value: out,
    of: m.dashboard_of_rombels({ count: classes.length }),
    facts: [
      { label: m.rep_state_draft(), value: at("draft") },
      { label: m.dashboard_to_check(), value: at("submitted") },
    ],
  };
}
