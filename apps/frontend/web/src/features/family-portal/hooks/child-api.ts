import { getChildAttendance } from "@cendekia/api-client/attendance";
import { listChildAnnouncements } from "@cendekia/api-client/communication";
import { getChildSavings } from "@cendekia/api-client/finance";
import { listChildReportCards } from "@cendekia/api-client/grading";
import { infiniteQueryOptions, queryOptions } from "@tanstack/react-query";

import { joinPages, orAbsent } from "../model/part";

/** The first page is short, so the four parts fit on a phone; later pages are longer. */
const firstPage = 5;
const nextPage = 20;

/** Names the child of one request. Nothing about a child may stay in the browser's cache. */
const about = (child: string) => ({
  cache: "no-store" as const,
  headers: { "X-Child-ID": child },
});
const key = (child: string, part: string) => ["family-portal", "child", child, part];
const pageOf = (cursor: string) => (cursor ? { cursor, limit: nextPage } : { limit: firstPage });

export const childSavingsQuery = (child: string) =>
  infiniteQueryOptions({
    queryKey: key(child, "savings"),
    queryFn: ({ pageParam }) =>
      orAbsent(async () => {
        const result = await getChildSavings(pageOf(pageParam), about(child));
        if (result.status !== 200) throw new Error("getChildSavings");
        return result.data;
      }),
    initialPageParam: "",
    getNextPageParam: (last) => ("absent" in last ? undefined : last.nextCursor),
    select: joinPages,
  });

export const childAnnouncementsQuery = (child: string) =>
  infiniteQueryOptions({
    queryKey: key(child, "announcements"),
    queryFn: ({ pageParam }) =>
      orAbsent(async () => {
        const result = await listChildAnnouncements(pageOf(pageParam), about(child));
        if (result.status !== 200) throw new Error("listChildAnnouncements");
        return result.data;
      }),
    initialPageParam: "",
    getNextPageParam: (last) => ("absent" in last ? undefined : last.nextCursor),
    select: joinPages,
  });

export const childAttendanceQuery = (child: string) =>
  queryOptions({
    queryKey: key(child, "attendance"),
    queryFn: () =>
      orAbsent(async () => {
        const result = await getChildAttendance(about(child));
        if (result.status !== 200) throw new Error("getChildAttendance");
        return result.data;
      }),
  });

export const childReportCardsQuery = (child: string) =>
  queryOptions({
    queryKey: key(child, "report-cards"),
    queryFn: () =>
      orAbsent(async () => {
        const result = await listChildReportCards(about(child));
        if (result.status !== 200) throw new Error("listChildReportCards");
        return result.data;
      }),
  });
