import {
  DEFAULT_DOC_CONTEXT,
  DEFAULT_LAYOUT,
  documents,
  formatNumber,
  nextSequence,
  stamp,
  type DocContextData,
  type DocRecord,
  type DocStudent,
  type DocumentStore,
  type Values,
} from "./model";
import { templateOf } from "./templates";

/** A short code printed under an electronic signature, from the document's id, for verifying a printout. */
export function verifyCode(id: string): string {
  let h = 2166136261;
  for (const c of id) h = Math.imul(h ^ c.charCodeAt(0), 16777619);
  const hex = (h >>> 0).toString(16).toUpperCase().padStart(8, "0");
  return `CDK-${hex.slice(0, 4)}-${hex.slice(4)}`;
}

export type StartOptions = {
  values?: Values;
  bulk?: string;
  /** A document the module has already issued (a receipt with its number): opens approved, ready to print. */
  number?: string;
  owner?: string;
  data?: DocContextData;
  store?: DocumentStore;
};

export function createDocument(
  templateId: string,
  {
    values = {},
    bulk,
    number,
    owner,
    data = DEFAULT_DOC_CONTEXT,
    store = documents,
  }: StartOptions = {},
): DocRecord {
  const t = templateOf(templateId);
  if (!t) throw new Error(`Unknown template ${templateId}`);
  const merged = { ...t.defaults(data), ...values };
  const actor = owner ?? data.actorName;
  return store.add(
    {
      template: t.id,
      title: t.title(merged, data),
      values: merged,
      layout: DEFAULT_LAYOUT,
      status: number ? "approved" : "draft",
      number,
      bulk,
      owner: actor,
      updated: stamp(),
      versions: [],
    },
    number ? "membuka untuk dicetak" : "membuat draf",
    actor,
  );
}

/** Finds a pupil ID by name and optional class name. */
export const studentIdOf = (students: DocStudent[], name?: string, className?: string): string =>
  students.find((s) => s.name === name && (!className || s.className === className))?.id ?? "";

const withVersion = (d: DocRecord, note: string, who: string) => [
  ...d.versions,
  { n: d.versions.length + 1, at: stamp(), who, note, values: d.values },
];

export function saveVersion(
  id: string,
  note: string,
  who = DEFAULT_DOC_CONTEXT.actorName,
  store: DocumentStore = documents,
) {
  const d = store.get(id);
  if (!d) return;
  store.update(
    id,
    { versions: withVersion(d, note, who), updated: stamp() },
    `menyimpan versi: ${note}`,
    who,
  );
}

export function submitDocument(
  id: string,
  who = DEFAULT_DOC_CONTEXT.actorName,
  store: DocumentStore = documents,
) {
  const d = store.get(id);
  if (!d) return;
  store.update(
    id,
    {
      status: "review",
      reason: undefined,
      versions: withVersion(d, "Diajukan untuk persetujuan", who),
      updated: stamp(),
    },
    "mengajukan persetujuan",
    who,
  );
}

/** Approve (or issue, for templates without approval): the sequence number is issued only here. */
export function approveDocument(
  id: string,
  by = "Kepala sekolah",
  data: DocContextData = DEFAULT_DOC_CONTEXT,
  store: DocumentStore = documents,
) {
  const d = store.get(id);
  const t = d && templateOf(d.template);
  if (!d || !t) return;
  const number =
    d.number ??
    formatNumber(
      t.series.format,
      nextSequence(t.id, t.series.base, store),
      t.series.code,
      data.todayIso,
      data.school.short,
    );
  const issue = !t.approval;
  store.update(
    id,
    {
      status: "approved",
      number,
      approvedBy: issue ? undefined : by,
      reason: undefined,
      versions: withVersion(d, issue ? "Diterbitkan" : `Disetujui ${by}`, by),
      updated: stamp(),
    },
    issue ? "menerbitkan dokumen" : "menyetujui dokumen",
    by,
    "success",
  );
}

export function returnDocument(
  id: string,
  reason: string,
  by = "Kepala sekolah",
  store: DocumentStore = documents,
) {
  store.update(
    id,
    { status: "returned", reason, updated: stamp() },
    `mengembalikan: ${reason}`,
    by,
    "danger",
  );
}

/** A new draft from an approved document, keeping the signed copy untouched. */
export function reviseDocument(
  id: string,
  who = DEFAULT_DOC_CONTEXT.actorName,
  store: DocumentStore = documents,
): DocRecord | undefined {
  const d = store.get(id);
  if (!d) return undefined;
  return store.add(
    {
      template: d.template,
      title: `${d.title} (revisi)`,
      values: d.values,
      layout: d.layout,
      status: "draft",
      bulk: d.bulk,
      owner: who,
      updated: stamp(),
      versions: [],
    },
    `revisi dari ${d.number ?? d.title}`,
    who,
  );
}
