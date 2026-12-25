import type { CompletenessReport } from "@cendekia/api-client/importer";
import { m } from "@cendekia/i18n/messages";
import { Card, CardHeader, CardBody } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Page, PageHeader, Block } from "@cendekia/ui/components/page";
import { Progress } from "@cendekia/ui/components/progress";
import { Segmented } from "@cendekia/ui/components/segmented";
import { useQuery } from "@tanstack/react-query";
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
              <EmptyState title={m.imp_no_data()} description={m.imp_no_data_hint()} />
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
