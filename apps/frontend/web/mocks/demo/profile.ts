import type {
  OfficialAppointment,
  CreateOfficialAppointmentRequest,
  UpdateOfficialAppointmentRequest,
  UpdateUnitProfileRequest,
} from "@cendekia/api-client/org";
import { http, HttpResponse } from "msw";

import { createRandom } from "./random";
import { scenario } from "./scenario";

const schools = scenario.tenants.flatMap((t) =>
  t.units.map((unit) => ({
    id: createRandom(t.seed).fork(unit.key).uuid(),
    name: unit.name,
    level: unit.level,
    foundation: t.foundation,
  })),
);
function school(request: Request) {
  const id = request.headers.get("X-Unit-ID");
  const unit = schools.find((s) => s.id === id);
  if (!unit) throw new Error("Unknown demo unit");
  return unit;
}
function seed(unit: (typeof schools)[number]) {
  const rows: OfficialAppointment[] = [
    {
      id: crypto.randomUUID(),
      name: "Rina",
      position: "principal",
      effectiveFrom: "2026-07-01",
      version: 1,
      createdAt: "2026-07-01T00:00:00Z",
      status: "active",
    },
  ];
  return {
    rows,
    profile: {
      unit: { ...unit, npsn: "12345678" },
      foundationName: unit.foundation,
      timeZone: "Asia/Jakarta",
      version: 1,
      address: {
        street: "Jalan Mawar",
        village: "Melati",
        district: "Sukamaju",
        regency: "Cirebon",
        province: "Jawa Barat",
        postalCode: "45111",
      },
    },
  };
}
const data = new Map<string, ReturnType<typeof seed>>();
function state(request: Request) {
  const unit = school(request);
  const current = data.get(unit.id) ?? seed(unit);
  data.set(unit.id, current);
  return current;
}
const base = "*/api/v1/org";
const officials = base + "/officials";
const unitPath = base + "/unit";
const files = new Map<string, Blob>();
const conflict = () => HttpResponse.json({ type: "version-conflict" }, { status: 412 });
export const demoProfileHandlers = [
  http.get(unitPath, ({ request }) => HttpResponse.json(state(request).profile)),
  http.post("*/api/v1/document/uploads", async ({ request }) => {
    const body = (await request.clone().json()) as { purpose: string };
    if (body.purpose !== "unit_logo" && body.purpose !== "privacy.consent_form") return undefined;
    const id = crypto.randomUUID();
    return HttpResponse.json(
      { id, method: "PUT", headers: {}, uploadUrl: new URL("/demo/logo/" + id, request.url).href },
      { status: 201 },
    );
  }),
  http.put("*/demo/logo/:id", async ({ params, request }) => {
    files.set(String(params.id), await request.blob());
    return new HttpResponse(null);
  }),
  http.patch(unitPath, async ({ request }) => {
    const { profile } = state(request);
    if (request.headers.get("If-Match") !== JSON.stringify(String(profile.version)))
      return conflict();
    const { logoUploadId, ...changes } = (await request.json()) as UpdateUnitProfileRequest;
    if (logoUploadId) {
      const file = files.get(logoUploadId);
      if (
        !file ||
        !(await createImageBitmap(file).then(
          (image) => {
            image.close();
            return true;
          },
          () => false,
        ))
      )
        return HttpResponse.json(
          { type: "logo-invalid", errors: [{ message: "wrong_type" }] },
          { status: 422 },
        );
      Object.assign(profile, { logoUrl: URL.createObjectURL(file) });
      files.delete(logoUploadId);
    }
    Object.assign(profile, changes, { version: profile.version + 1 });
    return HttpResponse.json(profile);
  }),
  http.get(officials, ({ request }) => HttpResponse.json({ items: state(request).rows })),
  http.post(officials, async ({ request }) => {
    const { rows } = state(request);
    const { position, name, effectiveFrom } =
      (await request.json()) as CreateOfficialAppointmentRequest;
    if (
      rows.some(
        (a) => a.position === position && a.status === "active" && a.effectiveFrom >= effectiveFrom,
      )
    )
      return HttpResponse.json({ type: "appointment-out-of-order" }, { status: 422 });
    const row: OfficialAppointment = {
      position,
      name,
      effectiveFrom,
      status: "active",
      id: crypto.randomUUID(),
      version: 1,
      createdAt: new Date().toISOString(),
    };
    rows.push(row);
    return HttpResponse.json(row, { status: 201 });
  }),
  http.patch(officials + "/:id", async ({ request, params }) => {
    const row = state(request).rows.find((a) => a.id === params.id);
    if (!row || request.headers.get("If-Match") !== JSON.stringify(String(row.version)))
      return conflict();
    const { name, effectiveFrom } = (await request.json()) as UpdateOfficialAppointmentRequest;
    row.name = name ?? row.name;
    row.effectiveFrom = effectiveFrom ?? row.effectiveFrom;
    row.version++;
    return HttpResponse.json(row);
  }),
  http.post(officials + "/:id/cancel", ({ request, params }) => {
    const row = state(request).rows.find((a) => a.id === params.id);
    if (!row || request.headers.get("If-Match") !== JSON.stringify(String(row.version)))
      return conflict();
    row.status = "cancelled";
    return HttpResponse.json(row);
  }),
];
