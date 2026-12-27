import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";

type Found = { accountId: string; name: string; className: string | null; balance: number };

const shown = 8;

/** Finds one student by name or class, never from a list of the whole school. */
export function StudentSearch({
  ref,
  students,
  search,
  onSearch,
  onPick,
  error,
}: {
  ref: React.Ref<HTMLInputElement>;
  students: Found[];
  search: string;
  onSearch: (value: string) => void;
  onPick: (accountId: string) => void;
  error: string | undefined;
}) {
  const query = search.trim().toLowerCase();
  const matches = students.filter((item) =>
    `${item.name} ${item.className ?? ""}`.toLowerCase().includes(query),
  );
  return (
    <div className="flex flex-col gap-2">
      <Field label={m.withdrawal_search_student()} error={error}>
        <Input
          ref={ref}
          type="search"
          autoComplete="off"
          value={search}
          onChange={(event) => onSearch(event.target.value)}
        />
      </Field>
      {query &&
        (matches.length ? (
          <ul className="divide-y rounded-lg border">
            {matches.slice(0, shown).map((item) => (
              <li key={item.accountId}>
                <button
                  type="button"
                  className="flex min-h-11 w-full items-center justify-between gap-3 px-3 py-2 text-left outline-none hover:bg-subtle focus-visible:shadow-focus"
                  onClick={() => onPick(item.accountId)}
                >
                  <span className="min-w-0">
                    <span className="block font-medium">{item.name}</span>
                    <span className="block text-xs text-muted-foreground">{item.className}</span>
                  </span>
                  <span className="text-sm tabular">{formatRupiah(item.balance)}</span>
                </button>
              </li>
            ))}
          </ul>
        ) : (
          <p className="text-sm text-muted-foreground">{m.withdrawal_search_none()}</p>
        ))}
      {query && matches.length > shown && (
        <p className="text-xs text-muted-foreground">
          {m.withdrawal_search_more({ count: matches.length })}
        </p>
      )}
    </div>
  );
}
