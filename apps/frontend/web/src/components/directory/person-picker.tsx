import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { useQuery } from "@tanstack/react-query";

import { errorMessage } from "~/api/errors";

import { usePrivateList } from "./use-private-list";

export type Found = { id: string; name: string; note?: string };

/** Finds one person by name on the server, so the form never holds the whole school. */
export function PersonPicker({
  source,
  find,
  label,
  placeholder,
  picked,
  onPick,
  error,
  required = true,
}: {
  /** Tells one list of people from another in the cache. */
  source: readonly string[];
  find: (term: string) => Promise<Found[]>;
  label: string;
  placeholder: string;
  picked?: Found;
  onPick: (person: Found | undefined) => void;
  error?: string;
  /** False where people are added to a list one by one, so an empty search never blocks the form. */
  required?: boolean;
}) {
  const list = usePrivateList();
  const found = useQuery({
    queryKey: ["person-picker", ...source, list.token],
    queryFn: () => find(list.term),
    enabled: list.term !== "" && !picked,
    gcTime: 0,
  });
  if (picked)
    return (
      <div className="flex flex-col gap-1.5">
        <span className="text-sm font-medium">{label}</span>
        <div className="flex min-h-11 items-center gap-3 rounded-lg border bg-subtle px-3 py-1.5">
          <span className="min-w-0 flex-1 truncate text-sm font-medium">{picked.name}</span>
          <Button type="button" variant="ghost" onClick={() => onPick(undefined)}>
            {m.privacy_change_person()}
          </Button>
        </div>
      </div>
    );
  return (
    <div className="flex flex-col gap-2">
      <Field label={label} error={error}>
        <Input
          ref={required ? mustPick : undefined}
          name="subject"
          type="search"
          required={required}
          autoComplete="off"
          placeholder={placeholder}
          title={m.privacy_pick_result()}
          value={list.text}
          onChange={(event) => list.type(event.target.value)}
          onKeyDown={(event) => {
            if (event.key !== "Enter") return;
            event.preventDefault();
            list.submit();
          }}
        />
      </Field>
      {found.isError ? (
        <p role="alert" className="text-sm text-destructive-ink">
          {errorMessage(found.error)}
        </p>
      ) : list.tooShort ? (
        <p className="text-sm text-muted-foreground">{m.enrol_short()}</p>
      ) : (
        list.term !== "" &&
        (found.data?.length === 0 ? (
          <output className="text-sm text-muted-foreground">{m.search_select_none()}</output>
        ) : (
          found.data && (
            <ul className="divide-y overflow-hidden rounded-lg border">
              {found.data.map((person) => (
                <li key={person.id}>
                  <button
                    type="button"
                    className="flex min-h-11 w-full items-center justify-between gap-3 px-3 py-2 text-left text-sm transition-colors outline-none focus-visible:shadow-focus active:bg-muted pointer-fine:hover:bg-subtle"
                    onClick={() => onPick(person)}
                  >
                    <span className="min-w-0 truncate font-medium">{person.name}</span>
                    {person.note && (
                      <span className="shrink-0 text-muted-foreground tabular">{person.note}</span>
                    )}
                  </button>
                </li>
              ))}
            </ul>
          )
        ))
      )}
    </div>
  );
}

/** Typing a name is not choosing a person: the form stays incomplete until a result is picked. */
function mustPick(input: HTMLInputElement | null) {
  input?.setCustomValidity("pick");
}
