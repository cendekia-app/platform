import { ApiError } from "@cendekia/api-client";
import type { Graduate, Graduation } from "@cendekia/api-client/administration";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { Input } from "@cendekia/ui/components/input";
import { cn } from "@cendekia/ui/lib/utils";
import { CertificateIcon, DownloadSimpleIcon } from "@phosphor-icons/react";
import { useMutation } from "@tanstack/react-query";
import { useCallback, useEffect, useEffectEvent, useState } from "react";

import { PasteTableSheet } from "~/components/data-transfer/paste-table-sheet";
import { SaveBar } from "~/components/forms/save-bar";
import { useCellKeys } from "~/hooks/use-cell-keys";

import { officeApi } from "../hooks/office-api";
import { graduatesOf } from "../model/graduation";
import { readDiplomas } from "../model/marks";

/** Numbers that were typed and are still to save, by pupil. */
type Typed = Readonly<Record<string, string>>;

/** The national number of every diploma, typed or brought in from the ministry's list. */
export function DiplomasCard({
  unit,
  g,
  canWrite,
  onDirty,
  onSaved,
  onReload,
}: {
  unit: string;
  g: Graduation;
  canWrite: boolean;
  onDirty: (dirty: boolean) => void;
  onSaved: (g: Graduation) => void;
  onReload: () => void;
}) {
  const graduates = graduatesOf(g);
  const [typed, type] = useState<Typed>({});
  const [importing, bring] = useState(false);
  const changed = graduates
    .map(({ pupil, diplomaNumber = "" }) => ({
      studentId: pupil.id,
      number: (typed[pupil.id] ?? diplomaNumber).trim(),
      before: diplomaNumber,
    }))
    .filter(({ number, before }) => number !== before);
  const save = useMutation({
    gcTime: 0,
    mutationFn: () =>
      officeApi.saveDiplomas(
        unit,
        g,
        changed.map(({ studentId, number }) => ({ studentId, number })),
      ),
    onSuccess: (next) => {
      type({});
      onSaved(next);
    },
    onError: (error) => {
      if (error instanceof ApiError && error.status === 412) onReload();
    },
  });
  const dirty = changed.length > 0;
  const tell = useEffectEvent(onDirty);
  useEffect(() => tell(dirty), [dirty]);
  const change = (next: Typed) => {
    if (save.isError) save.reset();
    type(next);
  };
  const read = useCallback(
    (text: string) => {
      const found = readDiplomas(text, graduates);
      if (!found) return undefined;
      const count = Object.keys(found.numbers).length;
      return {
        ...(count ? { value: found.numbers } : {}),
        summary: m.ofc_diplomas_found({ count: formatNumber(count) }),
        unknown: found.unknown,
      };
    },
    [graduates],
  );
  return (
    <>
      <Card>
        <CardHeader
          title={m.ofc_diploma()}
          icon={<CertificateIcon />}
          actions={
            canWrite && (
              <Button onClick={() => bring(true)}>
                <DownloadSimpleIcon aria-hidden />
                {m.ofc_import()}
              </Button>
            )
          }
        />
        <Numbers {...{ graduates, typed, canWrite }} onChange={change} />
      </Card>
      {(dirty || save.isError) && (
        <SaveBar
          action={m.ofc_save()}
          work={{
            changes: changed.length,
            failure: save.error,
            stale: save.error instanceof ApiError && save.error.status === 412,
            saving: save.isPending,
            undo: () => change({}),
            save: () => save.mutate(),
          }}
        />
      )}
      {importing && (
        <PasteTableSheet
          title={m.ofc_diplomas_import()}
          example={m.ofc_diplomas_example()}
          hint={m.ofc_diplomas_hint()}
          noHeader={m.ofc_diplomas_no_header()}
          read={read}
          onBring={(numbers) => {
            change({ ...typed, ...numbers });
            bring(false);
          }}
          onClose={() => bring(false)}
        />
      )}
    </>
  );
}

function Numbers({
  graduates,
  typed,
  canWrite,
  onChange,
}: {
  graduates: readonly Graduate[];
  typed: Typed;
  canWrite: boolean;
  onChange: (next: Typed) => void;
}) {
  const { table, move } = useCellKeys(graduates.length, 1);
  return (
    <table ref={table} className="w-full text-sm">
      <thead className="max-sm:sr-only">
        <tr className="text-left text-xs text-muted-foreground *:border-b *:px-4 *:py-2.5 *:font-medium">
          <th scope="col">{m.aff_pupil()}</th>
          <th scope="col" className="w-28 max-sm:hidden">
            {m.pupil_class()}
          </th>
          <th scope="col" className="w-1/2">
            {m.ofc_diploma()}
          </th>
        </tr>
      </thead>
      <tbody className="divide-y">
        {graduates.map(({ pupil, diplomaNumber = "" }, row) => (
          <tr key={pupil.id} className="*:px-4 *:py-1.5 max-sm:block max-sm:py-1.5 max-sm:*:block">
            <th scope="row" className="text-left font-medium">
              {pupil.name}
            </th>
            <td className="text-muted-foreground max-sm:hidden!">{pupil.className}</td>
            <td>
              {canWrite ? (
                <Input
                  data-cell={`${row}:0`}
                  aria-label={m.ofc_diploma_of({ name: pupil.name })}
                  autoComplete="off"
                  maxLength={50}
                  className={cn(
                    "w-full tabular",
                    typed[pupil.id] !== undefined &&
                      typed[pupil.id]?.trim() !== diplomaNumber &&
                      "bg-primary-soft/60",
                  )}
                  value={typed[pupil.id] ?? diplomaNumber}
                  onKeyDown={move}
                  onChange={(event) => onChange({ ...typed, [pupil.id]: event.target.value })}
                />
              ) : (
                <span className="tabular">{diplomaNumber || "–"}</span>
              )}
            </td>
          </tr>
        ))}
      </tbody>
    </table>
  );
}
