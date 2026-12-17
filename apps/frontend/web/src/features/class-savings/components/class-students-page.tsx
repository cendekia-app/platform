import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { MiniBars } from "@cendekia/ui/charts/mini-bars";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { Segmented } from "@cendekia/ui/components/segmented";
import { Facts } from "@cendekia/ui/components/tag";
import { Toolbar } from "@cendekia/ui/components/toolbar";
import { cn } from "@cendekia/ui/lib/utils";
import { PrinterIcon } from "@heroicons/react/20/solid";
import { useMemo, useState } from "react";

import { Block, Page, PageHeader, updatedAt } from "~/components/page/page";

import type { ClassPageProps } from "../model/class-savings-repository";
import { portraitStyle } from "./avatar-art";

type Sort = "name" | "balance" | "quiet";

export function ClassStudentsPage({ data, canExport }: ClassPageProps) {
  const [q, setQ] = useState("");
  const [sort, setSort] = useState<Sort>("name");
  const rows = useMemo(() => {
    const matches = data.students.filter((s) =>
      s.name.toLowerCase().includes(q.trim().toLowerCase()),
    );
    if (sort === "balance") return matches.toSorted((a, b) => b.balance - a.balance);
    if (sort === "quiet")
      return matches.toSorted((a, b) => a.amount - b.amount || a.balance - b.balance);
    return matches;
  }, [q, sort, data.students]);

  const actions = useMemo(
    () =>
      canExport && (
        <Button variant="secondary" onClick={() => window.print()}>
          <PrinterIcon />
          {m.cs_print()}
        </Button>
      ),
    [canExport],
  );
  const filters = useMemo(
    () => (
      <Segmented
        className="h-9"
        label={m.cs_sort()}
        value={sort}
        onChange={setSort}
        options={[
          { value: "name", label: m.cs_roll() },
          { value: "balance", label: m.cs_largest() },
          { value: "quiet", label: m.cs_quiet() },
        ]}
      />
    ),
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
        <Card className="flex min-w-0 flex-col overflow-hidden">
          <div className="flex flex-col gap-2 px-4 pt-4 pb-3 @3xl:flex-row @3xl:flex-wrap @3xl:items-center">
            <div className="order-2 -m-1 scrollbar-none max-w-full min-w-0 overflow-x-auto p-1 @3xl:order-none @3xl:shrink-0">
              {filters}
            </div>
            <Toolbar
              className="order-1 @3xl:order-none @3xl:ml-auto @3xl:w-64"
              search={q}
              onSearch={setQ}
              placeholder={m.cs_search()}
            />
          </div>
          <div className="overflow-x-auto px-2 pb-2">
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
                      <MiniBars values={s.weeks} className="w-20 [&_span]:rounded-[3px]" />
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

function StudentIdentity({ name, nis }: { name: string; nis: string }) {
  return (
    <div className="flex items-center gap-2.5">
      <span
        aria-hidden
        className="inline-block size-8 shrink-0 rounded-full bg-primary-soft ring-hairline"
        style={portraitStyle(name)}
      />
      <div className="min-w-0">
        <div className="truncate font-medium">{name}</div>
        <div className="text-xs text-muted-foreground tabular">
          <Facts>{nis}</Facts>
        </div>
      </div>
    </div>
  );
}
