import type {
  CompetencyMarkOutcome,
  CompetencyResultForm,
  CompetencySitter,
} from "@cendekia/api-client/vocational";
import { m } from "@cendekia/i18n/messages";

/** The result of one pupil as it stands on the page; the score is text while it is typed. */
export type Draft = { outcome?: CompetencyMarkOutcome; score: string; certificate: string };
export type Drafts = Readonly<Record<string, Draft>>;

export const draftOf = ({ result }: CompetencySitter): Draft => ({
  outcome: result?.outcome,
  score: result?.score === undefined ? "" : String(result.score),
  certificate: result?.certificate ?? "",
});

const same = (one: Draft, other: Draft) =>
  one.outcome === other.outcome &&
  one.score === other.score &&
  one.certificate === other.certificate;

export const changesIn = (sitters: readonly CompetencySitter[], drafts: Drafts) =>
  sitters.filter((sitter) => {
    const draft = drafts[sitter.studentId];
    return draft && !same(draft, draftOf(sitter));
  }).length;

/** The next draft after a choice: what the new outcome cannot have goes away. */
export const withOutcome = (draft: Draft, outcome: CompetencyMarkOutcome | undefined): Draft => ({
  outcome,
  score: outcome === "absent" ? "" : draft.score,
  certificate: outcome === "competent" ? draft.certificate : "",
});

/** The lowest score of a competent pupil (0066 BR-004). The server decides again. */
const competentFrom = 80;

function wrong({ outcome, score }: Draft): string | undefined {
  if (!score) return undefined;
  if (!/^(\d{1,2}|100)$/.test(score)) return m.thf_exam_mark_invalid();
  if (outcome === "competent" && Number(score) < competentFrom) return m.voc_score_too_low();
  if (outcome === "not_yet" && Number(score) >= competentFrom) return m.voc_score_too_high();
  return undefined;
}

/** Everybody's result, or what must be corrected first. */
export function resultsOf(
  sitters: readonly CompetencySitter[],
  drafts: Drafts,
): { items: CompetencyResultForm[]; invalid?: string } {
  const items: CompetencyResultForm[] = [];
  for (const sitter of sitters) {
    const draft = drafts[sitter.studentId] ?? draftOf(sitter);
    const { outcome, score, certificate } = draft;
    if (!outcome) return { items, invalid: m.voc_results_all() };
    const problem = wrong(draft);
    if (problem) return { items, invalid: `${sitter.name}: ${problem}` };
    items.push({
      studentId: sitter.studentId,
      outcome,
      certificate: certificate.trim(),
      ...(score && { score: Number(score) }),
    });
  }
  return { items };
}
