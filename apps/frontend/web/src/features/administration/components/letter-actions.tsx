import type { Letter } from "@cendekia/api-client/administration";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Menu, MenuContent, MenuItem, MenuTrigger } from "@cendekia/ui/components/menu";
import {
  DotsThreeIcon,
  PaperPlaneTiltIcon,
  PencilSimpleIcon,
  PrinterIcon,
  SealCheckIcon,
} from "@phosphor-icons/react";

import type { OfficeAccess } from "../model/access";
import type { LetterStep } from "./letter-dialogs";

/** What this person may do next with a letter. The step that finishes their part is the primary one. */
export function LetterActions({
  letter: { state },
  can,
  onAsk,
  onPrint,
}: {
  letter: Letter;
  can: OfficeAccess;
  onAsk: (step: LetterStep) => void;
  onPrint: () => void;
}) {
  const draft = state === "draft";
  const editable = draft && can.write;
  const open = draft || state === "submitted";
  return (
    <>
      {editable && (
        <Button onClick={() => onAsk("edit")}>
          <PencilSimpleIcon aria-hidden />
          {m.tt_edit()}
        </Button>
      )}
      {state === "submitted" && can.approve && (
        <Button onClick={() => onAsk("return")}>{m.ofc_return()}</Button>
      )}
      {open && can.approve ? (
        <Button variant="primary" onClick={() => onAsk("issue")}>
          <SealCheckIcon aria-hidden />
          {m.ofc_issue()}
        </Button>
      ) : (
        editable && (
          <Button variant="primary" onClick={() => onAsk("submit")}>
            <PaperPlaneTiltIcon aria-hidden />
            {m.ofc_submit()}
          </Button>
        )
      )}
      {state === "issued" && can.approve && (
        <Button onClick={() => onAsk("void")}>{m.ofc_void()}</Button>
      )}
      {state === "issued" && (
        <Button variant="primary" onClick={onPrint}>
          <PrinterIcon aria-hidden />
          {m.ofc_print()}
        </Button>
      )}
      {open && <More onPrint={onPrint} onDiscard={editable ? () => onAsk("discard") : undefined} />}
    </>
  );
}

function More({ onPrint, onDiscard }: { onPrint: () => void; onDiscard?: () => void }) {
  return (
    <Menu>
      <MenuTrigger asChild>
        <Button size="icon" className="flex-none!" aria-label={m.ofc_more()}>
          <DotsThreeIcon weight="bold" aria-hidden />
        </Button>
      </MenuTrigger>
      <MenuContent align="end">
        <MenuItem onSelect={onPrint}>{m.ofc_print_draft()}</MenuItem>
        {onDiscard && <MenuItem onSelect={onDiscard}>{m.ofc_discard()}</MenuItem>}
      </MenuContent>
    </Menu>
  );
}
