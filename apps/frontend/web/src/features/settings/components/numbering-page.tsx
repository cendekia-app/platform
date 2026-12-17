import { m } from "@cendekia/i18n/messages";
import { Card, CardHeader, CardTitle } from "@cendekia/ui/components/card";
import { Table, Cell } from "@cendekia/ui/components/table";
import { HashtagIcon } from "@heroicons/react/24/outline";

import { Block, Page, PageHeader } from "~/components/page/page";

import { useSettings } from "../hooks/use-settings";
import type { NumberSeries } from "../model/settings-repository";
import { SettingsState } from "./settings-state";

export function NumberingPage() {
  const { query } = useSettings();
  if (!query.data?.series.length) return <SettingsState title={m.nav_numbering()} query={query} />;
  return <SeriesTable series={query.data.series} />;
}

export function SeriesTable({ series }: { series: readonly NumberSeries[] }) {
  return (
    <Page>
      <PageHeader title={m.nav_numbering()} />
      <Block>
        <Card>
          <CardHeader>
            <CardTitle>
              <h2 className="flex items-center gap-2">
                <HashtagIcon className="size-5" aria-hidden />
                {m.settings_series()}
              </h2>
            </CardTitle>
          </CardHeader>
          <div className="hidden @3xl:block">
            <Table
              caption={m.settings_series()}
              columns={[
                { label: m.settings_document() },
                { label: m.settings_format() },
                { label: m.settings_example() },
                { label: m.settings_next(), align: "right" },
                { label: m.settings_reset() },
              ]}
            >
              {series.map((n) => (
                <tr key={n.key}>
                  <Cell strong>{n.label}</Cell>
                  <Cell muted>{n.format}</Cell>
                  <Cell strong>{m.settings_sample({ number: n.example })}</Cell>
                  <Cell align="right">{n.next}</Cell>
                  <Cell muted>{n.resets}</Cell>
                </tr>
              ))}
            </Table>
          </div>
          <ul className="divide-y divide-border px-5 text-sm wrap-anywhere @3xl:hidden">
            {series.map((n) => (
              <li key={n.key} className="py-3">
                <h3 className="font-semibold">{n.label}</h3>
                <dl>
                  {[
                    [m.settings_format(), n.format],
                    [m.settings_example(), n.example],
                    [m.settings_next(), n.next],
                    [m.settings_reset(), n.resets],
                  ].map(([label, value]) => (
                    <div key={label} className="flex flex-wrap justify-between gap-x-3 py-1">
                      <dt className="text-muted-foreground">{label}</dt>
                      <dd className="tabular">{value}</dd>
                    </div>
                  ))}
                </dl>
              </li>
            ))}
          </ul>
        </Card>
      </Block>
    </Page>
  );
}
