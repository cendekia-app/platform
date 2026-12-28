import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { MiniBars } from "@cendekia/ui/charts/mini-bars";
import { Avatar } from "@cendekia/ui/components/avatar";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { Block, Page, PageHeader, updatedAt } from "@cendekia/ui/components/page";
import { Facts } from "@cendekia/ui/components/tag";
import { Toolbar } from "@cendekia/ui/components/toolbar";
import { scrollStop } from "@cendekia/ui/lib/scroll-stop";
import { cn } from "@cendekia/ui/lib/utils";
import { PrinterIcon } from "@heroicons/react/20/solid";
import { Link } from "@tanstack/react-router";
import { useMemo, useState } from "react";

import { printTable } from "~/components/data-transfer/export-menu";
import { compareRupiah } from "~/lib/rupiah";

import type { ClassPageProps } from "../model/class-savings-repository";

type Sort = "name" | "balance" | "quiet";

export function ClassStudentsPage({ data, canExport, canDeposit }: ClassPageProps) {
  const [q, setQ] = useState("");
  const [sort, setSort] = useState<Sort>("name");
  const rows = useMemo(() => {
    const matches = data.students.filter((s) =>
      s.name.toLowerCase().includes(q.trim().toLowerCase()),
    );
    if (sort === "balance") return matches.toSorted((a, b) => compareRupiah(b.balance, a.balance));
    if (sort === "quiet")
      return matches.toSorted(
        (a, b) => compareRupiah(a.amount, b.amount) || compareRupiah(a.balance, b.balance),
      );
    return matches;
  }, [q, sort, data.students]);

  const actions = useMemo(
    () => <RosterActions data={data} rows={rows} canExport={canExport} canDeposit={canDeposit} />,
    [data, rows, canExport, canDeposit],
  );

  const status = useMemo(
    () => ({
      label: m.cs_sort(),
      value: sort,
      onChange: setSort,
      options: [
        { value: "name" as const, label: m.cs_roll() },
        { value: "balance" as const, label: m.cs_largest() },
        { value: "quiet" as const, label: m.cs_quiet() },
      ],
    }),
    [sort],
  );

  return (
    <Page>
      <PageHeader
        title={m.cs_balances()}
        meta={[m.cs_class({ group: data.group }), updatedAt("13.42")]}
        actions={actions}
      />

      <Block>
        <Card>
          <Toolbar inset search={q} onSearch={setQ} placeholder={m.cs_search()} status={status} />
          <div
            ref={scrollStop}
            className="overflow-x-auto px-2 pb-2 outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-inset"
          >
            <table className="w-full min-w-2xl border-separate border-spacing-0 text-sm">
              <thead>
                <tr className="text-left text-xs text-muted-foreground [&>th]:bg-subtle [&>th]:px-3 [&>th]:py-2 [&>th]:font-medium [&>th:first-child]:rounded-l-md [&>th:last-child]:rounded-r-md">
                  <th className="w-12">{m.cs_no()}</th>
                  <th>{m.cs_student()}</th>
                  <th>{m.cs_weeks()}</th>
                  <th className="text-right">{m.cs_usual()}</th>
                  <th className="text-right">{m.cs_today()}</th>
                  <th className="text-right">{m.cs_balance()}</th>
                </tr>
              </thead>
              <tbody>
                {!rows.length && (
                  <tr>
                    <td colSpan={6} className="p-5 text-center text-muted-foreground">
                      {m.kit_grid_no_match()}
                    </td>
                  </tr>
                )}
                {rows.map((s) => (
                  <tr
                    key={s.nis}
                    className="[&>td]:border-b [&>td]:px-3 [&>td]:py-2.5 last:[&>td]:border-0 hover:[&>td]:bg-subtle"
                  >
                    <td className="text-xs text-faint-foreground tabular">{s.nis.slice(-4)}</td>
                    <td>
                      <StudentIdentity name={s.name} nis={s.nis} />
                    </td>
                    <td>
                      <span className="sr-only">
                        {s.weeks
                          .map((v, i) => m.cs_week_amount({ week: i + 1, amount: formatRupiah(v) }))
                          .join(", ")}
                      </span>
                      <MiniBars values={s.weeks} className="w-20 [&_span]:rounded-chip" />
                    </td>
                    <td className="text-right text-muted-foreground tabular">
                      {formatRupiah(s.usual)}
                    </td>
                    <td className="text-right">
                      {s.amount ? (
                        <span
                          className={cn(
                            "font-medium tabular",
                            s.amount > s.usual * 3 && "text-warning-ink",
                          )}
                        >
                          {formatRupiah(s.amount)}
                        </span>
                      ) : (
                        <Badge>{m.cs_not_yet()}</Badge>
                      )}
                    </td>
                    <td className="text-right font-medium tabular">{formatRupiah(s.balance)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </Card>
      </Block>
    </Page>
  );
}

function RosterActions({
  data,
  rows,
  canExport,
  canDeposit,
}: Pick<ClassPageProps, "data" | "canExport" | "canDeposit"> & {
  rows: ClassPageProps["data"]["students"];
}) {
  return (
    <>
      {canExport && (
        <Button variant="secondary" onClick={() => printRoster(data, rows)}>
          <PrinterIcon />
          {m.cs_print()}
        </Button>
      )}
      {canDeposit && (
        <Button variant="primary" asChild>
          <Link to="/finance/savings" search={true}>
            {m.cs_record_deposit()}
          </Link>
        </Button>
      )}
    </>
  );
}

function StudentIdentity({ name, nis }: { name: string; nis: string }) {
  return (
    <div className="flex items-center gap-2.5">
      <Avatar aria-hidden="true" name={name} size="md" />
      <div className="min-w-0">
        <div className="truncate font-medium">{name}</div>
        <div className="text-xs text-muted-foreground tabular">
          <Facts>{nis}</Facts>
        </div>
      </div>
    </div>
  );
}

function printRoster(data: ClassPageProps["data"], rows: ClassPageProps["data"]["students"]) {
  printTable([data.unitName, m.cs_class({ group: data.group }), m.cs_balances()].join(" - "), {
    header: [m.cs_no(), m.cs_student(), m.cs_weeks(), m.cs_usual(), m.cs_today(), m.cs_balance()],
    rows: rows.map((s) => [
      s.nis,
      s.name,
      s.weeks.map((v) => formatRupiah(v)).join(", "),
      formatRupiah(s.usual),
      formatRupiah(s.amount),
      formatRupiah(s.balance),
    ]),
  });
}
