import type {
  BorrowerLookup,
  LibraryAccount,
  LibraryLoan,
  LibraryLoanForm,
} from "@cendekia/api-client/library";
import { formatDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useEffect, useEffectEvent, useRef, useState } from "react";

import { errorMessage, problemCode } from "~/api/errors";

import { type Answer } from "../model/loan";
import { libraryApi } from "./library-api";

/** The desk answers beside the field, so no toast repeats it. */
export const inPlace = { toldInPlace: true };
/** Refusals the librarian may overrule (spec 0044 FR-010). */
const overrulable = new Set(["library-limit", "library-borrower-late"]);

/** Serves one borrower after the other: who they are, what they take, bring back and extend. */
export function useLending(unit: string, start: BorrowerLookup["borrower"]) {
  const client = useQueryClient();
  // A person's loans stay on the screen of the desk and in no cache.
  const [account, setAccount] = useState<LibraryAccount>();
  const [answer, setAnswer] = useState<Answer>();
  const [dueOn, setDueOn] = useState("");
  /** A loan against the rules that waits for a yes. */
  const [doubt, setDoubt] = useState<{ why: string; loan: LibraryLoanForm }>();
  // The same loan sent again after a lost answer keeps its key.
  const attempt = useRef({ loan: "", key: "" });

  const fail = (error: unknown) => setAnswer({ ok: false, text: errorMessage(error) });
  const changed = () => void client.invalidateQueries({ queryKey: ["library", unit] });

  const find = useMutation({
    gcTime: 0,
    meta: inPlace,
    mutationFn: (who: BorrowerLookup) => libraryApi.account(unit, who),
    onSuccess: (found) => {
      setAccount(found);
      setDueOn("");
    },
    onError: fail,
  });
  const lend = useMutation({
    gcTime: 0,
    meta: inPlace,
    mutationFn: (loan: LibraryLoanForm) => {
      const sign = JSON.stringify(loan);
      if (attempt.current.loan !== sign) attempt.current = { loan: sign, key: crypto.randomUUID() };
      return libraryApi.lend(unit, attempt.current.key, loan);
    },
    onSuccess: (next, { code }) => {
      attempt.current = { loan: "", key: "" };
      setDoubt(undefined);
      setAccount(next);
      const lent = next.loans.find((loan) => loan.code === code);
      if (lent)
        setAnswer({
          ok: true,
          text: m.lib_lent({ title: lent.title, day: formatDate(lent.dueOn) }),
        });
      changed();
    },
    onError: (error, loan) => {
      const code = problemCode(error);
      if (code && overrulable.has(code) && !loan.anyway)
        return setDoubt({ why: errorMessage(error), loan });
      setDoubt(undefined);
      return fail(error);
    },
  });
  const settle = useMutation({
    gcTime: 0,
    meta: inPlace,
    mutationFn: async ({ loan, how }: { loan: LibraryLoan; how: "renew" | "return" }) => {
      const done = await (how === "renew"
        ? libraryApi.renew(unit, loan)
        : libraryApi.takeBack(unit, loan.code));
      const { kind, id } = loan.reader;
      return { done, how, next: await libraryApi.account(unit, { borrower: { kind, id } }) };
    },
    onSuccess: ({ done: { title, dueOn: due }, how, next }) => {
      setAccount(next);
      setAnswer({
        ok: true,
        text:
          how === "renew"
            ? m.lib_renewed({ title, day: formatDate(due) })
            : m.lib_returned({ title }),
      });
      changed();
    },
    onError: fail,
  });

  const open = useEffectEvent(() => start && find.mutate({ borrower: start }));
  useEffect(() => open(), []);

  return {
    account,
    answer,
    setAnswer,
    dueOn,
    setDueOn,
    doubt,
    busy: find.isPending || lend.isPending || settle.isPending,
    lending: lend.isPending,
    find: (who: BorrowerLookup) => {
      setAnswer(undefined);
      find.mutate(who);
    },
    lend: (code: string) => {
      if (!account) return setAnswer({ ok: false, text: m.lib_card_first() });
      const { kind, id } = account.reader;
      setAnswer(undefined);
      return lend.mutate({
        borrower: { kind, id },
        code,
        anyway: false,
        ...(dueOn ? { dueOn } : {}),
      });
    },
    overrule: () => doubt && lend.mutate({ ...doubt.loan, anyway: true }),
    keepRules: () => setDoubt(undefined),
    renew: (loan: LibraryLoan) => settle.mutate({ loan, how: "renew" }),
    takeBack: (loan: LibraryLoan) => settle.mutate({ loan, how: "return" }),
    finish: () => {
      setAccount(undefined);
      setAnswer(undefined);
      setDueOn("");
    },
  };
}
