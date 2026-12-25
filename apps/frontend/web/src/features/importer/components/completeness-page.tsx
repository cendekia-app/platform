import type { CompletenessReport } from "@cendekia/api-client/importer";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader, CardBody } from "@cendekia/ui/components/card";
import { Page, PageHeader, Block } from "@cendekia/ui/components/page";
import { Progress } from "@cendekia/ui/components/progress";
import { Skeleton } from "@cendekia/ui/components/skeleton";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { NotFoundScreen } from "~/components/states/not-found-screen";
import { PageMessage } from "~/components/states/page-message";
import { percentage } from "~/lib/import-report";
import { useRepositories } from "~/providers/repositories";

const labels = {
  students: m.imp_students,
  guardians: m.imp_guardians,
  staff: m.imp_staff,
  class_groups: m.imp_class_groups,
};
const reasons: Record<string, () => string> = {
  "invalid-date": m.imp_invalid_date,
  "reference-not-found": m.imp_missing,
  "duplicate-in-file": m.imp_duplicate,
};
export function CompletenessPage({
  unit,
  enabled,
  can,
  foundation,
  units,
}: {
  unit: string | null;
  enabled: boolean;
  can: boolean;
  foundation?: string;
  units: readonly { id: string; name: string }[];
}) {
  const { importer } = useRepositories();
  const [across, setAcross] = useState(false);
  const all = !!foundation && across;
  const open = !!unit && enabled && can;
  const q = useQuery({
    queryKey: ["completeness", unit, foundation, all],
    queryFn: () => importer.completeness(all ? null : unit, foundation ?? ""),
    enabled: open,
  });
  if (!open) return <NotFoundScreen />;
  return (
    <Page>
      <PageHeader title={m.imp_ready()} />
      {foundation && (
        <Block>
          <Button aria-pressed={all} onClick={() => setAcross(!across)}>
            {m.shell_all_units()}
          </Button>
          {all && q.data && (
            <output>
              {m.imp_target()} · {percentage(q.data.studentAndClassPercentTenths)}
            </output>
          )}
        </Block>
      )}
      {q.isPending ? (
        <Block>
          <Skeleton className="h-40 w-full" />
        </Block>
      ) : q.isError ? (
        <PageMessage
          alert
          description={<Button onClick={() => void q.refetch()}>{m.imp_retry()}</Button>}
        >
          {m.imp_failed()}
        </PageMessage>
      ) : q.data.units.length === 0 ? (
        <PageMessage>{m.imp_empty()}</PageMessage>
      ) : (
        q.data.units.map((report) => (
          <Report
            key={report.unitId}
            report={report}
            title={all ? units.find((u) => u.id === report.unitId)?.name : undefined}
          />
        ))
      )}
    </Page>
  );
}
function Report({ report: r, title }: { report: CompletenessReport; title?: string }) {
  const f = r.fields;
  const rows = [
    [m.imp_nisn(), f.withNisn, f.activeStudents],
    [m.imp_placed(), f.placedThisSemester, f.activeStudents],
    [m.imp_linked(), f.withGuardian, f.activeStudents],
    [m.imp_primary(), f.withPrimaryGuardian, f.activeStudents],
    [m.imp_contact(), f.guardiansWithContact, f.guardians],
    [m.imp_teacher(), f.classGroupsWithHomeroom, f.classGroups],
  ] as const;
  return (
    <Block className="grid items-start gap-3 lg:grid-cols-12">
      <Card className="lg:col-span-7">
        <CardHeader
          title={title ?? m.imp_target()}
          description={title ? m.imp_target() : undefined}
          actions={
            <strong className="tabular-nums">{percentage(r.studentAndClassPercentTenths)}</strong>
          }
        />
        <CardBody>
          <div className="grid gap-5">
            {r.kinds.every((k) => !k.submitted) ? (
              <p>{m.imp_empty()}</p>
            ) : (
              r.kinds.map((k) => (
                <div className="grid gap-2 text-sm" key={k.kind}>
                  <div className="flex justify-between gap-2">
                    <strong>{labels[k.kind]()}</strong>
                    <span className="tabular-nums">{percentage(k.percentTenths)}</span>
                  </div>
                  <div className="relative">
                    <Progress aria-label={labels[k.kind]()} max={1000} value={k.percentTenths} />
                    <span
                      aria-hidden
                      className="absolute inset-y-0 right-1/20 w-px bg-foreground"
                    />
                  </div>
                  <span className="text-muted-foreground">
                    {m.imp_saved({ n: k.recorded, total: k.submitted })}
                  </span>
                  {k.excludedByReason.map((e) => (
                    <div className="flex flex-wrap justify-between gap-1" key={e.code}>
                      <span>{(reasons[e.code] ?? m.imp_other)()}</span>
                      <span>{m.imp_excluded({ n: e.count })}</span>
                    </div>
                  ))}
                </div>
              ))
            )}
          </div>
        </CardBody>
      </Card>
      <Card className="lg:col-span-5">
        <CardHeader title={m.imp_fields()} />
        <CardBody>
          <dl className="divide-y">
            {rows.map(([label, n, total]) => (
              <div key={label} className="flex items-baseline justify-between gap-3 py-3 text-sm">
                <dt>{label}</dt>
                <dd className="shrink-0 font-semibold tabular-nums">
                  {n} / {total}
                </dd>
              </div>
            ))}
          </dl>
        </CardBody>
      </Card>
    </Block>
  );
}
