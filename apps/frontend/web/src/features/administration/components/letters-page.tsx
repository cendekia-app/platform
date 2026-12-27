import type { LetterLine } from "@cendekia/api-client/administration";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { DataList } from "@cendekia/ui/components/data-list";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Segmented } from "@cendekia/ui/components/segmented";
import { Select } from "@cendekia/ui/components/select";
import { PlusIcon } from "@phosphor-icons/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { parseAsString, useQueryState } from "nuqs";
import { useState, type ReactNode } from "react";
import { toast } from "sonner";

import { allPages } from "~/api/all-pages";
import { errorMessage } from "~/api/errors";
import { ExportMenu } from "~/components/data-transfer/export-menu";
import { DirectoryCard } from "~/components/directory/directory-card";
import { usePrivateList } from "~/components/directory/use-private-list";
import { PickUnit } from "~/components/states/pick-unit";

import { keys, officeApi, type LetterState } from "../hooks/office-api";
import type { OfficeAccess } from "../model/access";
import { day, letterTable, stateLabel, toWhom } from "../model/letter";
import { IncomingLetters } from "./incoming-letters";
import { LetterPage } from "./letter-page";
import { LetterSheet } from "./letter-sheet";
import { StateBadge } from "./state-badge";

/** Letters the school sends and receives (spec 0043). `surat` is the outgoing letter that is open. */
export function LettersPage({ unit, can }: { unit: string | null; can: OfficeAccess }) {
  if (!unit) return <PickUnit title={m.nav_letters()} />;
  return <Letters key={unit} {...{ unit, can }} />;
}

type View = "outgoing" | "incoming";
type Filter = LetterState | "all";
const filters: Filter[] = ["all", "draft", "submitted", "issued", "void"];
const filterOptions = () =>
  filters.map((value) => ({
    value,
    label: value === "all" ? m.ofc_state_all() : stateLabel[value](),
  }));

function Letters({ unit, can }: { unit: string; can: OfficeAccess }) {
  const [id, open] = useQueryState("surat", parseAsString.withOptions({ history: "push" }));
  const [view, show] = useState<View>("outgoing");
  // The principal starts at what waits for a signature.
  const [filter, setFilter] = useState<Filter>(can.approve ? "submitted" : "all");
  if (id) return <LetterPage key={id} {...{ unit, can, id }} onBack={() => void open(null)} />;
  const tabs = (
    <Segmented<View>
      className="self-start"
      label={m.nav_letters()}
      value={view}
      onChange={show}
      options={[
        { value: "outgoing", label: m.ofc_outgoing() },
        { value: "incoming", label: m.ofc_incoming() },
      ]}
    />
  );
  if (view === "incoming") return <IncomingLetters unit={unit} canWrite={can.write} tabs={tabs} />;
  return (
    <Outgoing
      {...{ unit, tabs, filter }}
      canWrite={can.write}
      onFilter={setFilter}
      onOpen={(letter) => void open(letter)}
    />
  );
}

function Outgoing({
  unit,
  canWrite,
  tabs,
  filter,
  onFilter,
  onOpen,
}: {
  unit: string;
  canWrite: boolean;
  tabs: ReactNode;
  filter: Filter;
  onFilter: (filter: Filter) => void;
  onOpen: (id: string) => void;
}) {
  const client = useQueryClient();
  const list = usePrivateList();
  const [adding, add] = useState(false);
  const state = filter === "all" ? undefined : filter;
  const query = useQuery({
    queryKey: [...keys.letters(unit), filter, list.token],
    queryFn: () => officeApi.letters(unit, list.term, state, list.cursor),
    gcTime: 0,
  });
  const empty = query.data?.items.length === 0;
  const create = canWrite && (
    <Button variant="primary" onClick={() => add(true)}>
      <PlusIcon aria-hidden />
      {m.ofc_letter_add()}
    </Button>
  );
  const untouched = !list.term && filter === "all";
  return (
    <Page className="wrap-anywhere">
      <PageHeader
        title={m.nav_letters()}
        actions={
          <>
            {query.data && !empty && (
              <ExportMenu
                subject={m.ofc_outgoing().toLowerCase()}
                table={async () =>
                  letterTable(
                    await allPages((next) => officeApi.letters(unit, list.term, state, next)),
                  )
                }
              />
            )}
            {create}
          </>
        }
      />
      {tabs}
      <Block>
        <DirectoryCard<LetterLine>
          list={list}
          query={query}
          explain={errorMessage}
          placeholder={m.ofc_letters_search()}
          filters={
            <Select
              aria-label={m.ofc_state()}
              className="w-52"
              options={filterOptions()}
              value={filter}
              onValueChange={(value) => {
                onFilter(filters.find((known) => known === value) ?? "all");
                list.restart();
              }}
            />
          }
          empty={
            untouched
              ? { title: m.ofc_letters_empty(), description: m.ofc_letters_empty_hint() }
              : {
                  title:
                    !list.term && filter === "submitted" ? m.ofc_none_waiting() : m.ofc_no_match(),
                }
          }
        >
          {(items) => (
            <DataList
              columns={[
                { label: m.ofc_subject(), main: true },
                { label: m.ofc_to(), width: "w-52", hide: "@xl" },
                { label: m.ofc_number(), width: "w-32", hide: "@2xl" },
                { label: m.ofc_issued_on(), width: "w-36", hide: "@3xl" },
                { label: m.ofc_state(), width: "w-48", hide: "@xl" },
              ]}
              rows={items.map((one) => ({
                key: one.id,
                onClick: () => onOpen(one.id),
                cells: [
                  <span key="subject" className="flex min-w-0 flex-col items-start">
                    {one.subject}
                    <span className="font-normal text-muted-foreground @xl:hidden">
                      {toWhom(one)}
                    </span>
                    <span className="mt-1.5 @xl:hidden">
                      <StateBadge state={one.state} />
                    </span>
                  </span>,
                  toWhom(one),
                  one.number ?? "–",
                  one.issuedOn ? day(one.issuedOn) : "–",
                  <StateBadge key="state" state={one.state} />,
                ],
              }))}
            />
          )}
        </DirectoryCard>
      </Block>
      {adding && (
        <LetterSheet
          unit={unit}
          onSaved={(letter) => {
            void client.invalidateQueries({ queryKey: keys.letters(unit) });
            toast.success(m.ofc_letter_added());
            onOpen(letter.id);
          }}
          onClose={() => add(false)}
        />
      )}
    </Page>
  );
}
