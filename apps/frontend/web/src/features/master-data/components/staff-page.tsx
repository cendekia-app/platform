import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardBody } from "@cendekia/ui/components/card";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { Block, Page, PageHeader } from "~/components/page/page";
import { useRepositories } from "~/providers/repositories";

import { positions, staffProblem, type StaffPermissions } from "../model/staff";
import type { StaffRepository } from "../model/staff-repository";
import { row } from "./group-editor";
import { StaffEditor, type Editor } from "./staff-editor";

export function StaffPage({ unit, can }: { unit: string | null; can: StaffPermissions }) {
  return (
    <Page>
      <PageHeader title={m.nav_staff()} />
      <Block className="grid gap-4">
        {unit ? <Directory unit={unit} can={can} /> : <p>{m.staff_choose()}</p>}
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
        <p>{m.period_denied()}</p>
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
  if (!rows.length) return <p>{m.staff_empty()}</p>;
  return (
    <ul className="grid min-w-0 gap-3">
      {rows.map(({ id, fullName, positions: active }) => (
        <li key={id}>
          <Card>
            <CardBody className={row}>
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
            </CardBody>
          </Card>
        </li>
      ))}
    </ul>
  );
}
