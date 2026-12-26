import type { PrintableCard } from "@cendekia/api-client/people";
import { formatIsoDate, formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { ActionDock } from "@cendekia/ui/components/action-dock";
import { Avatar } from "@cendekia/ui/components/avatar";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { DataList, type DataColumn } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Segmented } from "@cendekia/ui/components/segmented";
import { Select } from "@cendekia/ui/components/select";
import { IdentificationCardIcon, PrinterIcon } from "@phosphor-icons/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { useCommand } from "~/components/forms/use-command";
import { PageMessage } from "~/components/states/page-message";

import { cardsApi, keys } from "../hooks/cards-api";
import { cardState, type Holder, type HolderKind } from "../model/card";
import { CardsPrint, type Printed } from "./card-face";
import { CardSheet, type Can } from "./card-sheet";

/** The identity cards of students and staff: who has one, and printing them (spec 0026). */
export function CardsPage({ unit, can }: { unit: string | null; can: Can }) {
  if (unit) return <Cards unit={unit} can={can} />;
  return (
    <Page>
      <PageHeader title={m.nav_cards()} />
      <Block>
        <PageMessage>{m.card_choose()}</PageMessage>
      </Block>
    </Page>
  );
}

function Cards({ unit, can }: { unit: string; can: Can }) {
  const client = useQueryClient();
  const [today] = useState(() => formatIsoDate(new Date()));
  const [kind, show] = useState<HolderKind>("student");
  const [picked, pick] = useState<string>();
  const [viewing, view] = useState<string>();
  const [printed, setPrinted] = useState<readonly Printed[]>();
  const classes = useQuery({
    queryKey: keys.classes(unit),
    queryFn: () => cardsApi.classes(unit, today),
  });
  const school = useQuery({
    queryKey: keys.school(unit),
    queryFn: () => cardsApi.school(unit),
    enabled: can.print,
  });
  const group = classes.data?.items.find(({ id }) => id === picked) ?? classes.data?.items[0];
  const students = kind === "student";
  const query = useQuery({
    queryKey: keys.holders(unit, kind, students ? group?.id : undefined),
    queryFn: () =>
      students
        ? cardsApi.students(unit, classes.data?.semesterId ?? "", group?.id ?? "")
        : cardsApi.staff(unit),
    enabled: !students || !!group,
    gcTime: 0,
  });
  const holders = query.data ?? [];
  const holder = holders.find(({ id }) => id === viewing);
  const refresh = () => void client.invalidateQueries({ queryKey: [...keys.all(unit), "holders"] });
  const lay = (cards: readonly PrintableCard[], people: readonly Holder[]) => {
    const codes = new Map(cards.map(({ card, code }) => [card.holderId, code]));
    setPrinted(
      people.flatMap(({ id, name, number }) => {
        const code = codes.get(id);
        return code ? [{ code, kind, name, number }] : [];
      }),
    );
    refresh();
  };
  const printing = useCommand<readonly Holder[], () => void>({
    send: async (_, people) => {
      const cards = await cardsApi.print(
        unit,
        kind,
        people.map(({ id }) => id),
      );
      return () => lay(cards, people);
    },
    done: (print) => print(),
  });
  const columns: DataColumn[] = [
    { label: m.staff_name(), main: true },
    { label: students ? m.pupil_nis() : m.staff_nip(), width: "w-44", hide: "@lg" },
    { label: m.card_state(), width: "w-52", hide: "@md" },
  ];
  const all = can.print && holders.length > 0 && school.data && (
    <Button variant="primary" loading={printing.busy} onClick={() => printing.run(holders)}>
      <PrinterIcon aria-hidden />
      {students
        ? m.card_print_class({ name: group?.name ?? "", count: formatNumber(holders.length) })
        : m.card_print_staff({ count: formatNumber(holders.length) })}
    </Button>
  );
  return (
    <Page className="wrap-anywhere">
      <PageHeader
        title={m.nav_cards()}
        actions={all && <span className="contents max-sm:hidden">{all}</span>}
      />
      <Block>
        <Card>
          <div className="flex flex-wrap items-center gap-3 border-b p-4">
            <Segmented
              label={m.card_whose()}
              value={kind}
              onChange={show}
              options={[
                { value: "student", label: m.nav_students() },
                { value: "staff", label: m.nav_staff() },
              ]}
            />
            {students && group && (
              <Select
                aria-label={m.enrol_class()}
                className="w-40 max-sm:flex-1"
                value={group.id}
                onValueChange={pick}
                options={(classes.data?.items ?? []).map(({ id, name }) => ({
                  value: id,
                  label: name,
                }))}
              />
            )}
          </div>
          {printing.failure && (
            <p role="alert" className="border-b px-4 py-3 text-sm text-destructive">
              {printing.failure}
            </p>
          )}
          {students && !group ? (
            <ListState
              query={classes}
              explain={errorMessage}
              empty={
                classes.data && (
                  <EmptyState icon={<IdentificationCardIcon />} title={m.ann_no_class()} />
                )
              }
            >
              {() => null}
            </ListState>
          ) : (
            <ListState
              query={query}
              explain={errorMessage}
              empty={
                query.data?.length === 0 ? (
                  <EmptyState
                    icon={<IdentificationCardIcon />}
                    title={students ? m.card_empty_class() : m.card_empty_staff()}
                  />
                ) : undefined
              }
            >
              {(people) => (
                <DataList
                  columns={columns}
                  rows={people.map((person) => {
                    const state = cardState(person.card);
                    return {
                      key: person.id,
                      cells: [
                        <span key="name" className="flex min-w-0 items-center gap-3">
                          <Avatar name={person.name} size="md" aria-hidden />
                          <span className="flex min-w-0 flex-col items-start gap-1">
                            {person.name}
                            <Badge tone={state.tone} className="@md:hidden">
                              {state.label}
                            </Badge>
                          </span>
                        </span>,
                        person.number ?? "–",
                        <Badge key="state" tone={state.tone}>
                          {state.label}
                        </Badge>,
                      ],
                      onClick: () => view(person.id),
                    };
                  })}
                />
              )}
            </ListState>
          )}
        </Card>
      </Block>
      {all && <ActionDock>{all}</ActionDock>}
      {holder && (
        <CardSheet
          unit={unit}
          holder={holder}
          can={{ ...can, print: can.print && !!school.data }}
          printing={printing.busy}
          onPrint={() => printing.run([holder])}
          onReplaced={(card) => {
            view(undefined);
            toast.success(m.card_replaced());
            lay([card], [holder]);
          }}
          onBlocked={() => {
            view(undefined);
            toast.success(m.card_blocked_done());
            refresh();
          }}
          onClose={() => view(undefined)}
        />
      )}
      {printed && printed.length > 0 && school.data && (
        <CardsPrint cards={printed} school={school.data} onDone={() => setPrinted(undefined)} />
      )}
    </Page>
  );
}
