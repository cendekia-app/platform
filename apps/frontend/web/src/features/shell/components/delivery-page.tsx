import { formatDateTime } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { Select } from "@cendekia/ui/components/select";
import { Skeleton } from "@cendekia/ui/components/skeleton";

import { Block, Page, PageHeader } from "~/components/page/page";
import { ForbiddenScreen } from "~/components/states/forbidden-screen";
import { useActiveUnit } from "~/hooks";

import { useCanAct } from "../hooks/use-can-act";
import { useDeliveryLog } from "../hooks/use-notice-actions";
import { deliveryLabels, type DeliveryStatus, templateLabels } from "../model/deliveries";
import { NoticeAction } from "./notice-action";

export function DeliveryPage() {
  const [unit] = useActiveUnit();
  return unit ? <UnitDeliveries key={unit} unit={unit} /> : <ForbiddenScreen reason="forbidden" />;
}

function UnitDeliveries({ unit }: { unit: string }) {
  const { log, status, retry, cursors, setCursors, filter } = useDeliveryLog(unit);
  const canRetry = useCanAct("/deliveries", "notify.delivery.retry");
  const next = log.data?.nextCursor;
  const options = [
    { value: "all", label: m.notify_every() },
    ...Object.entries(deliveryLabels).map(([value, label]) => ({ value, label: label() })),
  ];
  return (
    <Page>
      <PageHeader title={m.notify_deliveries()} />
      <Block>
        <Select
          aria-label={m.notify_status()}
          value={status ?? "all"}
          options={options}
          onValueChange={(v) => filter(v === "all" ? undefined : (v as DeliveryStatus))}
        />
        {retry.isError && <p role="alert">{m.notify_error()}</p>}
        {log.isPending && <Skeleton className="h-40" />}
        {log.isError && (
          <div role="alert">
            {m.notify_error()}{" "}
            <Button onClick={() => void log.refetch()}>{m.shell_nav_retry()}</Button>
          </div>
        )}
        {log.isSuccess && (
          <Card className="divide-y">
            {log.data.items.length === 0 && <p className="p-5">{m.notify_empty()}</p>}
            {log.data.items.map((item) => (
              <div key={item.id} className="flex flex-wrap items-center gap-3 p-4">
                <div className="min-w-0 flex-1">
                  <p className="font-medium">{templateLabels[item.template]()}</p>
                  <p className="text-sm wrap-anywhere text-muted-foreground">
                    {item.recipient} {item.maskedAddress}
                  </p>
                  <time dateTime={item.queuedAt} className="text-sm">
                    {formatDateTime(new Date(item.queuedAt))}
                  </time>
                </div>
                <span>{deliveryLabels[item.status]()}</span>
                {canRetry && item.status === "failed" && (
                  <NoticeAction
                    busy={retry.isPending}
                    title={m.notify_retry()}
                    prompt={m.notify_confirm_retry()}
                    onConfirm={() => retry.mutate(item.id)}
                  />
                )}
              </div>
            ))}
          </Card>
        )}
        <div className="flex gap-2">
          {cursors.length > 0 && (
            <Button variant="secondary" onClick={() => setCursors(cursors.slice(0, -1))}>
              {m.notify_back()}
            </Button>
          )}
          {next && (
            <Button variant="secondary" onClick={() => setCursors([...cursors, next])}>
              {m.notify_next()}
            </Button>
          )}
        </div>
      </Block>
    </Page>
  );
}
