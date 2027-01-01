import type { CompletenessReport } from "@cendekia/api-client/importer";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader, CardBody } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Page, PageHeader, Block } from "@cendekia/ui/components/page";
import { Progress } from "@cendekia/ui/components/progress";
import { Segmented } from "@cendekia/ui/components/segmented";
import { useQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { useState } from "react";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { NotFoundScreen } from "~/components/states/not-found-screen";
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
  canImport,
  foundation,
  units,
}: {
  unit: string | null;
  enabled: boolean;
  can: boolean;
  canImport: boolean;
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
    gcTime: 0,
  });
  if (!open) return <NotFoundScreen />;
  return (
    <Page>
      <PageHeader title={m.imp_ready()} />
      {foundation && (
        <Block className="flex flex-wrap items-center justify-between gap-3">
          <Segmented
            label={m.imp_reach()}
            value={all ? "all" : "one"}
            onChange={(next) => setAcross(next === "all")}
            options={[
              { value: "one", label: m.imp_one_unit() },
              { value: "all", label: m.shell_all_units() },
            ]}
          />
          {all && q.data && (
            <output className="text-sm tabular">
              {m.imp_across({ percent: percentage(q.data.studentAndClassPercentTenths) })}
            </output>
          )}
        </Block>
      )}
      {!q.data?.units.length ? (
        <Block>
          <Card>
            <ListState query={q} explain={errorMessage}>
              {() => <EmptyState title={m.imp_no_data()} description={m.imp_no_data_hint()} />}
            </ListState>
          </Card>
        </Block>
      ) : (
        q.data.units.map((report) => (
          <Report
            key={report.unitId}
            report={report}
            canImport={canImport && !all && report.unitId === unit}
            title={all ? units.find((u) => u.id === report.unitId)?.name : undefined}
          />
        ))
      )}
    </Page>
  );
}
function Report({
  report: r,
  title,
  canImport,
}: {
  report: CompletenessReport;
  title?: string;
  canImport: boolean;
}) {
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
              <EmptyState title={m.imp_no_data()} description={m.imp_no_data_hint()} />
            ) : (
              r.kinds.map((k) =>
                k.submitted === 0 ? (
                  <div key={k.kind} className="flex flex-wrap justify-between gap-x-2 text-sm">
                    <strong>{labels[k.kind]()}</strong>
                    <span className="text-muted-foreground">{m.imp_no_submission()}</span>
                  </div>
                ) : (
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
                    {canImport && k.excludedByReason.length > 0 && (
                      <div className="flex flex-wrap items-center gap-2">
                        <span className="min-w-0 flex-1 basis-36 text-muted-foreground">
                          {m.imp_source_limit()}
                        </span>
                        <Button asChild wrap className="min-h-11">
                          <Link to="/data-quality/import" search={{ unit: r.unitId }}>
                            {m.imp_title()}
                          </Link>
                        </Button>
                      </div>
                    )}
                  </div>
                ),
              )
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
