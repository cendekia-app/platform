import type { OnwardChild, OnwardTrip, OnwardWave } from "@cendekia/api-client/admission";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Tags } from "@cendekia/ui/components/tag";
import { PaperPlaneTiltIcon } from "@phosphor-icons/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";

import { AskDialog } from "~/components/forms/ask-dialog";
import { Failure } from "~/components/forms/form-sheet";
import { useCommand } from "~/components/forms/use-command";
import { ownMoves, standingOf } from "~/lib/admission-standing";

import { answerOnward, childOnwardQuery } from "../hooks/child-api";
import { dayText, openWaves } from "../model/onward";
import { GoOnDialog } from "./go-on-dialog";
import { PartCard } from "./part-card";

/** The next school of the foundation: send the child in one step, then follow and take the seat (0057 FR-005, FR-006). */
export function ChildOnward({ child, name }: { child: string; name: string }) {
  const query = useQuery(childOnwardQuery(child));
  return (
    <PartCard title={m.go_on_title()} icon={<PaperPlaneTiltIcon />} query={query} only>
      {(onward) => <Onward child={child} name={name} onward={onward} />}
    </PartCard>
  );
}

function Onward({ child, name, onward }: { child: string; name: string; onward: OnwardChild }) {
  const [sending, send] = useState(false);
  const waves = openWaves(onward);
  return (
    <div className="flex flex-col gap-4">
      {onward.applications.length > 0 && (
        <ul className="flex flex-col gap-3">
          {onward.applications.map((trip) => (
            <Trip key={trip.id} child={child} name={name} trip={trip} />
          ))}
        </ul>
      )}
      {waves.length > 0 && (
        <div className="flex flex-col items-start gap-3">
          <p className="text-sm">{invitation(waves)}</p>
          <Button className="min-h-11" onClick={() => send(true)}>
            {m.go_on_send({ name })}
          </Button>
        </div>
      )}
      {sending && (
        <GoOnDialog child={child} name={name} waves={waves} onClose={() => send(false)} />
      )}
    </div>
  );
}

function invitation(waves: readonly OnwardWave[]) {
  const [first] = waves;
  return first && waves.length === 1
    ? m.go_on_open({
        school: first.schoolName,
        grade: first.gradeLevel,
        date: dayText(first.endsOn),
      })
    : m.go_on_several({ count: formatNumber(waves.length) });
}

function Trip({ child, name, trip }: { child: string; name: string; trip: OnwardTrip }) {
  const client = useQueryClient();
  const [withdrawing, withdraw] = useState(false);
  const answered = (message: string) => (next: OnwardChild) => {
    withdraw(false);
    toast.success(message);
    client.setQueryData(childOnwardQuery(child).queryKey, next);
  };
  const accept = useCommand<void, OnwardChild>({
    send: () => answerOnward(child, trip.id, "accept"),
    done: answered(m.apply_seat_taken()),
  });
  const standing = standingOf(trip);
  const moves = ownMoves(trip);
  return (
    <li className="flex flex-col items-start gap-2 rounded-lg bg-subtle p-4 text-sm">
      <div className="flex w-full flex-wrap items-start justify-between gap-2">
        <span className="min-w-0">
          <span className="block font-medium wrap-anywhere">{trip.schoolName}</span>
          <Tags items={[trip.waveName, trip.gradeLevel, trip.schoolYear]} />
        </span>
        <Badge tone={standing.tone}>{standing.title}</Badge>
      </div>
      {/* After a withdrawal the invitation above says how to go again. */}
      {standing.text && trip.state !== "withdrawn" && (
        <p className="wrap-anywhere text-muted-foreground">{standing.text}</p>
      )}
      <Failure text={accept.failure} />
      {(moves.accept || moves.withdraw) && (
        <div className="flex flex-wrap gap-2">
          {moves.accept && (
            <Button
              variant="primary"
              className="min-h-11"
              loading={accept.busy}
              onClick={() => accept.run()}
            >
              {m.apply_take_seat()}
            </Button>
          )}
          {moves.withdraw && (
            <Button className="min-h-11" disabled={accept.busy} onClick={() => withdraw(true)}>
              {m.apply_withdraw()}
            </Button>
          )}
        </div>
      )}
      {withdrawing && (
        <AskDialog
          title={m.apply_withdraw_ask({ name })}
          about={m.go_on_withdraw_about()}
          action={m.apply_withdraw()}
          send={() => answerOnward(child, trip.id, "withdraw")}
          onDone={answered(m.apply_withdrawn())}
          onClose={() => withdraw(false)}
        />
      )}
    </li>
  );
}
