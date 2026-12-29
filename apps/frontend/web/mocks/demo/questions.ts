import type {
  SupportMessageForm,
  SupportQuestion,
  SupportQuestionForm,
} from "@cendekia/api-client/billing";
import { http, HttpResponse } from "msw";

// Synthetic questions to Cendekia for mock mode. Nobody answers in the demo, so a new question keeps waiting.
const DAY = 86_400_000;
const ago = (days: number) => new Date(Date.now() - days * DAY).toISOString();
const message = (fromSchool: boolean, text: string, sentAt = new Date().toISOString()) => ({
  id: crypto.randomUUID(),
  fromSchool,
  text,
  sentAt,
});
const units = new Map<string, SupportQuestion[]>();
const replies = new Map<string, SupportQuestion>();

function questionsOf(request: Request): SupportQuestion[] {
  const unit = request.headers.get("X-Unit-ID") ?? "";
  const known = units.get(unit);
  if (known) return known;
  const seeded: SupportQuestion[] = [
    {
      id: "00000000-0000-4000-8000-000000000301",
      subject: "Struk setoran kelas tidak tercetak",
      page: "/finance/savings",
      status: "responded",
      askedAt: ago(2),
      messages: [
        message(true, "Setoran sudah tersimpan, tetapi struknya tidak keluar.", ago(2)),
        message(false, "Buka Setoran Kelas, pilih setorannya, lalu tekan Cetak struk.", ago(1)),
      ],
    },
  ];
  units.set(unit, seeded);
  return seeded;
}

/** The same key gives the first result again, as the server does. */
async function once(request: Request, make: () => Promise<SupportQuestion | undefined>) {
  const key = request.headers.get("Idempotency-Key") ?? "";
  const saved = replies.get(key) ?? (await make());
  if (!saved)
    return HttpResponse.json({ title: "Pertanyaan tidak ditemukan", status: 404 }, { status: 404 });
  replies.set(key, saved);
  return HttpResponse.json(saved, { status: 201 });
}

export const demoQuestionHandlers = [
  http.get("*/v1/billing/questions", ({ request }) =>
    HttpResponse.json({
      items: questionsOf(request).map(({ messages: _messages, ...question }) => question),
    }),
  ),
  http.get("*/v1/billing/questions/:id", ({ request, params }) => {
    const found = questionsOf(request).find(({ id }) => id === params.id);
    return found
      ? HttpResponse.json(found)
      : HttpResponse.json({ title: "Pertanyaan tidak ditemukan", status: 404 }, { status: 404 });
  }),
  http.post("*/v1/billing/questions", ({ request }) =>
    once(request, async () => {
      const { subject, text, page } = (await request.json()) as SupportQuestionForm;
      const first = message(true, text);
      const question: SupportQuestion = {
        id: crypto.randomUUID(),
        subject,
        ...(page ? { page } : {}),
        status: "open",
        askedAt: first.sentAt,
        messages: [first],
      };
      questionsOf(request).unshift(question);
      return question;
    }),
  ),
  http.post("*/v1/billing/questions/:id/messages", ({ request, params }) =>
    once(request, async () => {
      const { text } = (await request.json()) as SupportMessageForm;
      const questions = questionsOf(request);
      const at = questions.findIndex(({ id }) => id === params.id);
      const found = questions[at];
      if (!found) return undefined;
      const next: SupportQuestion = {
        ...found,
        status: "open",
        messages: [...found.messages, message(true, text)],
      };
      questions[at] = next;
      return next;
    }),
  ),
];
