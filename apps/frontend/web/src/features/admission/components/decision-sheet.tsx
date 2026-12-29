import type { Intake, Selection, SelectionRow } from "@cendekia/api-client/admission";
import { formatDate, formatDateTime, formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { DataList, type DataColumn } from "@cendekia/ui/components/data-list";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Notice } from "@cendekia/ui/components/notice";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { Facts } from "~/components/display/fact-list";
import { Failure, FormDialog } from "~/components/forms/form-sheet";
import { useCommand } from "~/components/forms/use-command";
import { asTimeZone, unitZoneQuery } from "~/lib/pin-lock";

import { admissionApi, keys } from "../hooks/admission-api";
import { text } from "../model/form";
import { orders, type Access } from "../model/intake";

type Props = {
  unit: string;
  wave: Intake;
  can: Access;
  /** Names the message of the step, then takes the wave as it is after it. */
  onSaved: (message: string) => (wave: Intake) => void;
  onClose: () => void;
};

/** The proposal as the principal decides it: who gets a seat, who waits, and on what ground. */
export function DecisionSheet({ unit, wave, can, onSaved, onClose }: Props) {
  const query = useQuery({
    queryKey: [...keys.inside(unit, wave.id), "selection"],
    queryFn: () => admissionApi.selection(unit, wave.id),
    gcTime: 0,
  });
  const [returning, sendBack] = useState(false);
  const approve = useCommand<Selection, Intake>({
    send: (_, selection) => admissionApi.approve(unit, wave.id, selection),
    done: onSaved(m.adm_decided()),
  });
  const selection = query.data;
  if (returning && selection)
    return (
      <FormDialog
        title={m.adm_return_title()}
        description={m.adm_return_about()}
        submit={m.adm_return()}
        send={(_, form) => admissionApi.sendBack(unit, wave.id, selection, text(form, "reason"))}
        onSaved={onSaved(m.adm_returned())}
        onClose={() => sendBack(false)}
      >
        {(errors) => (
          <Field label={m.payout_reason()} hint={m.adm_reason_hint()} error={errors.reason}>
            <Input
              name="reason"
              required
              maxLength={200}
              pattern=".*\S.*"
              title={m.form_required()}
            />
          </Field>
        )}
      </FormDialog>
    );
  const waiting = can.decide && selection?.status === "waiting" && !selection.proposed.you;
  return (
    <Sheet open onOpenChange={(visible) => !visible && !approve.busy && onClose()}>
      <SheetContent width="lg" aria-describedby={undefined}>
        <SheetHeader>
          <SheetTitle>{m.adm_decision()}</SheetTitle>
        </SheetHeader>
        <SheetBody>
          <ListState query={query} explain={errorMessage}>
            {(data) => <Proposal unit={unit} wave={wave} selection={data} can={can} />}
          </ListState>
          <Failure text={approve.failure} />
        </SheetBody>
        {waiting && (
          <SheetFooter>
            <Button disabled={approve.busy} onClick={() => sendBack(true)}>
              {m.adm_return()}
            </Button>
            <Button
              className="sm:ml-auto"
              variant="primary"
              disabled={selection.stale}
              loading={approve.busy}
              onClick={() => approve.run(selection)}
            >
              {m.adm_approve()}
            </Button>
          </SheetFooter>
        )}
      </SheetContent>
    </Sheet>
  );
}

function Proposal({
  unit,
  wave,
  selection,
  can,
}: Pick<Props, "unit" | "wave" | "can"> & { selection: Selection }) {
  const timeZone = asTimeZone(useQuery(unitZoneQuery(unit)).data);
  const offered = selection.rows.filter(({ result }) => result === "offered");
  const reserve = selection.rows.filter(({ result }) => result === "reserve");
  return (
    <div className="flex flex-col gap-5">
      {selection.stale ? (
        <Notice tone="warning" title={m.adm_stale()} />
      ) : (
        can.decide &&
        selection.proposed.you && <Notice tone="warning" title={m.adm_same_person()} />
      )}
      <Facts
        items={[
          {
            label: m.adm_proposed_by(),
            value: [
              selection.proposed.name,
              formatDateTime(new Date(selection.proposed.at), { timeZone }),
            ]
              .filter(Boolean)
              .join(", "),
          },
          { label: m.adm_order(), value: orders[wave.order].label() },
          { label: m.adm_offer_until(), value: formatDate(selection.offerUntil) },
          ...(selection.reserves
            ? [{ label: m.adm_reserve_first(), value: formatNumber(selection.reserves) }]
            : []),
          ...(selection.tieReason
            ? [{ label: m.adm_tie_reason(), value: selection.tieReason }]
            : []),
        ]}
      />
      <Ranked title={m.adm_gets_seat({ count: offered.length })} rows={offered} wave={wave} />
      {reserve.length > 0 && (
        <Ranked title={m.adm_gets_reserve({ count: reserve.length })} rows={reserve} wave={wave} />
      )}
    </div>
  );
}

/** Rows drawn before a person asks for the rest, so a long list opens at once. */
const first = 50;

function Ranked({ title, rows, wave }: { title: string; rows: SelectionRow[]; wave: Intake }) {
  const [all, showAll] = useState(false);
  const columns: DataColumn[] = [
    { label: m.adm_child(), main: true },
    wave.order === "score"
      ? { label: m.adm_score(), width: "w-16", align: "right", strong: true }
      : wave.order === "age"
        ? { label: m.pupil_birthday(), width: "w-32", align: "right", strong: true }
        : { label: m.adm_number_short(), width: "w-14", align: "right", strong: true },
  ];
  const ground = (row: SelectionRow) => {
    if (wave.order === "score") return row.score === undefined ? "-" : formatNumber(row.score);
    if (wave.order === "age") return row.birthDate ? formatDate(row.birthDate) : "-";
    return formatNumber(row.number);
  };
  return (
    <section>
      <h3 className="mb-2 text-sm font-medium">{title}</h3>
      {rows.length === 0 ? (
        <p className="text-sm text-muted-foreground">{m.adm_gets_nobody()}</p>
      ) : (
        <div className="overflow-hidden rounded-lg border">
          <DataList
            columns={columns}
            rows={(all ? rows : rows.slice(0, first)).map((row) => ({
              key: row.id,
              cells: [
                <span key="name" className="flex min-w-0 items-center gap-3">
                  <span className="w-6 shrink-0 text-right text-muted-foreground tabular">
                    {row.place}
                  </span>
                  <span className="min-w-0 wrap-anywhere">{row.name}</span>
                </span>,
                ground(row),
              ],
            }))}
          />
        </div>
      )}
      {!all && rows.length > first && (
        <Button className="mt-2 w-full" variant="ghost" onClick={() => showAll(true)}>
          {m.adm_show_all({ count: formatNumber(rows.length) })}
        </Button>
      )}
    </section>
  );
}
