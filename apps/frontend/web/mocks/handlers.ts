import { getCendekiaFinanceAPIMock } from "@cendekia/api-client/finance/msw";
import { getCendekiaOrganisationAPIMock } from "@cendekia/api-client/org/msw";
import { getCendekiaRosterAPIMock } from "@cendekia/api-client/roster/msw";

import { demoRosterHandlers } from "./demo/class-groups";
import { demoStaffHandlers } from "./demo/staff";

/** Every module's generated request handlers, answering with the examples in its openapi.yaml; demo data goes first. */
export const handlers = [
  ...demoRosterHandlers,
  ...demoStaffHandlers,
  ...getCendekiaFinanceAPIMock(),
  ...getCendekiaOrganisationAPIMock(),
  ...getCendekiaRosterAPIMock(),
];
