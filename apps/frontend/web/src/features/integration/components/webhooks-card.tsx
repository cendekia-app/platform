import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { DataList } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Tags } from "@cendekia/ui/components/tag";
import { PaperPlaneTiltIcon, PlusIcon } from "@phosphor-icons/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";

import { integrationApi, integrationKeys } from "../hooks/integration-api";
import type { Access } from "../model/access";
import { events } from "../model/standing";
import { SecretDialog } from "./secret-dialog";
import { WebhookBadge } from "./standing-badge";
import { WebhookDialog } from "./webhook-dialog";
import { WebhookSheet } from "./webhook-sheet";

/** The addresses that hear of a change, and whether the messages arrive (UX-003). */
export function WebhooksCard({ unit, can }: { unit: string; can: Access }) {
  const client = useQueryClient();
  const query = useQuery({
    queryKey: integrationKeys.webhooks(unit),
    queryFn: () => integrationApi.webhooks(unit),
  });
  const [adding, add] = useState(false);
  const [secret, keep] = useState<string>();
  const [opened, open] = useState<string>();
  const chosen = query.data?.find(({ id }) => id === opened);
  return (
    <Card>
      <CardHeader
        icon={<PaperPlaneTiltIcon />}
        title={m.api_hooks()}
        actions={
          can.addWebhook && (
            <Button onClick={() => add(true)}>
              <PlusIcon aria-hidden />
              {m.api_hook_add()}
            </Button>
          )
        }
      />
      <ListState
        query={query}
        explain={errorMessage}
        empty={
          query.data?.length === 0 ? (
            <EmptyState
              icon={<PaperPlaneTiltIcon />}
              title={m.api_hooks_none()}
              description={m.api_hooks_none_hint()}
            />
          ) : undefined
        }
      >
        {(hooks) => (
          <div className="mt-2 border-t">
            <DataList
              columns={[
                { label: m.api_address(), main: true },
                { label: m.api_events(), width: "w-80", hide: "@3xl" },
                { label: m.api_state(), width: "w-40", strong: true },
              ]}
              rows={hooks.map((hook) => ({
                key: hook.id,
                onClick: () => open(hook.id),
                cells: [
                  <span key="address" className="line-clamp-2 min-w-0 wrap-anywhere">
                    {hook.address}
                  </span>,
                  <Tags
                    key="events"
                    className="mt-0"
                    items={hook.events.map((event) => events[event]())}
                  />,
                  <WebhookBadge key="state" of={hook} />,
                ],
              }))}
            />
          </div>
        )}
      </ListState>
      {adding && (
        <WebhookDialog
          unit={unit}
          onSaved={(made) => {
            add(false);
            keep(made.secret);
            void client.invalidateQueries({ queryKey: integrationKeys.webhooks(unit) });
          }}
          onClose={() => add(false)}
        />
      )}
      {secret && (
        <SecretDialog
          title={m.api_sign_title()}
          about={m.api_sign_about()}
          label={m.api_sign()}
          secret={secret}
          onClose={() => keep(undefined)}
        />
      )}
      {chosen && (
        <WebhookSheet
          unit={unit}
          hook={chosen}
          canChange={can.changeWebhook}
          onClose={() => open(undefined)}
        />
      )}
    </Card>
  );
}
