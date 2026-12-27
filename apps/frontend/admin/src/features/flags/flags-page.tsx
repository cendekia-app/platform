import {
  listFeatureFlags,
  listFeatureFlagValues,
  type FeatureFlag,
  type FeatureFlagValue,
} from "@cendekia/api-client/entitlement";
import { formatDate, formatIsoDate, formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Toolbar } from "@cendekia/ui/components/toolbar";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { RecordList } from "~/components/record-list";
import { TwoLine } from "~/components/two-line";
import { everyPage, ok, readOptions } from "~/lib/console-api";
import { usePages } from "~/lib/use-pages";
import { switched } from "~/lib/words";

import { FlagSheet } from "./components/flag-sheet";

/** Features that can be switched on for everyone or for one school before they are ready for all. */
export function FlagsPage() {
  const [search, setSearch] = useState("");
  const [open, setOpen] = useState<string>();
  const [today] = useState(() => formatIsoDate(new Date()));
  const pages = usePages<FeatureFlag>(["flags"], (cursor) =>
    ok(listFeatureFlags({ cursor, limit: 100 }, readOptions)),
  );
  const values = useQuery({
    queryKey: ["flag-values"],
    queryFn: () =>
      everyPage<FeatureFlagValue>((cursor) =>
        ok(listFeatureFlagValues({ cursor, limit: 200 }, readOptions)),
      ),
  });
  const needle = search.trim().toLowerCase();
  const own = (key: string) => (values.data ?? []).filter((value) => value.key === key);
  const picked = pages.items.find((flag) => flag.key === open);
  return (
    <Page>
      <PageHeader title={m.console_flags()} />
      <Block>
        <RecordList<FeatureFlag>
          toolbar={
            <Toolbar
              inset
              search={search}
              onSearch={setSearch}
              placeholder={m.console_flag_search()}
            />
          }
          pages={pages}
          shown={pages.items.filter((flag) =>
            `${flag.key} ${flag.description} ${flag.module}`.toLowerCase().includes(needle),
          )}
          columns={[
            { label: m.console_flag(), main: true },
            { label: m.console_module(), width: "w-28", hide: "@2xl" },
            { label: m.console_flag_schools(), width: "w-32", hide: "@xl" },
            { label: m.console_flag_remove(), width: "w-32", hide: "@2xl" },
            { label: m.console_flag_everyone(), width: "w-28", strong: true },
          ]}
          row={(flag) => {
            const on = flag.globalEnabled ?? flag.defaultEnabled;
            const schools = own(flag.key).filter((value) => value.unitId).length;
            const due = flag.removeBy <= today;
            return {
              key: flag.key,
              onClick: () => setOpen(flag.key),
              cells: [
                <TwoLine key="flag" title={flag.description} note={flag.key} />,
                flag.module,
                schools ? m.console_schools({ count: formatNumber(schools) }) : "–",
                <span key="due" className={due ? "text-warning-ink" : undefined}>
                  {formatDate(new Date(flag.removeBy))}
                </span>,
                <Badge key="state" tone={on ? "success" : "neutral"}>
                  {switched(on)}
                </Badge>,
              ],
            };
          }}
          empty={{
            title: m.console_flags_none(),
            description: m.console_flags_none_next(),
          }}
        />
      </Block>
      {picked && (
        <FlagSheet flag={picked} values={own(picked.key)} onClose={() => setOpen(undefined)} />
      )}
    </Page>
  );
}
