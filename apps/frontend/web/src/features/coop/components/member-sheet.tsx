import type { CoopMemberAccount, CoopMovement } from "@cendekia/api-client/coop";
import { formatNumber, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetDescription,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { FormDialog } from "~/components/forms/form-sheet";
import { ViaField } from "~/components/forms/via-field";

import { coopApi, keys } from "../hooks/coop-api";
import { AccountView } from "./account-view";
import { CorrectMovement } from "./movement-row";
import { SavingsDialog } from "./savings-dialog";

type Asked = "in" | "out" | "leave" | CoopMovement;

/** One member with everything on record, and what an officer can do for them. */
export function MemberSheet({
  unit,
  id,
  officer,
  onSaved,
  onClose,
}: {
  unit: string;
  id: string;
  officer: boolean;
  onSaved: (text: string) => void;
  onClose: () => void;
}) {
  const query = useQuery({
    queryKey: keys.member(unit, id),
    queryFn: () => coopApi.member(unit, id),
  });
  const [asked, ask] = useState<Asked>();
  const close = () => ask(undefined);
  const settle = (text: string) => {
    onSaved(text);
    close();
  };
  const member = query.data;
  const active = officer && member && !member.leftOn;
  return (
    <Sheet open onOpenChange={(open) => !open && onClose()}>
      <SheetContent width="lg">
        <SheetHeader>
          <SheetTitle className="wrap-anywhere">{member?.name ?? m.cps_member()}</SheetTitle>
          <SheetDescription>
            {member &&
              m.cps_number_of({
                number: formatNumber(member.number),
                who: member.pupil ? member.className : m.cps_staff(),
              })}
          </SheetDescription>
        </SheetHeader>
        <SheetBody>
          <ListState query={query} explain={errorMessage}>
            {(account) => (
              <>
                <AccountView account={account} onCorrect={officer ? ask : undefined} />
                {active && (
                  <Button
                    variant="ghost"
                    className="mt-6 -ml-3 pointer-coarse:min-h-11"
                    onClick={() => ask("leave")}
                  >
                    {m.cps_leave()}
                  </Button>
                )}
              </>
            )}
          </ListState>
        </SheetBody>
        {active && (
          <SheetFooter className="grid grid-cols-2 gap-2">
            <Button className="min-h-11" onClick={() => ask("out")}>
              {m.cps_save_out()}
            </Button>
            <Button variant="primary" className="min-h-11" onClick={() => ask("in")}>
              {m.cps_save_in()}
            </Button>
          </SheetFooter>
        )}
        {member && (asked === "in" || asked === "out") && (
          <SavingsDialog
            unit={unit}
            way={asked}
            members={[member]}
            onSaved={settle}
            onClose={close}
          />
        )}
        {member && asked === "leave" && (
          <LeaveDialog
            unit={unit}
            member={member}
            onSaved={(text) => {
              settle(text);
              onClose();
            }}
            onClose={close}
          />
        )}
        {typeof asked === "object" && (
          <CorrectMovement unit={unit} movement={asked} onSaved={settle} onClose={close} />
        )}
      </SheetContent>
    </Sheet>
  );
}

/** Pays everything back at once and ends the membership (0071 FR-003). */
function LeaveDialog({
  unit,
  member: { id, name, savings },
  onSaved,
  onClose,
}: {
  unit: string;
  member: CoopMemberAccount;
  onSaved: (text: string) => void;
  onClose: () => void;
}) {
  const [via, setVia] = useState<"cash" | "bank">("cash");
  const amount = formatRupiah(savings.entry + savings.regular + savings.voluntary);
  return (
    <FormDialog
      title={m.cps_leave_of({ name })}
      description={m.cps_leave_about({ amount })}
      submit={m.cps_leave_do()}
      send={(key) => coopApi.leave(unit, key, id, via)}
      onSaved={() => onSaved(m.cps_left({ name }))}
      onClose={onClose}
    >
      {(_, changed) => (
        <ViaField
          label={m.cnt_via_out()}
          bank={m.cps_bank()}
          value={via}
          onChange={(next) => {
            setVia(next);
            changed();
          }}
        />
      )}
    </FormDialog>
  );
}
