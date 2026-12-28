import type { ClassGate, GatePupil, GateRecord } from "@cendekia/api-client/preschool";
import { formatNumber, formatTime } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge, type BadgeTone } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { DataList, type DataColumn } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { FigureStrip } from "@cendekia/ui/components/figure-strip";
import {
  ChalkboardTeacherIcon,
  ClockIcon,
  HouseIcon,
  SignInIcon,
  UsersThreeIcon,
} from "@phosphor-icons/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { ReasonDialog } from "~/components/forms/reason-dialog";
import { longDay } from "~/lib/day-text";

import { keys, preschoolApi } from "../hooks/preschool-api";
import { atSchoolFirst, gateCounts, gateState, type GateState } from "../model/gate";
import { ArriveSheet } from "./arrive-sheet";
import { ClassPage } from "./class-page";
import { GatePupilSheet } from "./gate-pupil-sheet";

export type GateAccess = { record: boolean; void: boolean; allow: boolean; stop: boolean };

/** Who came, who left and with whom (0060 UX-001). */
export function GatePage({ unit, can }: { unit: string | null; can: GateAccess }) {
  return (
    <ClassPage unit={unit} title={m.nav_pickup()} dated>
      {(opened) => <Gate key={`${opened.group.id}:${opened.day}`} {...opened} can={can} />}
    </ClassPage>
  );
}

type Props = {
  unit: string;
  group: { id: string; name: string };
  day: string;
  today: string;
  can: GateAccess;
};

function Gate(props: Props) {
  const { unit, group, day } = props;
  const query = useQuery({
    queryKey: keys.gate(unit, group.id, day),
    queryFn: () => preschoolApi.gate(unit, group.id, day),
    gcTime: 0,
  });
  if (query.data) return <GateDay {...props} gate={query.data} />;
  return (
    <Card>
      <CardHeader icon={<UsersThreeIcon />} title={group.name} description={longDay(day)} />
      <ListState query={query} explain={errorMessage}>
        {() => null}
      </ListState>
    </Card>
  );
}

const tone: Record<GateState, BadgeTone> = { here: "info", waiting: "neutral", gone: "success" };
const columns: DataColumn[] = [
  { label: m.obs_child(), main: true },
  { label: m.gate_arrived(), width: "w-28", hide: "@xl" },
  { label: m.gate_collector(), width: "w-44", hide: "@2xl" },
  { label: m.gate_status(), width: "w-36", align: "right", strong: true },
];
const time = (record: GateRecord | undefined) =>
  record ? formatTime(new Date(record.recordedAt)) : "–";

type Asking = "arrive" | { child: string } | { void: GateRecord; name: string };

function GateDay({ unit, group, day, today, can, gate }: Props & { gate: ClassGate }) {
  const client = useQueryClient();
  const [asking, ask] = useState<Asking>();
  const counts = gateCounts(gate);
  const open = day === today;
  const close = () => ask(undefined);
  const settle = (text: string) => {
    void client.invalidateQueries({ queryKey: keys.gate(unit, group.id, day) });
    toast.success(text);
    close();
  };
  const child =
    typeof asking === "object" && "child" in asking
      ? gate.pupils.find(({ studentId }) => studentId === asking.child)
      : undefined;
  return (
    <>
      <FigureStrip
        items={[
          {
            label: m.gate_here(),
            value: formatNumber(counts.here),
            icon: <ChalkboardTeacherIcon />,
          },
          { label: m.gate_waiting(), value: formatNumber(counts.waiting), icon: <ClockIcon /> },
          { label: m.gate_gone(), value: formatNumber(counts.gone), icon: <HouseIcon /> },
        ]}
      />
      <Card>
        <CardHeader
          icon={<UsersThreeIcon />}
          title={group.name}
          description={longDay(day)}
          actions={
            open &&
            can.record &&
            counts.waiting > 0 && (
              <Button
                variant="primary"
                className="pointer-coarse:min-h-11"
                onClick={() => ask("arrive")}
              >
                <SignInIcon aria-hidden />
                {m.gate_arrive()}
              </Button>
            )
          }
        />
        {gate.pupils.length === 0 ? (
          <EmptyState title={m.gate_nobody()} />
        ) : (
          <DataList
            columns={columns}
            rows={atSchoolFirst(gate.pupils).map((pupil) => ({
              key: pupil.studentId,
              onClick: () => ask({ child: pupil.studentId }),
              cells: [
                pupil.studentName,
                time(pupil.arrival),
                pupil.pickup?.collectorName ?? "–",
                <Standing key="state" pupil={pupil} />,
              ],
            }))}
          />
        )}
      </Card>
      {asking === "arrive" && (
        <ArriveSheet
          unit={unit}
          group={group.id}
          waiting={gate.pupils.filter((pupil) => gateState(pupil) === "waiting")}
          onDone={(count) => settle(m.gate_arrive_done({ count }))}
          onClose={close}
        />
      )}
      {child && (
        <GatePupilSheet
          unit={unit}
          pupil={child}
          open={open}
          can={can}
          onHanded={(collector) => settle(m.gate_handed({ name: child.studentName, collector }))}
          onVoid={(record) => ask({ void: record, name: child.studentName })}
          onClose={close}
        />
      )}
      {typeof asking === "object" && "void" in asking && (
        <ReasonDialog
          title={asking.void.kind === "pickup" ? m.gate_void_pickup() : m.gate_void_arrival()}
          about={`${asking.name}. ${m.gate_void_about()}`}
          action={asking.void.kind === "pickup" ? m.gate_void_pickup() : m.gate_void_arrival()}
          example={m.gate_void_example()}
          send={(reason) => preschoolApi.void(unit, asking.void.id, reason)}
          onDone={() => settle(m.gate_voided())}
          onClose={close}
        />
      )}
    </>
  );
}

function Standing({ pupil }: { pupil: GatePupil }) {
  const state = gateState(pupil);
  const label = {
    here: m.gate_here,
    waiting: m.gate_waiting,
    gone: () => time(pupil.pickup),
  }[state];
  return <Badge tone={tone[state]}>{label()}</Badge>;
}
