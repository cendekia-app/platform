import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { NameCell } from "@cendekia/ui/components/data-list";
import {
  Dialog,
  DialogBody,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@cendekia/ui/components/dialog";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { ListError, ListLoading } from "@cendekia/ui/components/list-state";
import {
  keepPreviousData,
  useMutation,
  useQuery,
  useQueryClient,
  type UseQueryResult,
} from "@tanstack/react-query";
import { useDeferredValue, useRef, useState } from "react";
import { toast } from "sonner";

import type { AccountCommands } from "../model/live-actions";
import type { LookupAccount } from "../model/savings-accounts-repository";
import { AccountStatusBadge } from "./account-status-badge";

type Student = { id: string; name: string; nis?: string };

const focus = (input: HTMLInputElement | null) => input?.focus();

/** Opens an account for a student found by name; a student who already has one leads to that account instead. */
export function OpenAccount({
  commands,
  unitId,
  accounts,
  onOpen,
  onClose,
}: {
  commands: AccountCommands;
  unitId?: string;
  accounts: LookupAccount[];
  onOpen: (account: LookupAccount) => void;
  onClose: () => void;
}) {
  const client = useQueryClient();
  const [search, setSearch] = useState("");
  const [picked, setPicked] = useState<Student>();
  const key = useRef("");
  const term = useDeferredValue(search.trim());
  const students = useQuery({
    queryKey: ["savings-accounts", "students", unitId, term],
    queryFn: () => commands.students(term, unitId),
    enabled: term.length >= 2,
    placeholderData: keepPreviousData,
  });
  const create = useMutation({
    mutationFn: (student: Student) => commands.create(student.id, unitId, key.current),
    onSuccess: (id, student) => {
      toast.success(m.savings_accounts_opened(), { description: student.name });
      void client.invalidateQueries({ queryKey: ["savings-accounts", "live"] });
      onOpen({
        id,
        nis: student.id,
        name: student.name,
        classCode: "—",
        balance: 0,
        spent: 0,
        last: "—",
        canteenLimit: 0,
      });
    },
  });
  const existing = (student: Student) =>
    accounts.find(
      (account) => account.detail?.studentId === student.id && account.status !== "closed",
    );
  return (
    <Dialog open onOpenChange={(open) => !open && !create.isPending && onClose()}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>{m.savings_accounts_new()}</DialogTitle>
          <DialogDescription>
            {picked
              ? m.savings_accounts_new_confirm({ name: picked.name })
              : m.savings_accounts_new_hint()}
          </DialogDescription>
        </DialogHeader>
        {!picked && (
          <DialogBody className="flex min-h-64 flex-col gap-2">
            <Field label={m.savings_accounts_pupil()}>
              <Input
                ref={focus}
                type="search"
                autoComplete="off"
                value={search}
                onChange={(event) => setSearch(event.target.value)}
              />
            </Field>
            {term.length >= 2 && (
              <Students
                query={students}
                term={term}
                accountOf={existing}
                onOpen={onOpen}
                onPick={(student) => {
                  key.current = crypto.randomUUID();
                  setPicked(student);
                }}
              />
            )}
          </DialogBody>
        )}
        <DialogFooter>
          <Button
            variant="ghost"
            disabled={create.isPending}
            onClick={() => (picked ? setPicked(undefined) : onClose())}
          >
            {picked ? m.savings_accounts_other_student() : m.savings_accounts_cancel()}
          </Button>
          {picked && (
            <Button
              variant="primary"
              loading={create.isPending}
              onClick={() => create.mutate(picked)}
            >
              {m.savings_accounts_new()}
            </Button>
          )}
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}

/** The students found, each with the account they already have. */
function Students({
  query,
  term,
  accountOf,
  onOpen,
  onPick,
}: {
  query: UseQueryResult<Student[]>;
  term: string;
  accountOf: (student: Student) => LookupAccount | undefined;
  onOpen: (account: LookupAccount) => void;
  onPick: (student: Student) => void;
}) {
  return query.isError ? (
    <ListError onRetry={() => void query.refetch()} />
  ) : !query.data ? (
    <ListLoading rows={3} columns={1} />
  ) : query.data.length ? (
    <ul className="-mx-2">
      {query.data.map((student) => {
        const account = accountOf(student);
        return (
          <li key={student.id}>
            <button
              type="button"
              className="flex min-h-11 w-full items-center gap-2.5 rounded-lg px-2 py-2 text-left text-sm outline-none hover:bg-subtle focus-visible:shadow-focus"
              onClick={() => {
                if (account) return onOpen(account);
                onPick(student);
              }}
            >
              <NameCell
                name={student.name}
                size="sm"
                tags={student.nis ? [`NIS ${student.nis}`] : undefined}
              />
              <span className="ml-auto shrink-0 text-xs text-muted-foreground">
                {account ? (
                  account.status === "frozen" ? (
                    <AccountStatusBadge status="frozen" />
                  ) : (
                    m.savings_accounts_has_account()
                  )
                ) : null}
              </span>
            </button>
          </li>
        );
      })}
    </ul>
  ) : (
    <p className="py-6 text-center text-sm text-muted-foreground">
      {m.savings_accounts_empty_search({ query: term })}
    </p>
  );
}
