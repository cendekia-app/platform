import type {
  ClassGroup,
  CreateClassGroupRequest,
  AssignHomeroomRequest,
  HomeroomAssignment,
} from "@cendekia/api-client/roster";
import {
  getListSchoolYearsMockHandler,
  getListGradeLevelsMockHandler,
} from "@cendekia/api-client/roster/msw";
import { m } from "@cendekia/i18n/messages";
import { http, HttpResponse } from "msw";

// Synthetic class groups for the class selector in mock mode; the same ids every run so a shared ?kelas= link works.
const gradeLevels = [
  { id: "demo-grade-4", code: "4", name: "Kelas 4", position: 4, archived: false, version: 1 },
  { id: "demo-grade-5", code: "5", name: "Kelas 5", position: 5, archived: false, version: 1 },
  { id: "demo-grade-6", code: "6", name: "Kelas 6", position: 6, archived: false, version: 1 },
];
const classGroups = [
  { id: "demo-class-4a", name: "4A", gradeLevelId: "demo-grade-4", enrolledCount: 28 },
  { id: "demo-class-4b", name: "4B", gradeLevelId: "demo-grade-4", enrolledCount: 27 },
  { id: "demo-class-5a", name: "5A", gradeLevelId: "demo-grade-5", enrolledCount: 26 },
].map(({ id, name, gradeLevelId, enrolledCount }) => ({
  id,
  name,
  gradeLevelId,
  enrolledCount,
  schoolYearId: "demo-year",
  archived: false,
  version: 1,
}));

const units = new Map<string, { groups: ClassGroup[]; history: HomeroomAssignment[] }>();
function roster(request: Request) {
  const unit = request.headers.get("X-Unit-ID") ?? "";
  let state = units.get(unit);
  if (!state) {
    state = { groups: structuredClone(classGroups), history: [] };
    units.set(unit, state);
  }
  return state;
}
function assign(request: Request, group: ClassGroup, staffId: string, effectiveFrom: string) {
  roster(request).history.unshift({
    id: crypto.randomUUID(),
    classGroupId: group.id,
    staffId,
    effectiveFrom,
    createdAt: new Date().toISOString(),
    reason: "assigned",
  });
  if (effectiveFrom <= new Date().toISOString().slice(0, 10)) group.homeroomStaffId = staffId;
}

const path = "*/api/v1/roster/class-groups";
export const demoRosterHandlers = [
  getListGradeLevelsMockHandler({ items: gradeLevels }),
  getListSchoolYearsMockHandler({
    items: [
      {
        id: "demo-year",
        name: "2026/2027",
        startsOn: "2026-07-01",
        endsOn: "2027-06-30",
        status: "active",
        semesters: [
          {
            id: "demo-term-1",
            schoolYearId: "demo-year",
            number: 1,
            startsOn: "2026-07-01",
            endsOn: "2027-01-03",
            version: 1,
          },
          {
            id: "demo-term",
            schoolYearId: "demo-year",
            number: 2,
            startsOn: "2027-01-04",
            endsOn: "2027-06-30",
            version: 1,
          },
        ],
        version: 1,
      },
    ],
  }),
  http.get(path, ({ request }) => HttpResponse.json({ items: roster(request).groups })),
  http.get(path + "/:id/homeroom-history", ({ request, params }) =>
    HttpResponse.json({
      items: roster(request).history.filter((h) => h.classGroupId === params.id),
    }),
  ),
  http.post(path, async ({ request }) => {
    const data = (await request.json()) as CreateClassGroupRequest;
    const { groups } = roster(request);
    if (groups.some((g) => g.name.toLowerCase() === data.name.trim().toLowerCase()))
      return HttpResponse.json(
        { type: "class-group-name-taken", status: 409, title: m.group_duplicate() },
        { status: 409 },
      );
    const group = {
      ...data,
      id: crypto.randomUUID(),
      version: 1,
      archived: false,
      enrolledCount: 0,
    };
    groups.push(group);
    assign(request, group, data.homeroomStaffId, "2026-07-01");
    return HttpResponse.json(group, { status: 201 });
  }),
  http.post(path + "/:id/homeroom", async ({ request, params }) => {
    const data = (await request.json()) as AssignHomeroomRequest;
    const group = roster(request).groups.find((g) => g.id === params.id);
    if (!group) return new HttpResponse(null, { status: 404 });
    assign(request, group, data.staffId, data.effectiveFrom);
    return HttpResponse.json(group);
  }),
];
