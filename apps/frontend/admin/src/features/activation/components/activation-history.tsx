import { formatDate, formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader, CardBody } from "@cendekia/ui/components/card";
import { useMemo } from "react";

import type { useActivationHistory } from "../hooks/use-activations";
import { supersededIds, type Activation } from "../model/evidence";

function coverage(label: string, points: number, recorded: number, submitted: number) {
  return m.activation_coverage({
    label,
    percent: formatNumber(points / 100),
    recorded: formatNumber(recorded),
    submitted: formatNumber(submitted),
  });
}

interface Props {
  history: ReturnType<typeof useActivationHistory>;
  onCorrect: (record: Activation) => void;
  saving: boolean;
}

export function ActivationHistory({ history, onCorrect, saving }: Props) {
  const { page, busy, failure, load } = history;
  const previous = supersededIds(page.items);
  const refresh = useMemo(
    () => (
      <Button variant="secondary" size="sm" disabled={busy || saving} onClick={() => load()}>
        {failure ? m.activation_retry() : m.activation_refresh()}
      </Button>
    ),
    [busy, saving, failure, load],
  );
  return (
    <Card>
      <CardHeader title={m.activation_history()} actions={refresh} />
      <CardBody>
        {failure && (
          <p role="alert" className="text-sm text-destructive-ink">
            {failure}
          </p>
        )}
        {!failure && !busy && !page.items.length && (
          <p className="text-sm text-muted-foreground">{m.activation_empty()}</p>
        )}
        <ol className="divide-y">
          {page.items.map((r) => (
            <li key={r.id} className="grid gap-2 py-4 text-sm first:pt-0">
              <div className="flex flex-wrap items-center justify-between gap-2">
                <time className="font-semibold" dateTime={r.activatedOn}>
                  {formatDate(new Date(r.activatedOn))}
                </time>
                {previous.has(r.id) ? (
                  <span className="text-muted-foreground">{m.activation_prior()}</span>
                ) : (
                  <Button
                    disabled={saving || busy}
                    size="sm"
                    variant="secondary"
                    onClick={() => onCorrect(r)}
                  >
                    {m.activation_correct()}
                  </Button>
                )}
              </div>
              <p className="break-all text-muted-foreground">{r.unitId}</p>
              <div className="grid gap-1 tabular-nums">
                <p>
                  {coverage(
                    m.activation_students(),
                    r.studentCompleteness,
                    r.studentsRecorded,
                    r.studentsSubmitted,
                  )}
                </p>
                <p>
                  {coverage(
                    m.activation_groups(),
                    r.classGroupCompleteness,
                    r.classGroupsRecorded,
                    r.classGroupsSubmitted,
                  )}
                </p>
              </div>
              <p className="wrap-anywhere text-muted-foreground">
                {m.activation_regional()} · {r.regionalCheckId}
              </p>
              <p className="wrap-anywhere text-muted-foreground">
                {m.activation_approval()} · {r.deploymentEvidenceId}
              </p>
            </li>
          ))}
        </ol>
        {busy && <output className="text-sm">{m.activation_loading()}</output>}
        {page.nextCursor && (
          <Button
            variant="secondary"
            disabled={busy || saving}
            onClick={() => load(page.nextCursor)}
          >
            {m.activation_more()}
          </Button>
        )}
      </CardBody>
    </Card>
  );
}
