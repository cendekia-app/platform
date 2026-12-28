import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Field } from "@cendekia/ui/components/field";
import { SearchSelect } from "@cendekia/ui/components/search-select";
import { XIcon } from "@phosphor-icons/react";

type Named = { id: string; name: string };

/** Names several people, one search after the other. */
export const NamesField = ({
  label,
  hint,
  people,
  picked,
  onChange,
}: {
  label: string;
  /** Shown while nobody is named. */
  hint: string;
  people: readonly Named[];
  picked: readonly Named[];
  onChange: (picked: Named[]) => void;
}) => (
  <div className="flex min-w-0 flex-col gap-2">
    <Field label={label} hint={picked.length === 0 && hint}>
      <SearchSelect
        // A new field after each name, so that it is empty again.
        key={picked.length}
        placeholder={m.cnt_staff_add()}
        onValueChange={(id) => {
          const added = people.find((one) => one.id === id);
          if (added) onChange([...picked, added]);
        }}
        options={people
          .filter(({ id }) => !picked.some((one) => one.id === id))
          .map(({ id, name }) => ({ value: id, label: name }))}
      />
    </Field>
    {picked.length > 0 && (
      <ul className="divide-y rounded-lg px-3 ring-hairline">
        {picked.map(({ id, name }) => (
          <li key={id} className="flex min-h-11 items-center justify-between gap-3 text-sm">
            <span className="min-w-0 wrap-anywhere">{name}</span>
            <Button
              size="icon"
              variant="ghost"
              className="shrink-0 pointer-coarse:size-11"
              aria-label={`${m.cnt_staff_remove()} ${name}`}
              onClick={() => onChange(picked.filter((one) => one.id !== id))}
            >
              <XIcon aria-hidden />
            </Button>
          </li>
        ))}
      </ul>
    )}
  </div>
);
