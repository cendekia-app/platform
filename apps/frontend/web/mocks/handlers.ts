import { getCendekiaFinanceAPIMock } from "@cendekia/api-client/finance/msw";
import { getCendekiaOrganisationAPIMock } from "@cendekia/api-client/org/msw";

/** Every module's generated request handlers, answering with the examples in its openapi.yaml. */
export const handlers = [...getCendekiaFinanceAPIMock(), ...getCendekiaOrganisationAPIMock()];
