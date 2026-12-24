import type { Achievement } from "@cendekia/api-client/affairs";
import { describe, expect, it } from "vitest";

import { achievementTable, achievers } from "./achievement";

const achiever = (id: string, name: string) => ({
  className: "4A",
  pupil: { id, name, nis: "" },
});
const team: Achievement = {
  id: "a",
  title: "Juara 2 futsal",
  organiser: "Dinas Pendidikan",
  level: "district",
  field: "sport",
  achievedOn: "2026-11-02",
  canEdit: true,
  version: 1,
  pupils: [achiever("1", "Bima"), achiever("2", "Daffa"), achiever("3", "")],
};

describe("achievements", () => {
  it("name the first pupil and count the rest", () => {
    expect(achievers(team)).toBe("Bima dan 2 murid lain");
    expect(achievers({ ...team, pupils: team.pupils.slice(0, 1) })).toBe("Bima");
    expect(achievers({ ...team, pupils: team.pupils.slice(2) })).toBe("Data murid tidak ada");
  });

  it("export a row for every pupil", () => {
    const { header, rows } = achievementTable([team]);
    expect(rows).toHaveLength(3);
    expect(rows[1]).toHaveLength(header.length);
    expect(rows[1]).toContain("Daffa");
  });
});
