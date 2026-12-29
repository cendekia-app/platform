import type { CreateDayCloseRequest, DayClose, Handover } from "@cendekia/api-client/finance";
import { formatIsoDate } from "@cendekia/i18n";
import { http, HttpResponse } from "msw";

import type { Repositories } from "~/api/repositories";

import { cashInHand, savingsPath as base, savingsTotal, unitOf } from "./savings-handlers";
import type { DemoStore } from "./store";

const today = () => formatIsoDate(new Date());
const refusal = () =>
  HttpResponse.json({ status: 409, title: "Data berubah. Muat ulang halaman." }, { status: 409 });
const keyOf = (request: Request) => request.headers.get("Idempotency-Key");
const matches = (request: Request, row: { version: number }) =>
  request.headers.get("If-Match") === `"${row.version}"`;

function publicRow<T extends { key: string; unitId: string }>({
  key: _key,
  unitId: _unit,
  ...row
}: T) {
  return row;
}

export function cashHandlers(store: DemoStore, settings: Repositories["settings"]) {
  return [...closingHandlers(store, settings), ...handoverHandlers(store)];
}

function current(store: DemoStore, request: Request) {
  const data = store.read();
  const unitId = unitOf(request);
  const staff = data.staff.find((s) => s.unitId === unitId && s.position === "treasurer");
  const close = data.closes?.find((c) => c.unitId === unitId && c.businessDate === today());
  const handovers = data.handovers?.filter((h) => h.unitId === unitId) ?? [];
  const drawer = cashInHand(data, unitId);
  return {
    data,
    unitId,
    staff,
    close,
    handovers,
    drawer,
    safe: savingsTotal(data, unitId) - drawer,
  };
}

function countTotal(body: CreateDayCloseRequest) {
  if (
    body.denominations.some(
      (d) => !Number.isSafeInteger(d.quantity) || d.quantity < 0 || d.value <= 0,
    )
  )
    return null;
  const total = body.denominations.reduce((sum, d) => sum + d.quantity * d.value, 0);
  return Number.isSafeInteger(total) ? total : null;
}

function canCount(request: Request, body: CreateDayCloseRequest, close?: DayClose, id?: string) {
  if (!close) return !id && body.businessDate === today();
  return close.id === id && close.status !== "locked" && matches(request, close);
}

function countedClose(
  { denominations }: CreateDayCloseRequest,
  countedAmount: number,
  safe: number,
  createdBy: string,
  close?: DayClose,
): DayClose {
  return {
    id: close?.id ?? crypto.randomUUID(),
    createdBy,
    createdAt: new Date().toISOString(),
    status: "counted",
    businessDate: today(),
    version: (close?.version ?? 0) + 1,
    countAttempts: (close?.countAttempts ?? 0) + 1,
    denominations,
    countedAmount,
    expectedAmount: safe,
    differenceAmount: countedAmount - safe,
  };
}

function closingHandlers(store: DemoStore, settings: Repositories["settings"]) {
  const count = async (request: Request, id?: string) => {
    const body = (await request.json()) as CreateDayCloseRequest;
    const { unitId, staff, data, close, safe } = current(store, request);
    const key = keyOf(request);
    if (!key || !unitId || !staff) return refusal();
    if (close?.key === key)
      return close.status === "counted" &&
        JSON.stringify(close.denominations) === JSON.stringify(body.denominations)
        ? HttpResponse.json(publicRow(close), { status: id ? 200 : 201 })
        : refusal();
    if (!canCount(request, body, close, id)) return refusal();
    const countedAmount = countTotal(body);
    if (countedAmount === null) return refusal();
    const row = countedClose(body, countedAmount, safe, staff.id, close);
    store.write({
      ...data,
      closes: [...(data.closes ?? []).filter((c) => c.id !== row.id), { ...row, unitId, key }],
    });
    return HttpResponse.json(row, { status: id ? 200 : 201 });
  };
  return [
    http.get("*/api/v1/setting/policies", async ({ request }) => {
      const unit = unitOf(request);
      if (!unit || new URL(request.url).searchParams.get("key") !== "finance.cash_denominations")
        return undefined;
      return HttpResponse.json({ items: await settings.policies(unit) });
    }),
    http.get(base + "/business-day", ({ request }) => {
      const { close } = current(store, request);
      return HttpResponse.json({
        today: today(),
        postingDate: today(),
        todayLocked: close?.status === "locked",
        safeStreams: [],
      });
    }),
    http.get(base + "/day-closes", ({ request }) => {
      const { close } = current(store, request);
      return HttpResponse.json({ items: close ? [publicRow(close)] : [] });
    }),
    http.post(base + "/day-closes", ({ request }) => count(request)),
    http.post(base + "/day-closes/:id/recount", ({ request, params }) =>
      count(request, String(params.id)),
    ),
    http.post(base + "/day-closes/:id/lock", async ({ request, params }) => {
      const { note } = (await request.json()) as { note?: string };
      const { data, close, safe } = current(store, request);
      const key = keyOf(request);
      if (!close || close.id !== params.id || !key) return refusal();
      if (close.key === key)
        return close.status === "locked" && close.note === note
          ? HttpResponse.json(publicRow(close))
          : refusal();
      if (
        close.status !== "counted" ||
        close.expectedAmount !== safe ||
        !matches(request, close) ||
        (close.differenceAmount && (!note || note.trim().length < 10))
      )
        return refusal();
      const row = {
        ...close,
        key,
        note,
        version: close.version + 1,
        status: "locked" as const,
        lockedAt: new Date().toISOString(),
      };
      store.write({ ...data, closes: data.closes?.map((c) => (c.id === row.id ? row : c)) });
      return HttpResponse.json(publicRow(row));
    }),
    ...custodyHandlers(store),
  ];
}

