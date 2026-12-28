import type { CoopMember } from "@cendekia/api-client/coop";
import { formatNumber, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { BulkBar } from "@cendekia/ui/components/bulk-bar";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardFooter } from "@cendekia/ui/components/card";
import { type DataColumn, DataList } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { FigureStrip } from "@cendekia/ui/components/figure-strip";
import { Block } from "@cendekia/ui/components/page";
import { Select } from "@cendekia/ui/components/select";
import { Toolbar } from "@cendekia/ui/components/toolbar";
import { PiggyBankIcon, PlusIcon, SlidersHorizontalIcon, UsersIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { sumRupiah } from "~/lib/rupiah";

import { coopApi, keys } from "../hooks/coop-api";
import type { TabProps } from "./coop-page";
import { JoinDialog } from "./join-dialog";
import { MemberSheet } from "./member-sheet";
import { RulesDialog } from "./rules-dialog";
import { SavingsDialog } from "./savings-dialog";

const shownAtOnce = 50;
const nobody: ReadonlySet<string> = new Set();
type Group = "all" | "unpaid" | "staff" | "pupils";
const inGroup: Record<Group, (member: CoopMember) => boolean> = {
  all: () => true,
  unpaid: ({ paidRegular }) => !paidRegular,
  staff: ({ pupil }) => !pupil,
  pupils: ({ pupil }) => pupil,
};
const savedBy = ({ savings }: CoopMember) => savings.entry + savings.regular + savings.voluntary;

const columns: DataColumn[] = [
  { label: m.cps_member(), main: true },
  { label: m.cps_this_month(), width: "w-40", hide: "@2xl" },
  { label: m.cps_bought(), width: "w-36", align: "right", hide: "@3xl" },
  { label: m.cop_savings(), width: "w-32", align: "right", strong: true },
];

const cellsOf = (one: CoopMember, own?: string) => [
  <span key="name" className="flex min-w-0 flex-col gap-0.5">
    <span className="wrap-anywhere">
      {one.id === own ? m.cnt_mine({ name: one.name }) : one.name}
    </span>
    <span className="font-normal text-muted-foreground">
      {m.cps_number_of({
        number: formatNumber(one.number),
        who: one.pupil ? one.className : m.cps_staff(),
      })}
    </span>
  </span>,
  <Badge key="paid" tone={one.paidRegular ? "success" : "neutral"}>
    {one.paidRegular ? m.cps_paid() : m.cps_unpaid()}
  </Badge>,
  formatRupiah(one.bought),
  formatRupiah(savedBy(one)),
];

const Figures = ({ members }: { members: readonly CoopMember[] }) => (
  <FigureStrip
    items={[
      { label: m.cps_members(), value: formatNumber(members.length), icon: <UsersIcon /> },
      {
        label: m.cop_savings(),
        value: formatRupiah(sumRupiah(members.map(savedBy))),
        icon: <PiggyBankIcon />,
      },
    ]}
  />
);

function MembersToolbar({
  search,
  onSearch,
  group,
  onGroup,
  canSetRules,
  officer,
  onAsk,
}: {
  search: string;
  onSearch: (search: string) => void;
  group: Group;
  onGroup: (group: Group) => void;
  canSetRules: boolean;
  officer: boolean;
  onAsk: (form: "rules" | "join") => void;
}) {
  return (
    <div className="border-b">
      <Toolbar
        inset
        search={search}
        onSearch={onSearch}
        placeholder={m.cps_find_member()}
        filters={
          <Select
            aria-label={m.cps_group()}
            value={group}
            onValueChange={(next) => onGroup(next as Group)}
            options={[
              { value: "all", label: m.cps_group_all() },
              { value: "unpaid", label: m.cps_group_unpaid() },
              { value: "staff", label: m.cps_group_staff() },
              { value: "pupils", label: m.cps_group_pupils() },
            ]}
          />
        }
        actions={
          <>
            {canSetRules && (
              <Button className="pointer-coarse:min-h-11" onClick={() => onAsk("rules")}>
                <SlidersHorizontalIcon aria-hidden />
                {m.cnt_rules()}
              </Button>
            )}
            {officer && (
              <Button className="pointer-coarse:min-h-11" onClick={() => onAsk("join")}>
                <PlusIcon aria-hidden />
                {m.cps_join()}
              </Button>
            )}
          </>
        }
      />
    </div>
  );
}

const PickedBar = ({
  count,
  onClear,
  onSave,
}: {
  count: number;
  onClear: () => void;
  onSave: () => void;
}) => (
  <BulkBar
    count={count}
    noun={m.cps_picked()}
    onClear={onClear}
    actions={
      <Button size="sm" variant="primary" className="pointer-coarse:min-h-11" onClick={onSave}>
        {m.cps_save_in()}
      </Button>
    }
  />
);

/** Who saved what. Several can be ticked and get the same saving (0071 UX-003). */
export function MembersTab({
  unit,
  officer,
  onSaved,
  canSetRules,
  own,
}: TabProps & {
  canSetRules: boolean;
  /** The membership of the person on this screen. */
  own?: string;
}) {
  const query = useQuery({ queryKey: keys.members(unit), queryFn: () => coopApi.members(unit) });
  const [search, setSearch] = useState("");
  const [group, setGroup] = useState<Group>("all");
  const [shown, show] = useState(shownAtOnce);
  const [picked, pick] = useState(nobody);
  const [opened, open] = useState<string>();
  const [asked, ask] = useState<"join" | "rules" | "savings">();
  const close = () => ask(undefined);
  const settle = (text: string) => {
    onSaved(text);
    close();
  };
  const members = query.data?.items ?? [];
  const wanted = search.trim().toLowerCase();
  const found = members.filter(
    (one) =>
      inGroup[group](one) &&
      `${one.number} ${one.name} ${one.className}`.toLowerCase().includes(wanted),
  );
  return (
    <>
      <Block>
        <Figures members={members} />
      </Block>
      <Block>
        <Card>
          <MembersToolbar
            search={search}
            onSearch={setSearch}
            group={group}
            onGroup={setGroup}
            canSetRules={canSetRules}
            officer={officer}
            onAsk={ask}
          />
          <ListState
            query={query}
            explain={errorMessage}
            empty={
              members.length === 0 &&
              query.isSuccess && (
                <EmptyState title={m.cps_members_none()} description={m.cps_members_none_hint()} />
              )
            }
          >
            {() =>
              found.length === 0 ? (
                <EmptyState title={m.teller_not_found()} />
              ) : (
                <DataList
                  columns={columns}
                  selected={officer ? new Set(picked) : undefined}
                  onSelect={officer ? pick : undefined}
                  rows={found.slice(0, shown).map((one) => ({
                    key: one.id,
                    onClick: () => open(one.id),
                    cells: cellsOf(one, own),
                  }))}
                />
              )
            }
          </ListState>
          {found.length > shown && (
            <CardFooter>
              <Button
                className="pointer-coarse:min-h-11"
                onClick={() => show((before) => before + shownAtOnce)}
              >
                {m.deposit_more()}
              </Button>
            </CardFooter>
          )}
          <PickedBar
            count={picked.size}
            onClear={() => pick(nobody)}
            onSave={() => ask("savings")}
          />
        </Card>
      </Block>
      {opened && (
        <MemberSheet
          unit={unit}
          id={opened}
          officer={officer}
          onSaved={onSaved}
          onClose={() => open(undefined)}
        />
      )}
      {asked === "join" && <JoinDialog unit={unit} onSaved={settle} onClose={close} />}
      {asked === "rules" && <RulesDialog unit={unit} onSaved={settle} onClose={close} />}
      {asked === "savings" && (
        <SavingsDialog
          unit={unit}
          way="in"
          members={members.filter(({ id }) => picked.has(id))}
          onSaved={(text) => {
            pick(nobody);
            settle(text);
          }}
          onClose={close}
        />
      )}
    </>
  );
}
