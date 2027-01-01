import { getChildTimetable } from "@cendekia/api-client/academic";
import {
  answerChildOnward,
  getChildOnward,
  type OnwardChild,
  type OnwardWave,
  type OwnAnswerAnswer,
  sendChildOnward,
} from "@cendekia/api-client/admission";
import {
  cancelChildLeaveNotice,
  createChildLeaveNotice,
  getChildAttendance,
  listChildLeaveNotices,
  type NewLeaveNotice,
} from "@cendekia/api-client/attendance";
import {
  askChildLeave,
  cancelChildLeave,
  type ChildBoarding,
  getChildBoarding,
  type LeaveCompanyForm,
  type LeavePlan,
  listChildHealthVisits,
  listChildLeaves,
  setChildPickup,
} from "@cendekia/api-client/boarding";
import {
  getChildPocketMoney,
  type PocketLimitForm,
  setChildLimit,
} from "@cendekia/api-client/canteen";
import {
  listChildAnnouncements,
  listTeacherMessages,
  markTeacherMessagesSeen,
  openChildAnnouncement,
  sendTeacherMessage,
} from "@cendekia/api-client/communication";
import {
  cancelChildOrder,
  type ChildOrderItem,
  getChildCoop,
  orderForChild,
} from "@cendekia/api-client/coop";
import { listChildCourses } from "@cendekia/api-client/course";
import { getChildSavings } from "@cendekia/api-client/finance";
import { listChildReportCards, listChildRubricResults } from "@cendekia/api-client/grading";
import {
  answerChildPlan,
  type ChildPlanAnswer,
  listChildPlans,
} from "@cendekia/api-client/inclusive";
import { handInAssignment, listChildAssignments } from "@cendekia/api-client/learning";
import {
  createChildCollector,
  getChildPickup,
  listChildDiary,
  type PermitDays,
  withdrawChildCollector,
} from "@cendekia/api-client/preschool";
import { getChildTahfizh, getChildSyahadah, type Syahadah } from "@cendekia/api-client/tahfizh";
import { childRides } from "@cendekia/api-client/transport";
import {
  getChildVocational,
  type InternshipEntryForm,
  writeJournalEntry,
} from "@cendekia/api-client/vocational";
import { infiniteQueryOptions, type QueryClient, queryOptions } from "@tanstack/react-query";

import { allPages } from "~/api/all-pages";
import { ok } from "~/api/desk-requests";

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
export const childPaper = (child: string, exam: string) =>
  ok<Syahadah>(getChildSyahadah(exam, about(child)));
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

export const childLeaveQuery = (child: string) =>
  queryOptions({
    queryKey: key(child, "leave"),
    queryFn: () =>
      orAbsent(async () => {
        const result = await listChildLeaveNotices(about(child));
        if (result.status !== 200) throw new Error("listChildLeaveNotices");
        return result.data;
      }),
  });

export const sendLeave = (child: string, idempotencyKey: string, notice: NewLeaveNotice) =>
  ok(
    createChildLeaveNotice(notice, {
      headers: { "X-Child-ID": child, "Idempotency-Key": idempotencyKey },
    }),
  );

export const cancelLeave = (child: string, id: string) =>
  ok(cancelChildLeaveNotice(id, about(child)));

/** A notice also settles which days are still unexplained. */
export const leaveChanged = (client: QueryClient, child: string) =>
  Promise.all(
    [childLeaveQuery(child), childAttendanceQuery(child)].map(({ queryKey }) =>
      client.invalidateQueries({ queryKey }),
    ),
  );

/** A school of a foundation without a next school, or without an open wave, has nothing here. */
export const childOnwardQuery = (child: string) =>
  queryOptions({
    queryKey: key(child, "onward"),
    queryFn: () =>
      orAbsent(async () => {
        const result = await getChildOnward(about(child));
        if (result.status !== 200) throw new Error("getChildOnward");
        const { waves, applications } = result.data;
        return waves.length || applications.length ? result.data : { absent: "" };
      }),
  });

export const sendOnward = (child: string, idempotencyKey: string, wave: OnwardWave) =>
  ok<OnwardChild>(
    sendChildOnward(
      { schoolId: wave.schoolId, intakeId: wave.id, consent: true },
      { headers: { "X-Child-ID": child, "Idempotency-Key": idempotencyKey } },
    ),
  );

