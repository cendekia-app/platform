import { FirstAssignmentPosition } from "@cendekia/api-client/people";
import { m } from "@cendekia/i18n/messages";
import { ActionDock } from "@cendekia/ui/components/action-dock";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { DataList, NameCell, type DataColumn } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Select } from "@cendekia/ui/components/select";
import { Tags } from "@cendekia/ui/components/tag";
import { Toolbar } from "@cendekia/ui/components/toolbar";
import { MagnifyingGlassIcon, UserPlusIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";

import { ExportList } from "~/components/data-transfer/export-list";
import { ListState } from "~/components/directory/directory-card";
import { PageMessage } from "~/components/states/page-message";
import { positions } from "~/lib/positions";
import { useRepositories } from "~/providers/repositories";

import { staffProblem, type StaffPermissions } from "../model/staff";
import type { StaffRepository } from "../model/staff-repository";
import { StaffEditor, type Editor } from "./staff-editor";

type Person = Awaited<ReturnType<StaffRepository["list"]>>[number];

export function StaffPage({
  unit,
  can,
  opened,
}: {
  unit: string | null;
  can: StaffPermissions;
  /** The person to show on arrival, from the search box. */
  opened?: { id?: string; name?: string };
}) {
  const [editor, setEditor] = useState<Editor | undefined>(
    can.read && opened?.id
      ? { kind: "detail", id: opened.id, fullName: opened.name ?? m.nav_staff() }
      : undefined,
  );
  if (!unit)
    return (
      <Page>
        <PageHeader title={m.nav_staff()} />
        <Block>
          <PageMessage>{m.staff_choose()}</PageMessage>
        </Block>
      </Page>
    );
  const actions = actionsOf(can, setEditor);
  return (
    <Page>
      <PageHeader
        title={m.nav_staff()}
        actions={actions && <span className="contents max-sm:hidden">{actions}</span>}
      />
      <Block>
        {can.list ? (
          <Directory key={unit} unit={unit} open={can.read ? setEditor : undefined} />
        ) : (
          <PageMessage alert>{m.period_denied()}</PageMessage>
        )}
      </Block>
      {actions && <ActionDock>{actions}</ActionDock>}
      {editor && (
        <StaffEditor
          unit={unit}
          can={can}
          editor={editor}
          close={(saved) => {
            setEditor(undefined);
            if (saved) toast.success(m.staff_saved());
          }}
        />
      )}
    </Page>
  );
}

/** Finding somebody the foundation already knows, or adding a new person. */
function actionsOf(can: StaffPermissions, open: (editor: Editor) => void) {
  const find = can.match && can.assign;
  if (!can.create && !find) return null;
  return (
    <>
      {find && (
        <Button onClick={() => open({ kind: "match" })}>
          <MagnifyingGlassIcon aria-hidden />
          {m.staff_find()}
        </Button>
      )}
      {can.create && (
        <Button variant="primary" onClick={() => open({ kind: "create" })}>
          <UserPlusIcon aria-hidden />
          {m.staff_add()}
        </Button>
      )}
    </>
  );
}

const columns: DataColumn[] = [
  { label: m.staff_name(), main: true },
  { label: m.staff_position(), width: "w-28 @sm:w-64", strong: true },
];
const any = "all";

function Directory({ unit, open }: { unit: string; open?: (editor: Editor) => void }) {
  const { staff } = useRepositories();
  const [search, setSearch] = useState("");
  const [position, setPosition] = useState(any);
  const query = useQuery({
    queryKey: ["staff", unit],
    queryFn: () => staff!.list(unit),
    gcTime: 0,
  });
  const term = search.trim().toLocaleLowerCase("id-ID");
  const shown = (query.data ?? []).filter(
    (row) =>
      row.fullName.toLocaleLowerCase("id-ID").includes(term) &&
      (position === any || row.positions.some((held) => held === position)),
  );
  return (
    <Card>
      <Toolbar
        inset
        search={search}
        onSearch={setSearch}
        placeholder={m.staff_search()}
        filters={
          <>
            <Select
              aria-label={m.staff_position()}
              className="w-48"
              value={position}
              onValueChange={setPosition}
              options={[
                { value: any, label: m.staff_all_positions() },
                ...Object.values(FirstAssignmentPosition).map((value) => ({
                  value,
                  label: positions[value](),
                })),
              ]}
            />
            <ExportList
              source="people.staff"
              filters={{ q: term, position: position === any ? "" : position }}
            />
          </>
        }
      />
      <ListState
        query={query}
        explain={staffProblem}
        empty={
          query.data && !shown.length ? (
            <EmptyState title={query.data.length ? m.staff_no_match() : m.staff_empty()} />
          ) : undefined
        }
      >
        {() => (
          <DataList
            columns={columns}
            rows={shown.map((row) => ({
              key: row.id,
              cells: cells(row),
              onClick: open && (() => open({ kind: "detail", id: row.id, fullName: row.fullName })),
            }))}
          />
        )}
      </ListState>
    </Card>
  );
}

const cells = (row: Person) => [
  <NameCell key="name" name={row.fullName} />,
  row.positions.length ? (
    <Tags key="positions" className="mt-0" items={row.positions.map((held) => positions[held]())} />
  ) : (
    <Badge key="positions">{m.staff_inactive()}</Badge>
  ),
];
