import { m } from "@cendekia/i18n/messages";
import { Field } from "@cendekia/ui/components/field";
import { Segmented } from "@cendekia/ui/components/segmented";
import { Select } from "@cendekia/ui/components/select";
import { XIcon } from "@phosphor-icons/react";
import { useRef, useState } from "react";

import { StudentSearch } from "~/components/desk/student-search";

import type { DeductionAccount } from "../model/deduction-repository";

export type Target =
  | { kind: "class"; classId: string }
  | { kind: "students"; accountIds: readonly string[] };

/** The classes that hold savings, in class order ("2A" before "10A"), with how many students each has. */
function classesOf(accounts: DeductionAccount[]) {
  const classes = new Map<string, { value: string; label: string; count: number }>();
  for (const account of accounts) {
    if (!account.classId || !account.className) continue;
    const found = classes.get(account.classId);
    if (found) found.count += 1;
    else
      classes.set(account.classId, { value: account.classId, label: account.className, count: 1 });
  }
  return [...classes.values()]
    .toSorted((a, b) => a.label.localeCompare(b.label, "id", { numeric: true }))
    .map(({ value, label, count }) => ({
      value,
      label,
      hint: m.deduction_student_count({ count }),
    }));
}

export function TargetPicker({
  accounts,
  target,
  error,
  onChange,
}: {
  accounts: DeductionAccount[];
  target: Target;
  error: string | undefined;
  onChange: (target: Target) => void;
}) {
  return (
    <div className="flex flex-col gap-3">
      <Field label={m.deduction_form_target()}>
        <Segmented
          label={m.deduction_form_target()}
          value={target.kind}
          onChange={(kind) =>
            onChange(kind === "class" ? { kind, classId: "" } : { kind, accountIds: [] })
          }
          options={[
            { value: "class", label: m.deduction_form_target_class() },
            { value: "students", label: m.deduction_form_target_student() },
          ]}
        />
      </Field>
      {target.kind === "class" ? (
        <Field label={m.deduction_form_class()} error={error}>
          <Select
            value={target.classId || undefined}
            placeholder={m.deduction_pick_class()}
            onValueChange={(classId) => onChange({ kind: "class", classId })}
            options={classesOf(accounts)}
          />
        </Field>
      ) : (
        <Students accounts={accounts} ids={target.accountIds} error={error} onChange={onChange} />
      )}
    </div>
  );
}

function Students({
  accounts,
  ids,
  error,
  onChange,
}: {
  accounts: DeductionAccount[];
  ids: readonly string[];
  error: string | undefined;
  onChange: (target: Target) => void;
}) {
  const [search, setSearch] = useState("");
  const input = useRef<HTMLInputElement>(null);
  const set = (accountIds: string[]) => onChange({ kind: "students", accountIds });
  const picked = ids.flatMap((id) => accounts.filter((item) => item.accountId === id));
  return (
    <div className="flex flex-col gap-3">
      <StudentSearch
        ref={input}
        students={accounts.filter(
          (item) => item.status === "active" && !ids.includes(item.accountId),
        )}
        search={search}
        onSearch={setSearch}
        onPick={(id) => {
          set([...ids, id]);
          setSearch("");
          input.current?.focus();
        }}
        error={error}
      />
      {picked.length > 0 && (
        <ul aria-label={m.deduction_picked()} className="flex flex-wrap gap-2">
          {picked.map((item) => (
            <li key={item.accountId}>
              <button
                type="button"
                onClick={() => set(ids.filter((id) => id !== item.accountId))}
                aria-label={m.deduction_remove_student({ name: item.name })}
                className="inline-flex min-h-9 items-center gap-1.5 rounded-full bg-muted px-3 text-sm outline-none hover:bg-subtle focus-visible:shadow-focus pointer-coarse:min-h-11"
              >
                {item.name}
                <XIcon className="size-3.5 text-muted-foreground" aria-hidden />
              </button>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
