import {
  cancelSyahadah,
  findSyahadah,
  getChildSyahadah,
  issueSyahadah,
  reviewSyahadah,
} from "@cendekia/api-client/tahfizh";

import { ok } from "~/api/desk-requests";
import { idempotentJson, uncachedJson } from "~/api/unit-requests";

import type { SyahadahRepository } from "../model/syahadah-repository";

export const syahadahApi: SyahadahRepository = {
  review: (unit, exam) => ok(reviewSyahadah(exam, uncachedJson(unit))),
  find: (unit, number) => ok(findSyahadah({ number }, uncachedJson(unit))),
  issue: (unit, exam, review, key) =>
    ok(issueSyahadah(exam, { review }, idempotentJson(unit, key))),
  async cancel(unit, id, reason, key) {
    await cancelSyahadah(id, { reason }, idempotentJson(unit, key));
  },
  child: (child, exam) =>
    ok(getChildSyahadah(exam, { cache: "no-store", headers: { "X-Child-ID": child } })),
};
