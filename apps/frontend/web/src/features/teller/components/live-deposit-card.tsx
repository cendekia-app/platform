import type { CollectiveDeposit } from "@cendekia/api-client/finance";
import { m } from "@cendekia/i18n/messages";
import { Card } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { ErrorState } from "@cendekia/ui/components/error-state";
import { Skeleton, SkeletonGroup } from "@cendekia/ui/components/skeleton";
import { useCallback, useState } from "react";

import { refusalOf } from "~/api/errors";

import { useDeskStudents } from "../hooks/use-live-desk";
import type { HeldKey } from "../model/submission-key";
import { DepositForm } from "./deposit-form";
import { DepositReceipt } from "./deposit-receipt";
import { StudentFinder, type DeskPick } from "./student-finder";

/** The desk on the real API: find a student by name or card, record the deposit, print its receipt, serve the next. */
export function LiveDepositCard() {
  const students = useDeskStudents();
  const [pick, setPick] = useState<DeskPick>();
  const [receipt, setReceipt] = useState<CollectiveDeposit>();
  // Unresolved submissions outlive the pick: changing student and picking the same deposit again reuses its key.
  // Each is held under its own body (account and amount), so two unresolved amounts for one student keep one key each.
  const [keys] = useState(() => new Map<string, HeldKey>());
  const next = useCallback(() => {
    setReceipt(undefined);
    setPick(undefined);
  }, []);

  if (receipt && pick)
    return <DepositReceipt deposit={receipt} studentName={pick.studentName} onNext={next} />;
  if (pick)
    return (
      <DepositForm
        key={pick.accountId}
        student={pick}
        keys={keys}
        onChange={next}
        onRecorded={setReceipt}
      />
    );
  if (students.isPending)
    return (
      <Card className="p-5">
        <SkeletonGroup label={m.cs_loading()} className="grid gap-3">
          <Skeleton className="h-4 w-40" />
          <Skeleton className="h-11" />
        </SkeletonGroup>
      </Card>
    );
  if (students.error) {
    if (refusalOf(students.error) === "forbidden")
      return (
        <EmptyState
          title={m.status_forbidden_title()}
          description={m.status_forbidden_description()}
        />
      );
    return <ErrorState onRetry={() => void students.refetch()} />;
  }
  if (!students.data.length)
    return (
      <Card>
        <EmptyState title={m.teller_no_accounts()} description={m.teller_no_accounts_next()} />
      </Card>
    );
  return <StudentFinder students={students.data} onPick={setPick} />;
}
