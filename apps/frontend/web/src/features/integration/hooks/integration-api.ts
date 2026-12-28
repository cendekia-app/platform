import {
  approveApiKey,
  createApiKey,
  createWebhook,
  listApiCalls,
  listApiKeys,
  listWebhookDeliveries,
  listWebhooks,
  revokeApiKey,
  switchWebhook,
  testWebhook,
  type ApiCallList,
  type ApiKey,
  type ApiKeyList,
  type IssuedApiKey,
  type IssuedWebhook,
  type NewApiKey,
  type NewWebhook,
  type Webhook,
  type WebhookDelivery,
  type WebhookDeliveryList,
  type WebhookList,
} from "@cendekia/api-client/integration";

import { json, ok } from "~/api/desk-requests";

/** A retry after a lost answer carries the same key, so nothing is made twice. */
const once = (unit: string, key: string) => ({
  headers: { "X-Unit-ID": unit, "Idempotency-Key": key },
});

export const integrationKeys = {
  keys: (unit: string) => ["integration", unit, "keys"],
  calls: (unit: string, id: string) => ["integration", unit, "calls", id],
  webhooks: (unit: string) => ["integration", unit, "webhooks"],
  deliveries: (unit: string, id: string) => ["integration", unit, "deliveries", id],
};

export const integrationApi = {
  keys: async (unit: string) => (await ok<ApiKeyList>(listApiKeys(json(unit)))).items,
  askKey: (unit: string, key: string, body: NewApiKey) =>
    ok<IssuedApiKey>(createApiKey(body, once(unit, key))),
  approveKey: (unit: string, id: string) => ok<ApiKey>(approveApiKey(id, json(unit))),
  endKey: (unit: string, id: string) => ok<ApiKey>(revokeApiKey(id, json(unit))),
  calls: async (unit: string, id: string) =>
    (await ok<ApiCallList>(listApiCalls(id, json(unit)))).items,

  webhooks: async (unit: string) => (await ok<WebhookList>(listWebhooks(json(unit)))).items,
  addWebhook: (unit: string, key: string, body: NewWebhook) =>
    ok<IssuedWebhook>(createWebhook(body, once(unit, key))),
  switchWebhook: (unit: string, id: string, on: boolean) =>
    ok<Webhook>(switchWebhook(id, { on }, json(unit))),
  testWebhook: (unit: string, id: string) => ok<WebhookDelivery>(testWebhook(id, json(unit))),
  deliveries: async (unit: string, id: string) =>
    (await ok<WebhookDeliveryList>(listWebhookDeliveries(id, json(unit)))).items,
};

/** Requests for a key that this person may decide. */
export const keysToApprove = async (unit: string) => ({
  items: (await integrationApi.keys(unit)).filter(
    ({ state, mine }) => state === "waiting" && !mine,
  ),
});
