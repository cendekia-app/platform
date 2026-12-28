import type { OnlineFormRow } from "@cendekia/api-client/admission";
import { expect, test } from "vitest";

import type { Access } from "./intake";
import { formMoves, inView, waitingCount } from "./online";

const row = (state: OnlineFormRow["state"]): OnlineFormRow => ({
  id: state,
  state,
  name: "Bima",
  sentAt: "2027-02-12T03:00:00Z",
  photos: [],
  erased: false,
  version: 1,
});
const rows = (["waiting", "returned", "taken", "refused", "withdrawn"] as const).map(row);
const can: Access = {
  prepare: true,
  publish: false,
  register: true,
  propose: true,
  decide: false,
  enrol: true,
  record: true,
  online: true,
  page: true,
  sensitive: { read: false, write: false },
  central: false,
};

test("the queue keeps what still needs an answer", () => {
  expect(inView(rows, "open").map(({ state }) => state)).toEqual(["waiting", "returned"]);
  expect(inView(rows, "all")).toHaveLength(5);
  expect(waitingCount(rows)).toBe(1);
});

test("a decided or erased form cannot be answered again", () => {
  expect(formMoves(row("waiting"), can)).toEqual({
    take: true,
    sendBack: true,
    refuse: true,
    renewCode: true,
  });
  expect(formMoves(row("returned"), can).sendBack).toBe(false);
  expect(formMoves(row("taken"), can)).toMatchObject({ take: false, renewCode: true });
  for (const none of [
    formMoves({ ...row("waiting"), erased: true }, can),
    formMoves(row("waiting"), { ...can, register: false }),
  ])
    expect(Object.values(none)).toEqual([false, false, false, false]);
});
