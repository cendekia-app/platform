import type { IncomingLetter } from "@cendekia/api-client/administration";
import { formatDate, formatIsoDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { DataList } from "@cendekia/ui/components/data-list";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";
import { Textarea } from "@cendekia/ui/components/textarea";
import { PencilSimpleIcon, PlusIcon } from "@phosphor-icons/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useState, type ReactNode } from "react";
import { toast } from "sonner";

import { allPages } from "~/api/all-pages";
import { errorMessage } from "~/api/errors";
import { ExportMenu } from "~/components/data-transfer/export-menu";
import { DirectoryCard } from "~/components/directory/directory-card";
import { usePrivateList } from "~/components/directory/use-private-list";
import { Facts } from "~/components/display/fact-list";
import { FormDialog } from "~/components/forms/form-sheet";
import { formText } from "~/lib/form-text";

import { keys, officeApi } from "../hooks/office-api";
import { incomingTable } from "../model/letter";

type Asking = { kind: "add" } | { kind: "read" | "edit"; one: IncomingLetter };

/** The register of letters the school received. */
export function IncomingLetters({
  unit,
  canWrite,
  tabs,
}: {
  unit: string;
  canWrite: boolean;
  tabs: ReactNode;
}) {
  const client = useQueryClient();
  const list = usePrivateList();
  const [asking, ask] = useState<Asking>();
  const query = useQuery({
    queryKey: [...keys.incoming(unit), list.token],
    queryFn: () => officeApi.incoming(unit, list.term, list.cursor),
    gcTime: 0,
  });
  const close = () => ask(undefined);
  const saved = (message: string) => {
    void client.invalidateQueries({ queryKey: keys.incoming(unit) });
    close();
    toast.success(message);
  };
  return (
    <Page className="wrap-anywhere">
      <PageHeader
        title={m.nav_letters()}
        actions={
          <>
            {!!query.data?.items.length && (
              <ExportMenu
                subject={m.ofc_incoming().toLowerCase()}
                table={async () =>
                  incomingTable(await allPages((next) => officeApi.incoming(unit, list.term, next)))
                }
              />
            )}
            {canWrite && (
              <Button variant="primary" onClick={() => ask({ kind: "add" })}>
                <PlusIcon aria-hidden />
                {m.ofc_incoming_add()}
              </Button>
            )}
          </>
        }
      />
      {tabs}
      <Block>
        <DirectoryCard<IncomingLetter>
          list={list}
          query={query}
          explain={errorMessage}
          placeholder={m.ofc_incoming_search()}
          empty={
            list.term
              ? { title: m.ofc_no_match() }
              : { title: m.ofc_incoming_empty(), description: m.ofc_incoming_empty_hint() }
          }
        >
          {(items) => (
            <DataList
              columns={[
                { label: m.ofc_summary(), main: true },
                { label: m.ofc_sender(), width: "w-52", hide: "@xl" },
                { label: m.ofc_received_on(), width: "w-36", hide: "@2xl" },
                { label: m.ofc_agenda(), width: "w-24", strong: true },
              ]}
              rows={items.map((one) => ({
                key: one.id,
                onClick: () => ask({ kind: "read", one }),
                cells: [
                  <span key="summary" className="flex min-w-0 flex-col">
                    <span className="line-clamp-2">{one.summary}</span>
                    <span className="font-normal text-muted-foreground @xl:hidden">
                      {one.sender}
                    </span>
                  </span>,
                  one.sender,
                  formatDate(one.receivedOn),
                  one.number,
                ],
              }))}
            />
          )}
        </DirectoryCard>
      </Block>
      {asking?.kind === "read" && (
        <Reader
          one={asking.one}
          onEdit={canWrite ? () => ask({ kind: "edit", one: asking.one }) : undefined}
          onClose={close}
        />
      )}
      {asking?.kind === "add" && (
        <IncomingSheet
          unit={unit}
          onSaved={({ number }) => saved(m.ofc_incoming_added({ number }))}
          onClose={close}
        />
      )}
      {asking?.kind === "edit" && (
        <IncomingSheet
          unit={unit}
          one={asking.one}
          onSaved={() => saved(m.ofc_incoming_saved())}
          onClose={() => {
            void query.refetch();
            close();
          }}
        />
      )}
    </Page>
  );
}

function Reader({
  one,
  onEdit,
  onClose,
}: {
  one: IncomingLetter;
  onEdit?: () => void;
  onClose: () => void;
}) {
  return (
    <Sheet open onOpenChange={(open) => !open && onClose()}>
      <SheetContent aria-describedby={undefined}>
        <SheetHeader>
          <SheetTitle>{m.ofc_incoming_number({ number: one.number })}</SheetTitle>
        </SheetHeader>
        <SheetBody>
          <Facts
            items={[
              { label: m.ofc_sender(), value: one.sender },
              { label: m.ofc_summary(), value: one.summary },
              { label: m.ofc_received_on(), value: formatDate(one.receivedOn) },
              { label: m.ofc_written_on(), value: formatDate(one.writtenOn) },
              { label: m.ofc_their_number(), value: one.letterNumber || "–" },
              { label: m.ofc_handler(), value: one.addressee || "–" },
              { label: m.ofc_note(), value: one.note || "–" },
            ]}
          />
        </SheetBody>
        {onEdit && (
          <SheetFooter>
            <Button className="sm:ml-auto" variant="primary" onClick={onEdit}>
              <PencilSimpleIcon aria-hidden />
              {m.tt_edit()}
            </Button>
          </SheetFooter>
        )}
      </SheetContent>
    </Sheet>
  );
}

function IncomingSheet({
  unit,
  one,
  onSaved,
  onClose,
}: {
  unit: string;
  one?: IncomingLetter;
  onSaved: (letter: IncomingLetter) => void;
  onClose: () => void;
}) {
  const [today] = useState(() => formatIsoDate(new Date()));
  return (
    <FormDialog
      title={one ? m.ofc_incoming_edit() : m.ofc_incoming_add()}
      submit={m.ofc_save()}
      send={async (key, form) => {
        const body = {
          receivedOn: formText(form, "receivedOn"),
          writtenOn: formText(form, "writtenOn"),
          letterNumber: formText(form, "letterNumber"),
          sender: formText(form, "sender"),
          summary: formText(form, "summary"),
          addressee: formText(form, "addressee"),
          note: formText(form, "note"),
        };
        return one
          ? officeApi.saveIncoming(unit, one, body)
          : officeApi.addIncoming(unit, key, body);
      }}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          <Field label={m.ofc_sender()} error={errors.sender}>
            <Input
              name="sender"
              required
              maxLength={200}
              pattern=".*\S.*"
              placeholder={m.ofc_sender_example()}
              defaultValue={one?.sender}
            />
          </Field>
          <Field label={m.ofc_summary()} error={errors.summary}>
            <Textarea
              name="summary"
              required
              rows={3}
              maxLength={1000}
              placeholder={m.ofc_summary_example()}
              defaultValue={one?.summary}
            />
          </Field>
          <div className="grid gap-5 sm:grid-cols-2">
            <Field label={m.ofc_received_on()} error={errors.receivedOn}>
              <DatePicker
                name="receivedOn"
                required
                max={today}
                defaultValue={one?.receivedOn ?? today}
                onChange={changed}
              />
            </Field>
            <Field label={m.ofc_written_on()} error={errors.writtenOn}>
              <DatePicker
                name="writtenOn"
                required
                max={today}
                defaultValue={one?.writtenOn ?? today}
                onChange={changed}
              />
            </Field>
          </div>
          <Field label={m.ofc_their_number()}>
            <Input name="letterNumber" maxLength={100} defaultValue={one?.letterNumber} />
          </Field>
          <Field label={m.ofc_handler()}>
            <Input
              name="addressee"
              maxLength={200}
              placeholder={m.ofc_handler_example()}
              defaultValue={one?.addressee}
            />
          </Field>
          <Field label={m.ofc_note()}>
            <Textarea name="note" rows={3} maxLength={1000} defaultValue={one?.note} />
          </Field>
        </>
      )}
    </FormDialog>
  );
}