function custodyHandlers(store: DemoStore) {
  return [
    http.get(base + "/custody-accounts", ({ request }) => {
      // The bank accounts belong to fees, which answers after this.
      if (new URL(request.url).searchParams.get("kind") === "bank") return undefined;
      const { unitId, staff, safe, drawer } = current(store, request);
      if (!staff || !unitId) return refusal();
      const common = { createdAt: new Date().toISOString(), version: 1, status: "active" };
      return HttpResponse.json({
        items: [
          {
            ...common,
            id: unitId,
            kind: "safe",
            label: "Brankas",
            balance: safe,
            canPayWithdrawal: true,
          },
          {
            ...common,
            id: staff.id,
            kind: "staff",
            holderStaffId: staff.id,
            holderName: staff.fullName,
            holderRole: "teller",
            label: "Kas petugas",
            balance: drawer,
          },
        ],
      });
    }),
    http.get(base + "/handovers", ({ request }) =>
      HttpResponse.json({
        items: current(store, request)
          .handovers.filter((h) => h.status === "open" || h.status === "disputed")
          .map(publicRow),
      }),
    ),
    http.get(base + "/handovers/:id", ({ request, params }) =>
      HttpResponse.json(
        current(store, request)
          .handovers.map(publicRow)
          .find((h) => h.id === params.id) ?? null,
      ),
    ),
  ];
}

function handoverHandlers(store: DemoStore) {
  return [
    http.post(base + "/handovers", async ({ request }) => {
      const { custodyAccountId } = (await request.json()) as { custodyAccountId: string };
      const { unitId, handovers, data, staff, drawer } = current(store, request);
      const key = keyOf(request);
      if (!unitId || !staff || !key || custodyAccountId !== staff.id) return refusal();
      const previous = handovers.find((h) => h.key === key);
      if (previous) return HttpResponse.json(publicRow(previous), { status: 201 });
      if (!drawer || handovers.some((h) => h.status !== "closed")) return refusal();
      const row: Handover = {
        id: crypto.randomUUID(),
        custodyAccountId,
        createdBy: staff.id,
        holderStaffId: staff.id,
        holderName: staff.fullName,
        status: "open",
        businessDate: today(),
        createdAt: new Date().toISOString(),
        correctionCount: 0,
        version: 1,
      };
      store.write({ ...data, handovers: [...(data.handovers ?? []), { ...row, unitId, key }] });
      return HttpResponse.json(row, { status: 201 });
    }),
    http.post(base + "/handovers/:id/count", async ({ request, params }) => {
      const { countedAmount } = (await request.json()) as { countedAmount: number };
      const { handovers, data, drawer } = current(store, request);
      const row = handovers.find((h) => h.id === params.id);
      const key = keyOf(request);
      if (!key || !row) return refusal();
      if (key === row.key)
        return row.counts?.at(-1)?.countedAmount === countedAmount
          ? HttpResponse.json(publicRow(row))
          : refusal();
      if (
        !matches(request, row) ||
        row.status === "closed" ||
        !Number.isSafeInteger(countedAmount) ||
        countedAmount < 0
      )
        return refusal();
      const differenceAmount = countedAmount - drawer;
      const updated = {
        ...row,
        key,
        version: row.version + 1,
        status: differenceAmount ? ("disputed" as const) : ("closed" as const),
        expectedAmount: drawer,
        differenceAmount,
        counts: [
          ...(row.counts ?? []),
          { countedAt: new Date().toISOString(), countedAmount, countedBy: "demo-account" },
        ],
      };
      store.write({
        ...data,
        handovers: data.handovers?.map((h) => (h.id === row.id ? updated : h)),
      });
      return HttpResponse.json(publicRow(updated));
    }),
    http.post(base + "/handovers/:id/resolve", async ({ request, params }) => {
      const { note } = (await request.json()) as { note: string };
      const { handovers, data } = current(store, request);
      const row = handovers.find((h) => h.id === params.id);
      const key = keyOf(request);
      if (!row || !key || note.trim().length < 10) return refusal();
      if (key === row.key)
        return row.resolutionNote === note ? HttpResponse.json(publicRow(row)) : refusal();
      if (!matches(request, row) || row.status !== "disputed") return refusal();
      const updated = {
        ...row,
        key,
        version: row.version + 1,
        resolutionNote: note,
        closedAt: new Date().toISOString(),
        status: "closed" as const,
      };
      store.write({
        ...data,
        handovers: data.handovers?.map((h) => (h.id === row.id ? updated : h)),
      });
      return HttpResponse.json(publicRow(updated));
    }),
  ];
}
