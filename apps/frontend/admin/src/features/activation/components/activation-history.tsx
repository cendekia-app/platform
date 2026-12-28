import { formatDate, formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";

import { supersededIds, type Activation } from "../model/evidence";

function coverage(label: string, points: number, recorded: number, submitted: number) {
  return m.activation_coverage({
    label,
    percent: formatNumber(points / 100),
    recorded: formatNumber(recorded),
    submitted: formatNumber(submitted),
  });
}

const keep = (id: string) => id;

/** Signed records, newest first; only the latest for a school can be corrected. */
export function ActivationHistory({
  history,
  onCorrect,
  nameOf = keep,
}: {
  history: { page: { items: Activation[] } };
  onCorrect: (record: Activation) => void;
  nameOf?: (id: string) => string;
}) {
  const { items } = history.page;
  const previous = supersededIds(items);
  return (
    <ol className="divide-y">
      {items.map((r) => (
        <li key={r.id} className="grid gap-3 px-5 py-4 text-sm">
          <div className="flex flex-wrap items-center justify-between gap-2">
            <span className="grid min-w-0">
              <span className="truncate font-semibold">{nameOf(r.unitId)}</span>
              <time className="text-xs text-muted-foreground tabular" dateTime={r.activatedOn}>
                {formatDate(new Date(r.activatedOn))}
              </time>
            </span>
            {previous.has(r.id) ? (
              <Badge>{m.activation_prior()}</Badge>
            ) : (
              <Button size="sm" onClick={() => onCorrect(r)}>
                {m.activation_correct()}
              </Button>
            )}
          </div>
          <div className="flex flex-wrap gap-x-6 gap-y-1 tabular-nums">
            <span>
              {coverage(
                m.activation_students(),
                r.studentCompleteness,
                r.studentsRecorded,
                r.studentsSubmitted,
              )}
            </span>
            <span>
              {coverage(
                m.activation_groups(),
                r.classGroupCompleteness,
                r.classGroupsRecorded,
                r.classGroupsSubmitted,
              )}
            </span>
          </div>
          <dl className="grid gap-1 text-xs text-muted-foreground">
            <Reference label={m.activation_regional()} id={r.regionalCheckId} />
            <Reference label={m.activation_approval()} id={r.deploymentEvidenceId} />
          </dl>
        </li>
      ))}
    </ol>
  );
}

function Reference({ label, id }: { label: string; id: string }) {
  return (
    <div className="flex flex-wrap gap-x-2">
      <dt>{label}</dt>
      <dd className="font-mono wrap-anywhere">{id}</dd>
    </div>
  );
}
