import { m } from "@cendekia/i18n/messages";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { Table, Cell } from "@cendekia/ui/components/table";
import { HashtagIcon } from "@heroicons/react/24/outline";

import { Block, Page, PageHeader } from "~/components/page/page";

import { useSettings } from "../hooks/use-settings";
import type { NumberSeries } from "../model/settings-repository";
import { SettingsState } from "./settings-state";

const seriesIcon = <HashtagIcon />;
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
          <CardHeader icon={seriesIcon} title={m.settings_series()} />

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
        </Card>
      </Block>
    </Page>
  );
}
