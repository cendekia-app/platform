import { parseAsString, useQueryStates } from "nuqs";

/** Opens the desk to put the money of a corrected receipt on the right bills. */
export function useRecordAgain() {
  const [, go] = useQueryStates({ tab: parseAsString, replaces: parseAsString });
  return (receiptId: string) => void go({ tab: "desk", replaces: receiptId });
}
