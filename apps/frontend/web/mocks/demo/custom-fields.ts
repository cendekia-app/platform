import type { BiodataAnswer, CustomAnswers } from "@cendekia/api-client/people";
import { http, HttpResponse } from "msw";

import { draftOf, question } from "~/features/settings/model/custom-field";

import { demoFields } from "./settings";

// What the demo school added to its pupils. Guardians and staff have no extra fields.

const saved = new Map<string, { answers: BiodataAnswer[]; version: number }>();

function record(kind: string, id: string): CustomAnswers {
  const { answers, version } = saved.get(id) ?? { answers: [], version: 1 };
  const fields =
    kind === "students" ? demoFields.map((field) => question(draftOf(field), field.key)) : [];
  return { fields, answers, version };
}

const path = "*/api/v1/people/:kind/:id/custom-fields";
type Path = { kind: string; id: string };

export const demoCustomFieldHandlers = [
  http.get<Path>(path, ({ params }) => HttpResponse.json(record(params.kind, params.id))),
  http.put<Path, { customFields: BiodataAnswer[] }>(path, async ({ params, request }) => {
    const { customFields } = await request.json();
    const { version } = record(params.kind, params.id);
    saved.set(params.id, { answers: customFields, version: version + 1 });
    return HttpResponse.json(record(params.kind, params.id));
  }),
];
