import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Field } from "@cendekia/ui/components/field";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { SearchSelect } from "@cendekia/ui/components/search-select";
import { PlusIcon } from "@phosphor-icons/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { type ReactNode, useState } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { AskDialog } from "~/components/forms/ask-dialog";
import { FormDialog } from "~/components/forms/form-sheet";
import { formText } from "~/lib/form-text";

import { ListState } from "./directory-card";

type Named = { id: string; name: string };
type Words = {
  page: string;
  card: string;
  about: string;
  add: string;
  none: string;
  noneHint: string;
  added: (name: string) => string;
  remove: string;
  removeAsk: (name: string) => string;
  removeAbout: (name: string) => string;
  removed: (name: string) => string;
};
type Props = {
  icon: ReactNode;
  words: Words;
  canWrite: boolean;
  queryKey: readonly unknown[];
  read: () => Promise<{ items: Named[] }>;
  /** Replaces everybody who is named. */
  write: (staff: string[]) => Promise<unknown>;
  staffOf: () => Promise<{ id: string; fullName: string }[]>;
};

/** Where the principal names the people who may open sensitive records, without opening one. */
export function NamedStaffPage({ icon, words, canWrite, queryKey, read, write, staffOf }: Props) {
  const client = useQueryClient();
  const [asked, ask] = useState<"add" | Named>();
  const query = useQuery({ queryKey, queryFn: read });
  const named = query.data?.items ?? [];
  const settle = (text: string) => {
    void client.invalidateQueries({ queryKey });
    toast.success(text);
    ask(undefined);
  };
  const add = canWrite && (
    <Button variant="primary" className="pointer-coarse:min-h-11" onClick={() => ask("add")}>
      <PlusIcon aria-hidden />
      {words.add}
    </Button>
  );
  return (
    <Page className="wrap-anywhere">
      <PageHeader title={words.page} actions={named.length > 0 && add} />
      <Block>
        <Card>
          <CardHeader icon={icon} title={words.card} />
          <ListState
            query={query}
            explain={errorMessage}
            empty={
              query.data && named.length === 0 ? (
                <EmptyState
                  title={words.none}
                  description={words.noneHint}
                  action={add || undefined}
                />
              ) : undefined
            }
          >
            {({ items }) => (
              <>
                <p className="px-4 pb-2 text-sm text-muted-foreground">{words.about}</p>
                <ul className="divide-y px-4 pb-1">
                  {items.map((person) => (
                    <li
                      key={person.id}
                      className="flex min-h-12 items-center justify-between gap-3 py-1.5"
                    >
                      <span className="min-w-0 text-sm font-medium">{person.name}</span>
                      {canWrite && (
                        <Button
                          className="shrink-0 pointer-coarse:min-h-11"
                          aria-label={`${words.remove} ${person.name}`}
                          onClick={() => ask(person)}
                        >
                          {words.remove}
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
        <AddPerson
          words={words}
          named={named}
          staffKey={[...queryKey, "staff"]}
          staffOf={staffOf}
          write={write}
          onSaved={(name) => settle(words.added(name))}
          onClose={() => ask(undefined)}
        />
      )}
      {typeof asked === "object" && (
        <AskDialog
          title={words.removeAsk(asked.name)}
          about={words.removeAbout(asked.name)}
          action={words.remove}
          send={() => write(named.filter(({ id }) => id !== asked.id).map(({ id }) => id))}
          onDone={() => settle(words.removed(asked.name))}
          onClose={() => ask(undefined)}
        />
      )}
    </Page>
  );
}

function AddPerson({
  words,
  named,
  staffKey,
  staffOf,
  write,
  onSaved,
  onClose,
}: {
  words: Words;
  named: readonly Named[];
  staffKey: readonly unknown[];
  staffOf: Props["staffOf"];
  write: Props["write"];
  onSaved: (name: string) => void;
  onClose: () => void;
}) {
  const staff = useQuery({ queryKey: staffKey, queryFn: staffOf });
  return (
    <FormDialog
      title={words.add}
      description={words.noneHint}
      submit={words.add}
      send={async (_, form) => {
        const added = formText(form, "staffId");
        await write([...named.map(({ id }) => id), added]);
        return staff.data?.find(({ id }) => id === added)?.fullName ?? "";
      }}
      onSaved={onSaved}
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
                  .filter(({ id }) => !named.some((person) => person.id === id))
                  .map(({ id, fullName }) => ({ value: id, label: fullName }))}
              />
            </Field>
          )}
        </ListState>
      )}
    </FormDialog>
  );
}
