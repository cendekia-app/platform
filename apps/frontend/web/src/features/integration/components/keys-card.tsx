import type { ApiKey } from "@cendekia/api-client/integration";
import { m } from "@cendekia/i18n/messages";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { DataList } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Segmented } from "@cendekia/ui/components/segmented";
import { Tag, Tags } from "@cendekia/ui/components/tag";
import { KeyIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { shortPlainDay } from "~/lib/day-text";

import { integrationApi, integrationKeys } from "../hooks/integration-api";
import type { Access } from "../model/access";
import { dataNames, isLive, lastUse } from "../model/standing";
import { KeySheet } from "./key-sheet";
import { KeyBadge } from "./standing-badge";

/** Every key of the school, the ones that wait on top (UX-003). */
export function KeysCard({ unit, can }: { unit: string; can: Access }) {
  const query = useQuery({
    queryKey: integrationKeys.keys(unit),
    queryFn: () => integrationApi.keys(unit),
  });
  const [past, showPast] = useState(false);
  const [opened, open] = useState<string>();
  const keys = query.data ?? [];
  const live = keys
    .filter(isLive)
    .toSorted((a, b) => Number(b.state === "waiting") - Number(a.state === "waiting"));
  const ended = keys.filter((key) => !isLive(key));
  const shown = past ? ended : live;
  const chosen = keys.find(({ id }) => id === opened);
  return (
    <Card>
      <CardHeader
        icon={<KeyIcon />}
        title={m.api_keys()}
        actions={
          ended.length > 0 && (
            <Segmented
              label={m.api_keys_view()}
              value={past ? "past" : "live"}
              onChange={(view) => showPast(view === "past")}
              options={[
                { value: "live", label: m.api_keys_live(), count: live.length },
                { value: "past", label: m.api_keys_past(), count: ended.length },
              ]}
            />
          )
        }
      />
      <ListState
        query={query}
        explain={errorMessage}
        empty={
          query.data && !shown.length ? (
            <EmptyState
              icon={<KeyIcon />}
              title={ended.length ? m.api_keys_none_live() : m.api_keys_none()}
              description={m.api_keys_none_hint()}
            />
          ) : undefined
        }
      >
        {() => (
          <div className="mt-2 border-t">
            <DataList
              columns={[
                { label: m.api_receiver(), main: true },
                { label: m.api_data(), width: "w-56", hide: "@3xl" },
                { label: m.api_used(), width: "w-28", hide: "@2xl" },
                { label: m.api_until(), width: "w-28", hide: "@xl" },
                { label: m.api_state(), width: "w-40", strong: true },
              ]}
              rows={shown.map((key) => ({
                key: key.id,
                onClick: () => open(key.id),
                cells: [
                  <Receiver key="receiver" of={key} />,
                  <Tags key="data" className="mt-0" items={dataNames(key.data)} />,
                  lastUse(key),
                  shortPlainDay(key.expiresOn),
                  <KeyBadge key="state" of={key} />,
                ],
              }))}
            />
          </div>
        )}
      </ListState>
      {chosen && <KeySheet unit={unit} apiKey={chosen} can={can} onClose={() => open(undefined)} />}
    </Card>
  );
}

function Receiver({ of: key }: { of: ApiKey }) {
  return (
    <span className="min-w-0">
      <span className="flex min-w-0 flex-wrap items-center gap-x-2 gap-y-1">
        <span className="min-w-0 wrap-anywhere">{key.receiver}</span>
        {key.test && <Tag>{m.api_kind_test()}</Tag>}
      </span>
      <span className="line-clamp-1 font-normal text-muted-foreground">{key.purpose}</span>
    </span>
  );
}