/** The same answer to the same application changes nothing twice, so its ID and answer are the key. */
export const answerOnward = (child: string, id: string, answer: OwnAnswerAnswer) =>
  ok<OnwardChild>(
    answerChildOnward(
      id,
      { answer },
      { headers: { "X-Child-ID": child, "Idempotency-Key": `${id}-${answer}` } },
    ),
  );

export const childPickupQuery = (child: string) =>
  queryOptions({
    queryKey: key(child, "pickup"),
    queryFn: () =>
      orAbsent(async () => {
        const result = await getChildPickup(about(child));
        if (result.status !== 200) throw new Error("getChildPickup");
        return result.data;
      }),
  });

export const allowCollector = (child: string, idempotencyKey: string, permit: PermitDays) =>
  ok<{ name: string }>(
    createChildCollector(permit, {
      headers: { "X-Child-ID": child, "Idempotency-Key": idempotencyKey },
    }),
  );

export const stopCollector = (child: string, permit: string) =>
  withdrawChildCollector(permit, about(child));

export const childDiaryQuery = (child: string) =>
  queryOptions({
    queryKey: key(child, "diary"),
    queryFn: () =>
      orAbsent(async () => {
        const result = await listChildDiary(about(child));
        if (result.status !== 200) throw new Error("listChildDiary");
        return result.data;
      }),
  });

export const childMemorisationQuery = (child: string) =>
  queryOptions({
    queryKey: key(child, "memorisation"),
    queryFn: () =>
      orAbsent(async () => {
        const result = await getChildTahfizh(about(child));
        if (result.status !== 200) throw new Error("getChildTahfizh");
        return result.data;
      }),
  });

/** A child who does not live in a dormitory has nothing here, like a school without one. */
export const childBedQuery = (child: string) =>
  queryOptions({
    queryKey: key(child, "bed"),
    queryFn: () =>
      orAbsent(async (): Promise<Required<ChildBoarding> | { absent: string }> => {
        const result = await getChildBoarding(about(child));
        if (result.status !== 200) throw new Error("getChildBoarding");
        const { bed, holidays } = result.data;
        return bed ? { bed, holidays } : { absent: "" };
      }),
  });

export const childPocketQuery = (child: string) =>
  queryOptions({
    queryKey: key(child, "pocket-money"),
    queryFn: () =>
      orAbsent(async () => {
        const result = await getChildPocketMoney(about(child));
        if (result.status !== 200) throw new Error("getChildPocketMoney");
        return result.data;
      }),
  });

export const setPocketLimit = (child: string, limit: PocketLimitForm) =>
  setChildLimit(limit, about(child));

export const ridesQuery = (child: string) =>
  queryOptions({
    queryKey: key(child, "rides"),
    gcTime: 0,
    queryFn: () =>
      orAbsent(async () => {
        const response = await childRides(about(child));
        if (response.status !== 200) throw new Error("childRides");
        return response.data;
      }),
  });

export const childCoopQuery = (child: string) =>
  queryOptions({
    queryKey: key(child, "coop"),
    queryFn: () =>
      orAbsent(async () => {
        const result = await getChildCoop(about(child));
        if (result.status !== 200) throw new Error("getChildCoop");
        return result.data;
      }),
  });

export const placeCoopOrder = (child: string, items: ChildOrderItem[], idempotencyKey: string) =>
  orderForChild({ items }, { headers: { "X-Child-ID": child, "Idempotency-Key": idempotencyKey } });
export const cancelCoopOrder = (child: string, order: string) =>
  cancelChildOrder(order, about(child));

export const childStayLeavesQuery = (child: string) =>
  queryOptions({
    queryKey: key(child, "stay-leaves"),
    queryFn: () =>
      orAbsent(async () => {
        const result = await listChildLeaves(about(child));
        if (result.status !== 200) throw new Error("listChildLeaves");
        return result.data;
      }),
  });

export const askStayLeave = (child: string, idempotencyKey: string, plan: LeavePlan) =>
  ok(
    askChildLeave(plan, {
      headers: { "X-Child-ID": child, "Idempotency-Key": idempotencyKey },
    }),
  );

export const setStayPickup = (child: string, holiday: string, company: LeaveCompanyForm) =>
  setChildPickup(holiday, company, about(child));

export const cancelStayLeave = (child: string, id: string) => cancelChildLeave(id, about(child));

