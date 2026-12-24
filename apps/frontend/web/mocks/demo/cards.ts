import type { IdentityCard, PrintableCard } from "@cendekia/api-client/people";
import { http, HttpResponse } from "msw";

// Synthetic identity cards for mock mode; the server decides who gets one.
type Kept = PrintableCard;
const cards = new Map<string, Kept>();
const base = "*/api/v1/people/cards";
const letters = "ABCDEFGHIJKLMNOPQRSTUVWXYZ234567";
const newCode = () =>
  Array.from(crypto.getRandomValues(new Uint8Array(26)), (n) => letters[n % 32]).join("");

const keyOf = (request: Request, kind: string, holder: string) =>
  [request.headers.get("X-Unit-ID"), kind, holder].join(":");

function issue(key: string, holderKind: IdentityCard["holderKind"], holderId: string): Kept {
  const card = {
    id: crypto.randomUUID(),
    holderKind,
    holderId,
    issuedAt: new Date().toISOString(),
    version: 1,
  };
  const kept = { card, code: newCode() };
  cards.set(key, kept);
  return kept;
}

const stop = async (request: Request, id: unknown) => {
  const found = [...cards].find(([, { card }]) => card.id === id);
  if (!found) return undefined;
  const { reason } = (await request.json()) as { reason: IdentityCard["blockedReason"] };
  const [key, { card, code }] = found;
  const blocked = { ...card, blockedReason: reason, version: card.version + 1 };
  cards.set(key, { card: blocked, code });
  return { key, blocked };
};
const missing = () => new HttpResponse(null, { status: 404 });

export const demoCardHandlers = [
  http.get(base, ({ request }) => {
    const { searchParams } = new URL(request.url);
    const kind = searchParams.get("holderKind") ?? "student";
    return HttpResponse.json({
      items: searchParams
        .getAll("holderId")
        .flatMap((id) => cards.get(keyOf(request, kind, id))?.card ?? []),
    });
  }),
  http.post(base, async ({ request }) => {
    const body = (await request.json()) as {
      holderKind: IdentityCard["holderKind"];
      holderIds: string[];
    };
    return HttpResponse.json({
      items: body.holderIds.map((id) => {
        const key = keyOf(request, body.holderKind, id);
        const kept = cards.get(key);
        return kept && !kept.card.blockedReason ? kept : issue(key, body.holderKind, id);
      }),
    });
  }),
  http.post(`${base}/:id/block`, async ({ request, params }) => {
    const done = await stop(request, params.id);
    return done ? HttpResponse.json(done.blocked) : missing();
  }),
  http.post(`${base}/:id/replace`, async ({ request, params }) => {
    const done = await stop(request, params.id);
    return done
      ? HttpResponse.json(issue(done.key, done.blocked.holderKind, done.blocked.holderId))
      : missing();
  }),
];
