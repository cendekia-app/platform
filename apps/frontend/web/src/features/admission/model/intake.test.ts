import type { Intake } from "@cendekia/api-client/admission";
import { m } from "@cendekia/i18n/messages";
import { describe, expect, it } from "vitest";

import { FormError } from "~/api/errors";

import { applicationForm } from "./form";
import {
  forecast,
  movesOf,
  seatsToMove,
  shifted,
  tasksOf,
  tracksBeside,
  waveState,
  type Access,
} from "./intake";

const counts = {
  registered: 0,
  ready: 0,
  offered: 0,
  reserve: 0,
  accepted: 0,
  enrolled: 0,
  expired: 0,
  withdrawn: 0,
  declined: 0,
};
const wave = (more: Partial<Intake> = {}): Intake => ({
  id: "w",
  name: "Gelombang 1",
  schoolYearId: "y",
  schoolYearName: "2027/2028",
  gradeLevelId: "g",
  gradeLevelName: "Kelas 1",
  opensOn: "2027-01-10",
  endsOn: "2027-02-10",
  seats: 10,
  freeSeats: 10,
  ownPupils: false,
  order: "registered",
  documents: [],
  status: "open",
  takesApplicants: true,
  waitingSelection: false,
  counts,
  made: { you: false, at: "2027-01-01T00:00:00Z" },
  version: 1,
  ...more,
});
const operator: Access = {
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
const principal: Access = {
  prepare: false,
  publish: true,
  register: false,
  propose: false,
  decide: true,
  enrol: false,
  record: false,
  online: true,
  page: false,
  sensitive: { read: false, write: false },
  central: false,
};
const moves = (row: Intake, can: Access) =>
  tasksOf(row, can).flatMap(({ key, move }) => (move ? [key] : []));

describe("what a wave waits for", () => {
  it("lets only a principal who did not prepare it open a wave", () => {
    const draft = wave({ status: "draft", takesApplicants: false });
    expect(moves(draft, principal)).toEqual(["open"]);
    expect(moves(draft, operator)).toEqual([]);
    expect(moves({ ...draft, made: { ...draft.made, you: true } }, principal)).toEqual([]);
  });

  it("gives each role its own steps", () => {
    const busy = wave({
      freeSeats: 2,
      counts: { ...counts, registered: 4, ready: 3, reserve: 1, accepted: 2 },
    });
    expect(moves(busy, operator)).toEqual(["propose", "offer", "enrol"]);
    expect(moves(busy, principal)).toEqual([]);
    expect(tasksOf(busy, principal)).toHaveLength(3);
  });

  it("asks for one decision at a time", () => {
    const waiting = wave({ waitingSelection: true, counts: { ...counts, ready: 3 } });
    expect(tasksOf(waiting, principal).map(({ key }) => key)).toEqual(["decide"]);
  });

  it("holds an order that compares everyone until registration is over", () => {
    const aged = wave({ order: "age", counts: { ...counts, ready: 3 } });
    expect(moves(aged, operator)).toEqual([]);
    expect(moves({ ...aged, takesApplicants: false }, operator)).toEqual(["propose"]);
  });
});

describe("a wave", () => {
  it("does not call itself open outside its days", () => {
    const closed = wave({ takesApplicants: false });
    expect(waveState(wave(), "2027-01-20").label()).toBe(m.adm_wave_open());
    expect(waveState(closed, "2027-01-01").label()).toBe(m.adm_wave_soon());
    expect(waveState(closed, "2027-02-11").label()).toBe(m.adm_wave_over());
  });

  it("keeps free seats for the reserves who already wait", () => {
    expect(forecast({ freeSeats: 5, counts: { ...counts, ready: 4, reserve: 2 } })).toEqual({
      offered: 3,
      reserve: 1,
    });
    expect(forecast({ freeSeats: 1, counts: { ...counts, ready: 4, reserve: 2 } })).toEqual({
      offered: 0,
      reserve: 4,
    });
  });
});

describe("an application", () => {
  it("offers nothing once the details are erased", () => {
    const none = {
      edit: false,
      answers: false,
      accept: false,
      reRegister: false,
      withdraw: false,
      decline: false,
    };
    expect(movesOf({ status: "accepted", erased: false }, operator).reRegister).toBe(true);
    expect(movesOf({ status: "registered", erased: true }, operator)).toEqual(none);
    expect(movesOf({ status: "enrolled", erased: false }, operator)).toEqual(none);
    expect(movesOf({ status: "offered", erased: false }, operator)).toEqual({
      ...none,
      answers: true,
      accept: true,
      withdraw: true,
    });
    expect(movesOf({ status: "reserve", erased: false }, principal)).toEqual({
      ...none,
      decline: true,
    });
  });

  it("moves an equal rank by one place and stays inside the list", () => {
    expect(shifted(["a", "b", "c"], 0, 1)).toEqual(["b", "a", "c"]);
    expect(shifted(["a", "b", "c"], 0, -1)).toEqual(["a", "b", "c"]);
    expect(shifted(["a", "b", "c"], 2, 1)).toEqual(["a", "b", "c"]);
  });
});

describe("the counter form", () => {
  const form = (more: Record<string, string> = {}) => {
    const data = new FormData();
    const all = {
      name: " Anak Contoh ",
      gender: "female",
      birthDate: "02/04/2021",
      guardianName: "Wali Contoh",
      relationship: "mother",
      phone: "0812-0000-1234",
      ...more,
    };
    for (const [key, value] of Object.entries(all)) data.set(key, value);
    return data;
  };

  it("sends an ISO date and an international number, and leaves empty fields out", () => {
    expect(applicationForm(form(), ["photo"], { order: "registered" })).toEqual({
      child: { name: "Anak Contoh", gender: "female", birthDate: "2021-04-02" },
      guardian: { name: "Wali Contoh", relationship: "mother", phone: "+6281200001234" },
      documentsSeen: ["photo"],
    });
  });

  it("reads a score only where the wave ranks by one", () => {
    const typed = form({ score: "84,25" });
    expect(applicationForm(typed, [], { order: "score" }).score).toBe(84.25);
    expect(applicationForm(typed, [], { order: "age" })).not.toHaveProperty("score");
    expect(() => applicationForm(form({ score: "101" }), [], { order: "score" })).toThrow(
      FormError,
    );
  });

  it("names a mistake before anything is sent", () => {
    expect(() => applicationForm(form({ birthDate: "31/02/2021" }), [], wave())).toThrow(
      m.pupil_bad_birth(),
    );
    expect(() => applicationForm(form({ phone: "0812" }), [], wave())).toThrow(m.adm_bad_phone());
  });
});

it("moves seats only between open tracks of one wave, and leaves the last one", () => {
  const zoned = wave({ track: "Zonasi" });
  const merit = wave({ id: "m", track: "Prestasi" });
  const others = [
    zoned,
    merit,
    wave({ id: "d", status: "draft" }),
    wave({ id: "n", name: "Gelombang 2" }),
    wave({ id: "y", schoolYearId: "y2" }),
  ];
  expect(tracksBeside(zoned, others)).toEqual([merit]);
  expect(seatsToMove(zoned)).toBe(9);
  expect(seatsToMove(wave({ freeSeats: 3 }))).toBe(3);
  expect(seatsToMove(wave({ status: "draft" }))).toBe(0);
});
