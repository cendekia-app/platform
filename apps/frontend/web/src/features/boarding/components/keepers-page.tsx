import type { BoardingNamed } from "@cendekia/api-client/boarding";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Field } from "@cendekia/ui/components/field";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { SearchSelect } from "@cendekia/ui/components/search-select";
import { FirstAidKitIcon, PlusIcon } from "@phosphor-icons/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { AskDialog } from "~/components/forms/ask-dialog";
import { FormDialog } from "~/components/forms/form-sheet";
import { PickUnit } from "~/components/states/pick-unit";
import { formText } from "~/lib/form-text";

import { boardingApi, keys } from "../hooks/boarding-api";

/** Where the principal names who may open health records, without opening one (0063 BR-005). */
export function KeepersPage({ unit, canWrite }: { unit: string | null; canWrite: boolean }) {
  return unit ? (
    <Keepers key={unit} unit={unit} canWrite={canWrite} />
  ) : (
    <PickUnit title={m.nav_health_keepers()} />
  );
}

function Keepers({ unit, canWrite }: { unit: string; canWrite: boolean }) {
  const client = useQueryClient();
  const [asked, ask] = useState<"add" | BoardingNamed>();
  const query = useQuery({
    queryKey: keys.keepers(unit),
    queryFn: () => boardingApi.keepers(unit),
  });
  const keepers = query.data?.items ?? [];
  const settle = (text: string) => {
    void client.invalidateQueries({ queryKey: keys.keepers(unit) });
    toast.success(text);
    ask(undefined);
  };
  const add = canWrite && (
    <Button variant="primary" className="pointer-coarse:min-h-11" onClick={() => ask("add")}>
      <PlusIcon aria-hidden />
      {m.hpk_add()}
    </Button>
  );
  return (
    <Page className="wrap-anywhere">
      <PageHeader title={m.nav_health_keepers()} actions={keepers.length > 0 && add} />
      <Block>
        <Card>
          <CardHeader icon={<FirstAidKitIcon />} title={m.nav_health_post()} />
          <ListState
            query={query}
            explain={errorMessage}
            empty={
              query.data && keepers.length === 0 ? (
                <EmptyState
                  title={m.hpk_none()}
                  description={m.hpk_none_hint()}
                  action={add || undefined}
                />
              ) : undefined
            }
          >
            {({ items }) => (
              <>
                <p className="px-4 pb-2 text-sm text-muted-foreground">{m.hpk_about()}</p>
                <ul className="divide-y px-4 pb-1">
                  {items.map((keeper) => (
                    <li
                      key={keeper.id}
                      className="flex min-h-12 items-center justify-between gap-3 py-1.5"
                    >
                      <span className="min-w-0 text-sm font-medium">{keeper.name}</span>
                      {canWrite && (
                        <Button
                          className="shrink-0 pointer-coarse:min-h-11"
                          aria-label={`${m.hpk_remove()} ${keeper.name}`}
                          onClick={() => ask(keeper)}
                        >
                          {m.hpk_remove()}
                        </Button>
                      )}
                    </li>
                  ))}
                </ul>
              </>
            )}
          </ListState>
        </Card>
      </Block>
      {asked === "add" && (
        <AddKeeper unit={unit} keepers={keepers} onSaved={settle} onClose={() => ask(undefined)} />
      )}
      {typeof asked === "object" && (
        <AskDialog
          title={m.hpk_remove_ask({ name: asked.name })}
          about={m.hpk_remove_about({ name: asked.name })}
          action={m.hpk_remove()}
          send={() =>
            boardingApi.setKeepers(
              unit,
              keepers.filter(({ id }) => id !== asked.id).map(({ id }) => id),
            )
          }
          onDone={() => settle(m.hpk_removed({ name: asked.name }))}
          onClose={() => ask(undefined)}
        />
      )}
    </Page>
  );
}

function AddKeeper({
  unit,
  keepers,
  onSaved,
  onClose,
}: {
  unit: string;
  keepers: readonly BoardingNamed[];
  onSaved: (text: string) => void;
  onClose: () => void;
}) {
  const staff = useQuery({ queryKey: keys.staff(unit), queryFn: () => boardingApi.staff(unit) });
  return (
    <FormDialog
      title={m.hpk_add()}
      description={m.hpk_none_hint()}
      submit={m.hpk_add()}
      send={async (_, form) => {
        const added = formText(form, "staffId");
        await boardingApi.setKeepers(unit, [...keepers.map(({ id }) => id), added]);
        return staff.data?.find(({ id }) => id === added)?.fullName ?? "";
      }}
      onSaved={(name) => onSaved(m.hpk_added({ name }))}
      onClose={onClose}
    >
      {(errors, changed) => (
        <ListState query={staff} explain={errorMessage}>
          {(rows) => (
            <Field label={m.hpk_person()} error={errors.staffId}>
              <SearchSelect
                name="staffId"
                required
                placeholder={m.hpk_pick()}
                onValueChange={changed}
                options={rows
                  .filter(({ id }) => !keepers.some((keeper) => keeper.id === id))
                  .map(({ id, fullName }) => ({ value: id, label: fullName }))}
              />
            </Field>
          )}
        </ListState>
      )}
    </FormDialog>
  );
}