export const childHealthQuery = (child: string) =>
  queryOptions({
    queryKey: key(child, "health"),
    queryFn: ({ signal }) =>
      orAbsent(async () => {
        const result = await listChildHealthVisits({ ...about(child), signal });
        if (result.status !== 200) throw new Error("listChildHealthVisits");
        return result.data.items.length > 0 ? result.data : { absent: "" };
      }),
    gcTime: 0,
  });

export const childLearningPlansQuery = (child: string) =>
  queryOptions({
    queryKey: key(child, "learning-plans"),
    queryFn: ({ signal }) =>
      orAbsent(async () => {
        const result = await listChildPlans({ ...about(child), signal });
        if (result.status !== 200) throw new Error("listChildPlans");
        return result.data.items.length > 0 ? result.data : { absent: "" };
      }),
    gcTime: 0,
  });

export const answerLearningPlan = (child: string, plan: string, answer: ChildPlanAnswer) =>
  answerChildPlan(plan, answer, about(child));

export const childCoursesQuery = (child: string) =>
  queryOptions({
    queryKey: key(child, "courses"),
    queryFn: () =>
      orAbsent(async () => {
        const result = await listChildCourses(about(child));
        if (result.status !== 200) throw new Error("listChildCourses");
        return result.data.items.length > 0 ? result.data : { absent: "" };
      }),
  });

export const childVocationalQuery = (child: string) =>
  queryOptions({
    queryKey: key(child, "vocational"),
    queryFn: () =>
      orAbsent(async () => {
        const result = await getChildVocational(about(child));
        if (result.status !== 200) throw new Error("getChildVocational");
        const { internships, tests, vacancies } = result.data;
        return internships.length + tests.length + vacancies.length > 0
          ? result.data
          : { absent: "" };
      }),
  });

/** Version 0 writes a day for the first time. */
export const writeJournal = (child: string, day: string, entry: InternshipEntryForm, version = 0) =>
  writeJournalEntry(day, entry, {
    headers: { "X-Child-ID": child, "If-Match": `"${version}"` },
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

export const childRubricsQuery = (child: string) =>
  queryOptions({
    queryKey: key(child, "rubrics"),
    queryFn: () =>
      orAbsent(async () => {
        const items = await allPages(async (cursor) => {
          const result = await listChildRubricResults(
            { limit: 200, ...(cursor && { cursor }) },
            about(child),
          );
          if (result.status !== 200) throw new Error("listChildRubricResults");
          return result.data;
        });
        return { items };
      }),
  });

export const childTasksQuery = (child: string) =>
  queryOptions({
    queryKey: key(child, "tasks"),
    queryFn: () =>
      orAbsent(async () => {
        const result = await listChildAssignments(about(child));
        if (result.status !== 200) throw new Error("listChildAssignments");
        return result.data;
      }),
  });

export const handIn = (child: string, task: string, text: string) =>
  ok(handInAssignment(task, { text }, about(child)));

/** Asks again while the page is open, so an answer appears without a reload. */
const askAgain = 30_000;

export const childMessagesQuery = (child: string) =>
  infiniteQueryOptions({
    queryKey: key(child, "messages"),
    queryFn: ({ pageParam }) =>
      orAbsent(async () => {
        const page = pageParam ? { cursor: pageParam, limit: nextPage } : { limit: nextPage };
        const result = await listTeacherMessages(page, about(child));
        if (result.status !== 200) throw new Error("listTeacherMessages");
        return result.data;
      }),
    initialPageParam: "",
    getNextPageParam: (last) => ("absent" in last ? undefined : last.nextCursor),
    select: joinPages,
    refetchInterval: askAgain,
  });

export const sendMessage = (
  child: string,
  idempotencyKey: string,
  body: string,
  conversation: string,
) =>
  ok(
    sendTeacherMessage(
      { body, conversation },
      { headers: { "X-Child-ID": child, "Idempotency-Key": idempotencyKey } },
    ),
  );

export const showedMessages = (child: string, until: string) =>
  markTeacherMessagesSeen({ until }, about(child));

export const openAnnouncement = (child: string, id: string) =>
  openChildAnnouncement(id, about(child));

/** A school without lesson hours, or a child without lessons, has nothing here. */
export const childTimetableQuery = (child: string) =>
  queryOptions({
    queryKey: key(child, "timetable"),
    queryFn: () =>
      orAbsent(async () => {
        const result = await getChildTimetable(about(child));
        if (result.status !== 200) throw new Error("getChildTimetable");
        return result.data.days.some(({ lessons }) => lessons.length > 0)
          ? result.data
          : { absent: "" };
      }),
  });
