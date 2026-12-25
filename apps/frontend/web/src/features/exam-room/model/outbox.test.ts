import { afterEach, beforeEach, expect, it, vi } from "vitest";

import { createOutbox, tryAgainAfter, type Outcome } from "./outbox";

const open = (send: (question: string, answer: string) => Promise<Outcome>) =>
  createOutbox({ waiting: {}, send });
const sender = (...outcomes: Outcome[]) => {
  const send = vi.fn<(question: string, answer: string) => Promise<Outcome>>();
  for (const outcome of outcomes) send.mockResolvedValueOnce(outcome);
  return send.mockResolvedValue("sent");
};

beforeEach(() => vi.useFakeTimers());
afterEach(() => vi.useRealTimers());

it("keeps an answer until the server has it", async () => {
  const send = sender("again");
  const box = open(send);
  box.put("one", "B");
  await vi.advanceTimersByTimeAsync(0);
  expect(box.state()).toMatchObject({ waiting: { one: "B" }, stuck: true });
  await vi.advanceTimersByTimeAsync(tryAgainAfter);
  expect(box.state()).toMatchObject({ waiting: {}, stuck: false });
});

it("sends the last answer when it changed while an earlier one was on its way", async () => {
  let arrive: (outcome: Outcome) => void = () => undefined;
  const send = sender().mockImplementationOnce(() => new Promise((resolve) => (arrive = resolve)));
  const box = open(send);
  box.put("one", "A");
  await vi.advanceTimersByTimeAsync(0);
  box.put("one", "C");
  arrive("sent");
  expect(await box.flush()).toBe(true);
  expect(send.mock.calls).toEqual([
    ["one", "A"],
    ["one", "C"],
  ]);
});

it("waits for the rest of a text, and sends it at once when asked", async () => {
  const send = sender();
  const box = open(send);
  box.put("one", "Ka", 800);
  box.put("one", "Karena", 800);
  await vi.advanceTimersByTimeAsync(500);
  expect(send).not.toHaveBeenCalled();
  await box.flush();
  expect(send.mock.calls).toEqual([["one", "Karena"]]);
});

it("counts what the server refused and goes on with the rest", async () => {
  const box = open(sender("refused"));
  box.put("one", "A");
  box.put("two", "B");
  expect(await box.flush()).toBe(true);
  expect(box.state()).toEqual({ waiting: {}, stuck: false, refused: 1 });
});
