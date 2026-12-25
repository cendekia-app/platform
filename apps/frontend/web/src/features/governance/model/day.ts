import { formatDate } from "@cendekia/i18n";

/** "11 Feb 2027" for an ISO day. */
export const dayText = (iso: string) => formatDate(new Date(iso), { month: "short" });
