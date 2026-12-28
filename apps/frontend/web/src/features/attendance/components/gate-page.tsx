import type { GateDevice, SchoolGate } from "@cendekia/api-client/attendance";
import { formatDateTime } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { ActionDock } from "@cendekia/ui/components/action-dock";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader, CardBody } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { ErrorState } from "@cendekia/ui/components/error-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Skeleton, SkeletonGroup } from "@cendekia/ui/components/skeleton";
import {
  ClockIcon,
  DevicesIcon,
  PlusIcon,
  ArrowsClockwiseIcon,
  PencilSimpleIcon,
} from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import { useState, useMemo } from "react";

import { useRepositories } from "~/providers/repositories";

import { EnrolReader, GateRules, RevokeReader } from "./gate-forms";

const status = {
  waiting: m.gate_code_waiting,
  revoked: m.gate_revoked,
  expired: m.gate_expired,
  active: m.gate_active,
};
const tones = {
  waiting: "info",
  revoked: "neutral",
  expired: "warning",
  active: "success",
} as const;

const devicesIcon = <DevicesIcon />;
const clockIcon = <ClockIcon />;
type GateDialog = "new" | "policy" | GateDevice;
export function GatePage({ unit, manage }: { unit: string; manage: boolean }) {
  const { gate } = useRepositories();
  const [dialog, open] = useState<GateDialog>();
  const query = useQuery({
    queryKey: ["attendance", unit, "gate"],
    queryFn: () => gate.desk(unit),
    refetchInterval: 30000,
  });
  const refresh = () => void query.refetch();
  const actions = { unit, refresh, close: () => open(undefined) };
  const add = useMemo(
    () =>
      manage &&
      query.data && (
        <Button variant="primary" onClick={() => open("new")}>
          <PlusIcon aria-hidden />
          {m.gate_new()}
        </Button>
      ),
    [manage, query.data],
  );
  const policy = query.data?.policy;
  const desktopAction = useMemo(() => <span className="contents max-sm:hidden">{add}</span>, [add]);
  return (
    <Page className="wrap-anywhere">
      <PageHeader title={m.nav_kiosks()} actions={desktopAction} />
      <Block>
        {query.isPending ? (
          <SkeletonGroup>
            <Skeleton className="h-40" />
          </SkeletonGroup>
        ) : query.isError ? (
          <ErrorState onRetry={refresh} />
        ) : (
          <GateDesk data={query.data} manage={manage} open={open} refresh={refresh} />
        )}
      </Block>
      {add && <ActionDock>{add}</ActionDock>}
      {manage && dialog === "new" && <EnrolReader {...actions} />}
      {manage && dialog === "policy" && policy && <GateRules {...actions} policy={policy} />}
      {manage && typeof dialog === "object" && <RevokeReader {...actions} device={dialog} />}
    </Page>
  );
}

function GateDesk({
  data: { devices, policy },
  manage,
  open,
  refresh,
}: {
  data: SchoolGate;
  manage: boolean;
  open: (dialog: GateDialog) => void;
  refresh: () => void;
}) {
  const retry = useMemo(
    () => (
      <Button variant="ghost" aria-label={m.error_retry()} onClick={refresh}>
        <ArrowsClockwiseIcon aria-hidden />
      </Button>
    ),
    [refresh],
  );
  return (
    <div className="grid items-start gap-3 sm:grid-cols-12">
      <Card className="min-w-0 sm:col-span-7 lg:col-span-8">
        <CardHeader icon={devicesIcon} title={m.gate_readers()} actions={retry} />
        {devices.length === 0 ? (
          <EmptyState
            title={m.gate_empty()}
            description={manage ? m.gate_empty_hint() : undefined}
          />
        ) : (
          <ul className="divide-y px-4">
            {devices.map((device) => (
              <li
                key={device.id}
                className="flex flex-wrap items-center justify-between gap-3 py-4"
              >
                <div className="min-w-0 flex-1 basis-44">
                  <div className="flex flex-wrap items-center gap-2">
                    <span className="min-w-0 font-semibold">{device.label}</span>
                    <Badge tone={tones[device.state]}>{status[device.state]()}</Badge>
                  </div>
                  <p className="mt-1 text-sm text-muted-foreground">
                    {device.kind === "kiosk" ? m.gate_kiosk() : m.gate_machine()}
                  </p>
                  {device.lastContact && (
                    <p className="text-sm text-muted-foreground tabular-nums">
                      {m.gate_last({ when: formatDateTime(new Date(device.lastContact)) })}
                    </p>
                  )}
                </div>
                {manage && (device.state === "waiting" || device.state === "active") && (
                  <Button variant="danger" onClick={() => open(device)}>
                    {m.gate_revoke()}
                  </Button>
                )}
              </li>
            ))}
          </ul>
        )}
      </Card>
      <Card className="min-w-0 sm:col-span-5 lg:col-span-4">
        <CardHeader icon={clockIcon} title={m.gate_policy()} />
        <CardBody>
          <dl className="mb-4 flex flex-col gap-4">
            <div>
              <dt className="text-sm text-muted-foreground">{m.gate_late()}</dt>
              <dd className="font-semibold tabular-nums">
                {policy.lateAfter.replace(":", ".") || m.gate_no_limit()}
              </dd>
            </div>
            <div>
              <dt className="text-sm text-muted-foreground">{m.gate_family_label()}</dt>
              <dd className="font-semibold">
                {policy.shareWithFamily ? m.gate_shared() : m.gate_hidden()}
              </dd>
            </div>
          </dl>
          {manage && (
            <Button onClick={() => open("policy")}>
              <PencilSimpleIcon aria-hidden />
              {m.gate_change()}
            </Button>
          )}
        </CardBody>
      </Card>
    </div>
  );
}
