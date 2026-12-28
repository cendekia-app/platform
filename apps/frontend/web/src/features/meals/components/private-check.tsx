import type { AllergyCheck, MealGroup } from "@cendekia/api-client/meals";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import {
  Dialog,
  DialogBody,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@cendekia/ui/components/dialog";
import { Skeleton } from "@cendekia/ui/components/skeleton";
import { useCallback, useEffect, useRef, useState } from "react";

import { errorMessage } from "~/api/errors";

import { meals } from "../api/services";

type AnswersData = {
  unavailable: number;
  pupils: (AllergyCheck["pupils"][number] & { key: string })[];
};
type Check = { group: MealGroup; data?: AnswersData; error?: string };
export function useAllergies(unit: string, id: string) {
  const [check, show] = useState<Check>();
  const current = useRef<AbortController | null>(null);
  const close = useCallback(() => {
    current.current?.abort();
    show(undefined);
  }, []);
  useEffect(() => {
    const hide = () => {
      if (document.hidden) close();
    };
    document.addEventListener("visibilitychange", hide);
    window.addEventListener("pagehide", close);
    return () => {
      current.current?.abort();
      document.removeEventListener("visibilitychange", hide);
      window.removeEventListener("pagehide", close);
    };
  }, [close]);
  const open = async (group: MealGroup) => {
    current.current?.abort();
    const request = new AbortController();
    current.current = request;
    show({ group });
    try {
      const data = await meals(unit).allergies(id, group.group, request.signal);
      if (!request.signal.aborted && !document.hidden) {
        // The projection omits pupil IDs and names need not be unique.
        const pupils = data.pupils.map((row) => ({ ...row, key: crypto.randomUUID() }));
        show({ group, data: { ...data, pupils } });
      }
    } catch (e) {
      if (!request.signal.aborted) show({ group, error: errorMessage(e) });
    }
  };
  return {
    open: (group: MealGroup) => {
      void open(group);
    },
    dialog: check && (
      <Dialog
        open
        onOpenChange={(value) => {
          if (!value) close();
        }}
      >
        <DialogContent className="print:hidden">
          <DialogHeader>
            <DialogTitle>
              {m.mls_audit()} / {check.group.name}
            </DialogTitle>
            <DialogDescription>{m.mls_sensitive()}</DialogDescription>
          </DialogHeader>
          <DialogBody>
            <div className="space-y-4 text-sm">
              <p>{m.mls_caution()}</p>
              {check.error ? (
                <p role="alert">{check.error}</p>
              ) : check.data ? (
                <Answers data={check.data} />
              ) : (
                <Skeleton className="h-24" />
              )}
            </div>
          </DialogBody>
          <DialogFooter>
            <Button onClick={close}>{m.mls_close()}</Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    ),
  };
}

function Answers({ data }: { data: AnswersData }) {
  return (
    <>
      {data.unavailable > 0 && (
        <p className="font-medium">{m.mls_missing({ count: formatNumber(data.unavailable) })}</p>
      )}
      {data.pupils.length ? (
        <ul className="divide-y">
          {data.pupils.map((row) => (
            <li key={row.key} className="space-y-1 py-3 wrap-anywhere">
              <strong>{row.name}</strong>
              <p className="whitespace-pre-line">{row.allergy.trim() || m.mls_unknown()}</p>
            </li>
          ))}
        </ul>
      ) : (
        <p>{m.mls_health_empty()}</p>
      )}
    </>
  );
}
