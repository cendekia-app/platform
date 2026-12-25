import type { StaffLeave } from "@cendekia/api-client/hr";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Page, PageHeader } from "@cendekia/ui/components/page";
import { Segmented } from "@cendekia/ui/components/segmented";
import { PlusIcon, SlidersHorizontalIcon } from "@phosphor-icons/react";
import { useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";

import { PickUnit } from "~/components/states/pick-unit";

import { keys } from "../hooks/hr-api";
import type { LeaveAccess } from "../model/leave";
import { AllLeave } from "./all-leave";
import { AskLeaveSheet } from "./ask-leave-sheet";
import { LeaveDialogs } from "./leave-dialogs";
import { LeaveRulesSheet } from "./leave-rules-sheet";
import { OwnLeave } from "./own-leave";

/** Leave of the staff (spec 0045): everybody their own, and everybody's for the office and the principal. */
export function LeavePage({ unit, can }: { unit: string | null; can: LeaveAccess }) {
  if (!unit) return <PickUnit title={m.nav_leave_days()} />;
  return <Leave key={unit} {...{ unit, can }} />;
}

type View = "all" | "mine";

function Leave({ unit, can }: { unit: string; can: LeaveAccess }) {
  const client = useQueryClient();
  const [view, show] = useState<View>("all");
  const [asking, ask] = useState<"leave" | "rules" | StaffLeave>();
  const refresh = () => void client.invalidateQueries({ queryKey: keys.all(unit) });
  const close = () => ask(undefined);
  const done = (message: string) => {
    refresh();
    close();
    toast.success(message);
  };
  return (
    <Page className="wrap-anywhere">
      <PageHeader
        title={m.nav_leave_days()}
        actions={
          <>
            {can.rules && (
              <Button onClick={() => ask("rules")}>
                <SlidersHorizontalIcon aria-hidden />
                {m.hr_rules()}
              </Button>
            )}
            <Button variant="primary" onClick={() => ask("leave")}>
              <PlusIcon aria-hidden />
              {m.hr_ask_leave()}
            </Button>
          </>
        }
      />
      {can.all && (
        <Segmented<View>
          className="self-start"
          label={m.nav_leave_days()}
          value={view}
          onChange={show}
          options={[
            { value: "all", label: m.hr_all_leave() },
            { value: "mine", label: m.hr_my_leave() },
          ]}
        />
      )}
      {can.all && view === "all" ? (
        <AllLeave unit={unit} onOpen={ask} />
      ) : (
        <OwnLeave unit={unit} onOpen={ask} />
      )}
      {asking === "leave" && (
        <AskLeaveSheet
          unit={unit}
          forOthers={can.record}
          onSaved={() => done(m.hr_asked())}
          onClose={close}
        />
      )}
      {asking === "rules" && (
        <LeaveRulesSheet unit={unit} onSaved={() => done(m.hr_rules_saved())} onClose={close} />
      )}
      {typeof asking === "object" && (
        <LeaveDialogs
          key={asking.id}
          {...{ unit, leave: asking }}
          foundation={!can.decide}
          onDone={done}
          onClose={() => {
            // A refused step may mean that somebody else decided.
            refresh();
            close();
          }}
        />
      )}
    </Page>
  );
}
