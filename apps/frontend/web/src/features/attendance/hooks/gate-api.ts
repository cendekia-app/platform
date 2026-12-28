import {
  createGateDevice,
  getReceiveGateScanUrl,
  getSchoolGate,
  linkGateChip,
  pairGateKiosk,
  recordGateTap,
  revokeGateDevice,
  updateGatePolicy,
  type GateDevice,
  type GateSettings,
  type GateFeedback,
  type GatePairing,
  type GateTap,
  type NewGateDevice,
  type SchoolGate,
} from "@cendekia/api-client/attendance";

import { ok, json } from "~/api/desk-requests";
import { env } from "~/lib/env";

const write = (unit: string, key: string) => ({
  headers: { "X-Unit-ID": unit, "Idempotency-Key": key },
});
const change = (unit: string, version: number) => ({
  headers: { "X-Unit-ID": unit, "If-Match": '"' + version + '"' },
});
const reader = { credentials: "omit", cache: "no-store", referrerPolicy: "no-referrer" } as const;

export const gateApi = {
  desk: (unit: string) => ok<SchoolGate>(getSchoolGate({ ...json(unit), cache: "no-store" })),
  add: (unit: string, key: string, body: NewGateDevice) =>
    ok<GateDevice>(createGateDevice(body, write(unit, key))),
  revoke: (unit: string, d: GateDevice) =>
    ok<GateDevice>(revokeGateDevice(d.id, change(unit, d.version))),
  policy: (unit: string, version: number, settings: GateSettings) =>
    ok<GateSettings>(updateGatePolicy(settings, change(unit, version))),
  link: (unit: string, key: string, cardId: string, chip: string) =>
    ok(linkGateChip({ cardId, chip }, write(unit, key))),
  pair: (body: GatePairing) => ok(pairGateKiosk(body, reader)),
  tap: (token: string, key: string, body: Omit<GateTap, "token">) =>
    ok<GateFeedback>(
      recordGateTap(
        { ...body, token },
        { ...reader, signal: AbortSignal.timeout(12000), headers: { "Idempotency-Key": key } },
      ),
    ),
  callback: (secret: string) => env.VITE_API_URL + getReceiveGateScanUrl() + "?secret=" + secret,
};
