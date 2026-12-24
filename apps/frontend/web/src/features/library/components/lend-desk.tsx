import type { LibraryBorrowerRef } from "@cendekia/api-client/library";
import { m } from "@cendekia/i18n/messages";
import {
  AlertDialog,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@cendekia/ui/components/alert-dialog";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { Block } from "@cendekia/ui/components/page";
import { UserIcon } from "@phosphor-icons/react";
import { useState } from "react";

import { useLending } from "../hooks/use-lending";
import { AccountCard } from "./account-card";
import { BorrowerSheet } from "./borrower-sheet";
import { ScanForm } from "./scan-form";

/** Lends books: a card first, then every book. Another card starts with the next person. */
export function LendDesk({
  unit,
  borrower,
}: {
  unit: string;
  /** Somebody to start with, instead of a card. */
  borrower?: LibraryBorrowerRef;
}) {
  const desk = useLending(unit, borrower);
  const [choosing, choose] = useState(false);
  const { account, doubt } = desk;
  return (
    <Block className="grid items-start gap-3 lg:grid-cols-2">
      <Card>
        <ScanForm
          label={account ? m.lib_scan_book() : m.lib_scan_card()}
          submit={account ? m.lib_lend() : m.lib_find()}
          busy={desk.busy}
          answer={desk.answer}
          onAnswer={desk.setAnswer}
          onScan={(code) => ("card" in code ? desk.find(code) : desk.lend(code.copy))}
          aside={
            <Button onClick={() => choose(true)}>
              <UserIcon aria-hidden />
              {account ? m.lib_other_borrower() : m.lib_by_name()}
            </Button>
          }
        />
      </Card>
      {account && <AccountCard {...{ account, desk }} />}
      {choosing && (
        <BorrowerSheet
          unit={unit}
          onPick={(picked) => {
            choose(false);
            desk.find({ borrower: picked });
          }}
          onClose={() => choose(false)}
        />
      )}
      {doubt && (
        <AlertDialog open onOpenChange={(open) => !open && !desk.lending && desk.keepRules()}>
          <AlertDialogContent>
            <AlertDialogHeader>
              <AlertDialogTitle>{m.lib_anyway_ask()}</AlertDialogTitle>
              <AlertDialogDescription>{doubt.why}</AlertDialogDescription>
            </AlertDialogHeader>
            <AlertDialogFooter>
              <AlertDialogCancel asChild>
                <Button disabled={desk.lending}>{m.period_cancel()}</Button>
              </AlertDialogCancel>
              <Button variant="primary" loading={desk.lending} onClick={desk.overrule}>
                {m.lib_anyway()}
              </Button>
            </AlertDialogFooter>
          </AlertDialogContent>
        </AlertDialog>
      )}
    </Block>
  );
}
