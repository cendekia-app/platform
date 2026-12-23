import { isMissing, isNotOpen } from "../model/requests";
import { currentNotice } from "./privacy-api";

/** The notice in force; a missing one is an answer, so it is not asked for again. */
export const noticeQuery = (unit: string) => ({
  queryKey: ["privacy-notice", unit],
  queryFn: () => currentNotice(unit),
  retry: (count: number, error: Error) => !isMissing(error) && !isNotOpen(error) && count < 2,
});
