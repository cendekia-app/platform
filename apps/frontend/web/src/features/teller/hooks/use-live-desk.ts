import type { CollectiveDeposit } from "@cendekia/api-client/finance";
import {
  skipToken,
  useInfiniteQuery,
  useMutation,
  useQuery,
  useQueryClient,
} from "@tanstack/react-query";

import { useActiveUnit } from "~/hooks";
import { openPdf } from "~/lib/open-pdf";
import { useRepositories } from "~/providers/repositories";

import type { DeskStudent, TellerDepositInput } from "../model/teller-deposit-repository";

const studentsKey = (unit: string | null) => ["teller", "students", unit] as const;
const receiptsKey = (unit: string | null) => ["teller", "receipts", unit] as const;
const usualKey = (unit: string | null, accountId: string) =>
  ["teller", "usual", unit, accountId] as const;

/** Every student the desk can serve in the active unit. */
export function useDeskStudents() {
  const [unit] = useActiveUnit();
  const { tellerDeposits } = useRepositories();
  return useQuery({
    queryKey: studentsKey(unit),
    // A queue of parents asks for the same school over and over; a deposit updates its own row below.
    staleTime: 5 * 60_000,
    queryFn: unit ? () => tellerDeposits.students(unit) : skipToken,
  });
}

/** The student's usual amount and today's total. It is a convenience: a failed read leaves the desk working. */
export function useUsualDeposit(accountId: string) {
  const [unit] = useActiveUnit();
  const { tellerDeposits } = useRepositories();
  return useQuery({
    queryKey: usualKey(unit, accountId),
    retry: false,
    gcTime: 0,
    queryFn: () => tellerDeposits.usual(accountId, unit).catch(() => null),
  });
}

/** A recorded deposit waits for the treasurer's count, so it joins the student's waiting cash, not the balance. */
function withDeposit(students: DeskStudent[] | undefined, deposit: CollectiveDeposit) {
  const waiting = deposit.lines?.find((line) => line.status === "pending");
  return students?.map((student) =>
    student.accountId === waiting?.accountId && student.pendingAmount !== undefined
      ? { ...student, pendingAmount: student.pendingAmount + waiting.amount }
      : student,
  );
}

/** Records one deposit in the unit the desk was showing. */
export function useTellerDeposit() {
  const [unit] = useActiveUnit();
  const { tellerDeposits } = useRepositories();
  const client = useQueryClient();
  return useMutation({
    mutationFn: ({ input, key }: { input: TellerDepositInput; key: string }) =>
      tellerDeposits.deposit(input, key, unit),
    onSuccess: (deposit) => {
      client.setQueryData<DeskStudent[]>(studentsKey(unit), (rows) => withDeposit(rows, deposit));
      void client.invalidateQueries({ queryKey: receiptsKey(unit) });
    },
  });
}

/** Looks up the card a teller scanned; nothing is recorded by it. */
export function useScanCard() {
  const [unit] = useActiveUnit();
  const { tellerDeposits } = useRepositories();
  return useMutation({
    gcTime: 0,
    mutationFn: (code: string) => tellerDeposits.scanCard(code, unit),
  });
}

/** The signed-in person's own receipts, newest first. */
export function useMyReceipts() {
  const [unit] = useActiveUnit();
  const { tellerDeposits } = useRepositories();
  return useInfiniteQuery({
    queryKey: receiptsKey(unit),
    gcTime: 0,
    initialPageParam: undefined as string | undefined,
    queryFn: ({ pageParam }) => tellerDeposits.mine(unit, pageParam ? { cursor: pageParam } : {}),
    getNextPageParam: (page) => page.nextCursor,
  });
}

/** Asks the server for every copy, so a reprint is audited and marked SALINAN. */
export function usePrintReceipt(depositId: string) {
  const [unit] = useActiveUnit();
  const { tellerDeposits } = useRepositories();
  return useMutation({
    mutationFn: async () => openPdf(await tellerDeposits.print(depositId, unit), "struk.pdf"),
  });
}
