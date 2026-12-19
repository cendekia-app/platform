import {
  getListClassGroupsMockHandler,
  getListGradeLevelsMockHandler,
} from "@cendekia/api-client/roster/msw";

// Synthetic class groups for the class selector in mock mode; the same ids every run so a shared ?kelas= link works.
const gradeLevels = [
  { id: "demo-grade-4", code: "4", name: "Kelas 4", position: 4, archived: false, version: 1 },
  { id: "demo-grade-5", code: "5", name: "Kelas 5", position: 5, archived: false, version: 1 },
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

export const demoRosterHandlers = [
  getListClassGroupsMockHandler({ items: classGroups }),
  getListGradeLevelsMockHandler({ items: gradeLevels }),
];
