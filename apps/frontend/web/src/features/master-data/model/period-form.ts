import {
  CreateSchoolYearBody,
  CreateGradeLevelBody,
  UpdateGradeLevelBody,
  UpdateSchoolYearBody,
  UpdateSemesterBody,
} from "@cendekia/contracts/roster";

import type { Change } from "./period-repository";
type Draft<T> = T extends Change ? Omit<T, "body" | "key"> : never;
export type Editor = Draft<Change>;

export function parsePeriod(
  editor: Editor,
  data: FormData,
  key: string,
): Change | "invalid" | "year" | "terms" {
  const field = (name: string) => {
    const value = data.get(name);
    return typeof value === "string" ? value.trim() : "";
  };
  const dates = (i: number) => ({ startsOn: field("date" + i), endsOn: field("date" + (i + 1)) });
  const name = field("name");
  const position = Number(field("position"));
  const period = dates(0);
  switch (editor.kind) {
    case "activate":
    case "archive":
      return editor;
    case "seed":
      return { ...editor, key };
    case "grade": {
      const body = CreateGradeLevelBody.safeParse({ code: field("code"), name, position });
      return body.success ? { ...editor, key, body: body.data } : "invalid";
    }
    case "editGrade": {
      const body = UpdateGradeLevelBody.safeParse({ name, position });
      return body.success ? { ...editor, body: { name, position } } : "invalid";
    }
    case "year": {
      return newYear(name, dates, key);
    }
    case "editYear": {
      const body = UpdateSchoolYearBody.safeParse(period);
      return body.success && period.startsOn <= period.endsOn
        ? { ...editor, body: period }
        : "invalid";
    }
    case "semester": {
      const body = UpdateSemesterBody.safeParse(period);
      return body.success && period.startsOn <= period.endsOn
        ? { ...editor, body: period }
        : "invalid";
    }
    default:
      throw new Error("Unknown calendar change");
  }
}
function newYear(
  name: string,
  dates: (index: number) => { startsOn: string; endsOn: string },
  key: string,
): Change | "invalid" | "year" | "terms" {
  const period = dates(0);
  if (Number(name.slice(0, 4)) + 1 !== Number(name.slice(5))) return "year";
  const a = dates(2),
    b = dates(4);
  if (
    a.startsOn < period.startsOn ||
    a.endsOn >= b.startsOn ||
    b.endsOn > period.endsOn ||
    a.startsOn > a.endsOn ||
    b.startsOn > b.endsOn
  )
    return "terms";
  const body = CreateSchoolYearBody.safeParse({
    name,
    ...period,
    semesters: [
      { number: 1, ...a },
      { number: 2, ...b },
    ],
  });
  return body.success ? { kind: "year", key, body: body.data } : "invalid";
}
