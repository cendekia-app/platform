import type { PrintableCard } from "@cendekia/api-client/people";
import { formatDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { ChoiceGroup, ChoiceItem } from "@cendekia/ui/components/choice-group";
import { FactGrid } from "@cendekia/ui/components/detail-header";
import { Field } from "@cendekia/ui/components/field";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";
import { PrinterIcon } from "@phosphor-icons/react";
import { useState } from "react";

import { FormDialog } from "~/components/forms/form-sheet";

import { cardsApi } from "../hooks/cards-api";
import { cardState, reasonLabel, stopReasons, type Holder, type StopReason } from "../model/card";

export type Can = { print: boolean; replace: boolean; block: boolean };

/** One person's card: print it, replace it or stop it. */
export function CardSheet({
  unit,
  holder,
  can,
  printing,
  onPrint,
  onReplaced,
  onBlocked,
  onClose,
}: {
  unit: string;
  holder: Holder;
  can: Can;
  printing: boolean;
  onPrint: () => void;
  onReplaced: (card: PrintableCard) => void;
  onBlocked: () => void;
  onClose: () => void;
}) {
  const [stopping, stop] = useState<"replace" | "block">();
  const { card, name } = holder;
  if (card && stopping) {
    return (
      <StopForm
        unit={unit}
        name={name}
        card={card}
        replace={stopping === "replace"}
        onReplaced={onReplaced}
        onBlocked={onBlocked}
        onClose={() => stop(undefined)}
      />
    );
  }
  const state = cardState(card);
  const works = card && !card.blockedReason;
  const left = card?.blockedReason === "holder_left";
  return (
    <Sheet open onOpenChange={(open) => !open && onClose()}>
      <SheetContent aria-describedby={undefined}>
        <SheetHeader>
          <SheetTitle className="wrap-anywhere">{name}</SheetTitle>
        </SheetHeader>
        <SheetBody>
          <FactGrid
            items={[
              { label: m.card_state(), value: <Badge tone={state.tone}>{state.label}</Badge> },
              ...(card
                ? [{ label: m.card_issued(), value: formatDate(new Date(card.issuedAt)) }]
                : []),
            ]}
          />
        </SheetBody>
        <SheetFooter>
          {works && can.block && (
            <Button variant="ghost" onClick={() => stop("block")}>
              {m.card_block()}
            </Button>
          )}
          {works && can.replace && (
            <Button className="sm:ml-auto" onClick={() => stop("replace")}>
              {m.card_replace()}
            </Button>
          )}
          {can.print && !left && (
            <Button variant="primary" loading={printing} onClick={onPrint}>
              <PrinterIcon aria-hidden />
              {works ? m.card_print_one() : m.card_issue_one()}
            </Button>
          )}
        </SheetFooter>
      </SheetContent>
    </Sheet>
  );
}

/** Asks why the card stops, then replaces or blocks it. */
function StopForm({
  unit,
  name,
  card,
  replace,
  onReplaced,
  onBlocked,
  onClose,
}: {
  unit: string;
  name: string;
  card: NonNullable<Holder["card"]>;
  replace: boolean;
  onReplaced: (card: PrintableCard) => void;
  onBlocked: () => void;
  onClose: () => void;
}) {
  const [reason, choose] = useState<StopReason>("lost");
  return (
    <FormDialog<PrintableCard | undefined>
      title={replace ? m.card_replace() : m.card_block()}
      description={replace ? m.card_replace_about({ name }) : m.card_block_about({ name })}
      submit={replace ? m.card_replace() : m.card_block()}
      send={async () => {
        if (replace) return cardsApi.replace(unit, card, reason);
        await cardsApi.block(unit, card, reason);
        return undefined;
      }}
      onSaved={(next) => (next ? onReplaced(next) : onBlocked())}
      onClose={onClose}
    >
      {(_, changed) => (
        <Field label={m.grd_reason()}>
          <ChoiceGroup
            value={reason}
            onValueChange={(value) => {
              changed();
              choose(value as StopReason);
            }}
          >
            {stopReasons.map((key) => (
              <ChoiceItem key={key} value={key}>
                <span className="block font-medium first-letter:uppercase">{reasonLabel(key)}</span>
              </ChoiceItem>
            ))}
          </ChoiceGroup>
        </Field>
      )}
    </FormDialog>
  );
}
