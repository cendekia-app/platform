import type { Webhook, WebhookDelivery } from "@cendekia/api-client/integration";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";
import { Switch } from "@cendekia/ui/components/switch";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { Facts } from "~/components/display/fact-list";
import { Failure } from "~/components/forms/form-sheet";
import { useCommand } from "~/components/forms/use-command";
import { momentText } from "~/lib/day-text";

import { integrationApi, integrationKeys } from "../hooks/integration-api";
import { deliveryProblem, deliveryStanding, events } from "../model/standing";
import { WebhookBadge } from "./standing-badge";

/** One address: whether it is on, a test message, and what happened to the last messages (FR-010). */
export function WebhookSheet({
  unit,
  hook,
  canChange,
  onClose,
}: {
  unit: string;
  hook: Webhook;
  canChange: boolean;
  onClose: () => void;
}) {
  const client = useQueryClient();
  const refresh = () => void client.invalidateQueries({ queryKey: ["integration", unit] });
  const switching = useCommand<boolean, Webhook>({
    send: (_, on) => integrationApi.switchWebhook(unit, hook.id, on),
    done: ({ on }) => {
      toast.success(on ? m.api_hook_started() : m.api_hook_stopped());
      refresh();
    },
  });
  const testing = useCommand({
    send: () => integrationApi.testWebhook(unit, hook.id),
    done: refresh,
  });
  return (
    <Sheet open onOpenChange={(visible) => !visible && onClose()}>
      <SheetContent aria-describedby={undefined}>
        <SheetHeader>
          <SheetTitle className="wrap-anywhere">{new URL(hook.address).hostname}</SheetTitle>
        </SheetHeader>
        <SheetBody className="flex flex-col gap-6">
          <Facts
            items={[
              { label: m.api_state(), value: <WebhookBadge of={hook} /> },
              { label: m.api_address(), value: hook.address },
              {
                label: m.api_events(),
                value: hook.events.map((event) => (
                  <span key={event} className="block">
                    {events[event]()}
                  </span>
                )),
              },
              { label: m.api_added(), value: momentText(hook.createdAt) },
            ]}
          />
          {hook.failed && (
            <p role="alert" className="text-sm text-destructive-ink">
              {m.api_hook_gave_up()}
            </p>
          )}
          {canChange && (
            <label className="flex min-h-11 cursor-pointer items-center justify-between gap-4 rounded-lg bg-subtle px-4 py-3 text-sm">
              <span>{m.api_hook_switch()}</span>
              <Switch
                checked={hook.on}
                disabled={switching.busy}
                onCheckedChange={(on) => switching.run(on)}
              />
            </label>
          )}
          <Deliveries unit={unit} id={hook.id} />
          <Failure text={switching.failure ?? testing.failure} />
        </SheetBody>
        {canChange && hook.on && (
          <SheetFooter>
            <Button loading={testing.busy} onClick={() => testing.run(undefined)}>
              {m.api_hook_test()}
            </Button>
          </SheetFooter>
        )}
      </SheetContent>
    </Sheet>
  );
}

const isOnItsWay = ({ outcome, attempts }: WebhookDelivery) => outcome === "pending" && !attempts;

function Deliveries({ unit, id }: { unit: string; id: string }) {
  const query = useQuery({
    queryKey: integrationKeys.deliveries(unit, id),
    queryFn: () => integrationApi.deliveries(unit, id),
    gcTime: 0,
    // A new message leaves within seconds, so its result appears by itself.
    refetchInterval: ({ state }) => (state.data?.some(isOnItsWay) ? 3000 : false),
  });
  return (
    <section>
      <h3 className="mb-1 text-sm font-semibold">{m.api_messages()}</h3>
      <ListState
        query={query}
        explain={errorMessage}
        empty={
          query.data?.length === 0 && (
            <p className="text-sm text-muted-foreground">{m.api_messages_none()}</p>
          )
        }
      >
        {(messages) => (
          <ul className="divide-y text-sm">
            {messages.map((message) => (
              <MessageRow key={message.id} message={message} />
            ))}
          </ul>
        )}
      </ListState>
    </section>
  );
}

function MessageRow({ message }: { message: WebhookDelivery }) {
  const { label, tone } = deliveryStanding(message);
  const problem = deliveryProblem(message);
  return (
    <li className="flex items-center justify-between gap-4 py-2.5">
      <span className="min-w-0">
        <span className="block font-medium">{events[message.event]()}</span>
        <span className="block text-muted-foreground tabular">{momentText(message.createdAt)}</span>
        {problem && <span className="block text-muted-foreground">{problem}</span>}
        {message.nextAt && message.attempts > 0 && (
          <span className="block text-muted-foreground tabular">
            {m.api_next_try({ time: momentText(message.nextAt) })}
          </span>
        )}
      </span>
      <Badge tone={tone}>{label}</Badge>
    </li>
  );
}
