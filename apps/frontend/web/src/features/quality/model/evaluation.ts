import type { Evaluation, EvaluationTopic, Improvement } from "@cendekia/api-client/quality";
import { formatDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import type { BadgeTone } from "@cendekia/ui/components/badge";

import type { ExportTable } from "~/lib/spreadsheet";

export const levels = [1, 2, 3, 4] as const;
const levelNames = [
  m.evl_level_0,
  m.evl_level_1,
  m.evl_level_2,
  m.evl_level_3,
  m.evl_level_4,
] as const;
const levelTones: readonly BadgeTone[] = ["neutral", "danger", "warning", "info", "success"];

export const levelName = (level: number) => (levelNames[level] ?? m.evl_level_0)();
export const levelTone = (level: number) => levelTones[level] ?? "neutral";

/** The items under the part of the school they judge, in the order of the decree. */
export function byComponent(items: readonly EvaluationTopic[]) {
  return [...Map.groupBy(items, ({ component }) => component)].map(([component, topics]) => ({
    component,
    topics,
  }));
}

export const judged = (items: readonly EvaluationTopic[]) =>
  items.filter(({ level }) => level > 0).length;

/** Where to go on: the first item without a level. */
export const nextOpen = (items: readonly EvaluationTopic[]) =>
  items.find(({ level }) => level === 0)?.number;

/** A school writes about last year, this year and the next. The server keeps the rule. */
export const writable = (year: number, today: string) =>
  Math.abs(year - Number(today.slice(0, 4))) <= 1;

export function evaluationYears(today: string, known: readonly number[]) {
  const now = Number(today.slice(0, 4));
  return [...new Set([now, now - 1, ...known])].toSorted((a, b) => b - a);
}

const day = (iso: string) => formatDate(new Date(iso), { month: "short" });

/** Where an improvement stands, and who sees to it until when. */
export function improvementState(one: Improvement, today: string) {
  const by = m.fix_due_by({ lead: one.lead, date: day(one.dueOn) });
  if (one.cancelled) return { tone: "neutral", text: m.fix_cancelled(), by } as const;
  if (one.doneOn)
    return {
      tone: "success",
      text: m.fix_done(),
      by: m.fix_done_at({ lead: one.lead, date: day(one.doneOn) }),
    } as const;
  if (one.dueOn < today) return { tone: "warning", text: m.fix_late(), by } as const;
  return { tone: "info", text: m.fix_open(), by } as const;
}

/** One row per improvement, and one for an item without any. */
export const evaluationTable = (e: Evaluation, today: string): ExportTable => ({
  header: [
    m.evl_component(),
    m.evl_text(),
    m.evl_level(),
    m.evl_evidence(),
    m.fix_title(),
    m.fix_lead(),
    m.fix_due(),
    m.fix_state(),
  ],
  rows: e.items.flatMap((item) => {
    const start = [
      item.component,
      `${item.number}. ${item.text}`,
      levelName(item.level),
      item.evidence,
    ];
    const own = e.improvements.filter(({ item: number }) => number === item.number);
    if (own.length === 0) return [[...start, "", "", "", ""]];
    return own.map((one) =>
      start.concat(one.plan, one.lead, one.dueOn, improvementState(one, today).text),
    );
  }),
});
