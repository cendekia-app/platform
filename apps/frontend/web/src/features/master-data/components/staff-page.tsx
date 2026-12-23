import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardBody } from "@cendekia/ui/components/card";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { Block, Page, PageHeader } from "~/components/page/page";
import { PageMessage } from "~/components/states/page-message";
import { useRepositories } from "~/providers/repositories";

import { positions, staffProblem, type StaffPermissions } from "../model/staff";
import type { StaffRepository } from "../model/staff-repository";
import { row } from "./group-editor";
import { StaffEditor, type Editor } from "./staff-editor";

export function StaffPage({ unit, can }: { unit: string | null; can: StaffPermissions }) {
  return (
    <Page>
      <PageHeader title={m.nav_staff()} />
      <Block className="flex flex-col gap-4">
        {unit ? <Directory unit={unit} can={can} /> : <PageMessage>{m.staff_choose()}</PageMessage>}
      </Block>
    </Page>
  );
}

function Directory({ unit, can }: { unit: string; can: StaffPermissions }) {
  const [editor, setEditor] = useState<Editor>();
  const [saved, setSaved] = useState(false);
  function open(next: Editor) {
    setSaved(false);
    setEditor(next);
  }
  const { staff } = useRepositories();
  const list = useQuery({
    queryKey: ["staff", unit],
    queryFn: () => staff!.list(unit),
    enabled: can.list,
    gcTime: 0,
  });
  return (
    <>
      <div className="flex flex-wrap gap-2">
        {can.create && <Button onClick={() => open({ kind: "create" })}>{m.staff_add()}</Button>}
        {can.match && can.assign && (
          <Button variant="secondary" onClick={() => open({ kind: "match" })}>
            {m.staff_find()}
          </Button>
        )}
      </div>
      {saved && <output>{m.staff_saved()}</output>}
      {!can.list ? (
        <PageMessage>{m.period_denied()}</PageMessage>
      ) : list.isPending ? (
        <output>{m.staff_loading()}</output>
      ) : list.isError ? (
        <div role="alert">
          {staffProblem(list.error)}{" "}
          <Button onClick={() => void list.refetch()}>{m.staff_retry()}</Button>
        </div>
      ) : (
        <StaffCards rows={list.data} manage={can.read ? open : undefined} />
      )}
      {editor && (
        <StaffEditor
          unit={unit}
          can={can}
          editor={editor}
          close={(success) => {
            setEditor(undefined);
            setSaved(success);
          }}
        />
      )}
    </>
  );
}

function StaffCards({
  rows,
  manage,
}: {
  rows: Awaited<ReturnType<StaffRepository["list"]>>;
  manage: ((editor: Editor) => void) | undefined;
}) {
  if (!rows.length) return <PageMessage>{m.staff_empty()}</PageMessage>;
  return (
    <Card>
      <CardBody>
        <ul className="min-w-0 divide-y">
          {rows.map(({ id, fullName, positions: active }) => (
            <li key={id} className={`${row} py-3`}>
              <div className="min-w-0 break-words">
                <h2 className="font-semibold">{fullName}</h2>
                <p>{active.map((p) => positions[p]()).join(", ") || m.staff_inactive()}</p>
              </div>
              {manage && (
                <Button
                  variant="secondary"
                  aria-label={m.staff_manage({ name: fullName })}
                  onClick={() => manage({ kind: "detail", id, fullName })}
                >
                  {m.staff_position()}
                </Button>
              )}
            </li>
          ))}
        </ul>
      </CardBody>
    </Card>
  );
}
