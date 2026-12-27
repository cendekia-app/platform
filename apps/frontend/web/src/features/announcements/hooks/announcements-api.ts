import {
  createAnnouncement,
  getAnnouncement,
  listAnnouncements,
  publishAnnouncement,
  updateAnnouncement,
  withdrawAnnouncement,
  type Announcement,
  type AnnouncementForm,
  type AnnouncementPage,
  type ListAnnouncementsStatus,
} from "@cendekia/api-client/communication";
import {
  listClassGroups,
  listSchoolYears,
  type ClassGroup,
  type SchoolYear,
} from "@cendekia/api-client/roster";

import { json, ok } from "~/api/desk-requests";
import { readAll } from "~/api/savings-accounts";

const at = (unit: string, version: number) => ({
  headers: { "X-Unit-ID": unit, "If-Match": `"${version}"` },
});

export const keys = {
  all: (unit: string) => ["announcements", unit],
  list: (unit: string, status: ListAnnouncementsStatus) => ["announcements", unit, "list", status],
  one: (unit: string, id: string) => ["announcements", unit, "one", id],
  classes: (unit: string) => ["announcements", unit, "classes"],
};

export const announcementsApi = {
  list: (unit: string, status: ListAnnouncementsStatus, cursor?: string) =>
    ok<AnnouncementPage>(listAnnouncements({ status, ...(cursor ? { cursor } : {}) }, json(unit))),
  one: (unit: string, id: string) => ok<Announcement>(getAnnouncement(id, json(unit))),
  write: (unit: string, key: string, body: AnnouncementForm) =>
    ok<Announcement>(
      createAnnouncement(body, { headers: { "X-Unit-ID": unit, "Idempotency-Key": key } }),
    ),
  change: (unit: string, row: Announcement, body: AnnouncementForm) =>
    ok<Announcement>(updateAnnouncement(row.id, body, at(unit, row.version))),
  publish: (unit: string, row: Announcement) =>
    ok<Announcement>(publishAnnouncement(row.id, at(unit, row.version))),
  withdraw: (unit: string, row: Announcement, reason?: string) =>
    ok<Announcement>(withdrawAnnouncement(row.id, reason ? { reason } : {}, at(unit, row.version))),
  /** The classes of the running year the person may read: a homeroom teacher gets their own. */
  classes: async (unit: string) => {
    const years = await readAll<SchoolYear>((page) =>
      listSchoolYears({ limit: 100, ...page }, json(unit)),
    );
    const schoolYearId = years.find((year) => year.status === "active")?.id;
    if (!schoolYearId) return [];
    const groups = await readAll<ClassGroup>((page) =>
      listClassGroups({ limit: 100, schoolYearId, ...page }, json(unit)),
    );
    return groups
      .map(({ id, name }) => ({ id, name }))
      .toSorted((a, b) => a.name.localeCompare(b.name, "id", { numeric: true }));
  },
};
