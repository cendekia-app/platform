import type {
  Employee,
  EmployeeSummary,
  EmploymentForm,
  StaffContract,
} from "@cendekia/api-client/hr";
import { formatDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import type { BadgeTone } from "@cendekia/ui/components/badge";

import { positionName } from "~/lib/positions";
import type { ExportTable } from "~/lib/spreadsheet";

export const statusLabel: Record<EmploymentForm["status"], () => string> = {
  permanent: m.hr_status_permanent,
  contract: m.hr_status_contract,
  honorary: m.hr_status_honorary,
  civil_servant: m.hr_status_civil_servant,
};
export const educationLabel: Record<NonNullable<EmploymentForm["education"]>, () => string> = {
  sma: m.hr_edu_sma,
  diploma: m.hr_edu_diploma,
  s1: m.hr_edu_s1,
  s2: m.hr_edu_s2,
  s3: m.hr_edu_s3,
};
export const paperLabel: Record<StaffContract["kind"], () => string> = {
  contract: m.hr_contract,
  decree: m.hr_decree,
};

export const positionsOf = ({ positions }: Pick<Employee, "positions">) =>
  positions.map(positionName).join(", ");

/** The last day a paper covers, unless it runs on. */
export const lastDay = ({ endedOn, endsOn }: StaffContract) => endedOn ?? endsOn;

/** What the office should do something about: a paper that ends, or a record nobody filled in. */
export function toCheck(one: EmployeeSummary): { tone: BadgeTone; text: string } | undefined {
  if (one.alert === "lapsed") return { tone: "danger", text: m.hr_alert_lapsed() };
  const last = one.contract && lastDay(one.contract);
  if (one.alert === "ends-soon" && last)
    return { tone: "warning", text: m.hr_alert_ends({ day: formatDate(last) }) };
  return one.employment ? undefined : { tone: "neutral", text: m.hr_not_filled() };
}

/** The people whose name holds every word of the search. */
export function matching(items: readonly EmployeeSummary[], search: string) {
  const words = search.toLocaleLowerCase("id").split(/\s+/).filter(Boolean);
  return items.filter(({ name }) => {
    const text = name.toLocaleLowerCase("id");
    return words.every((word) => text.includes(word));
  });
}

export const employeeTable = (items: readonly EmployeeSummary[]): ExportTable => ({
  header: [
    m.hr_name(),
    m.hr_positions(),
    m.hr_status(),
    m.hr_joined_on(),
    m.hr_education(),
    m.hr_certified_short(),
    m.hr_papers(),
    m.hr_number(),
    m.hr_paper_ends(),
  ],
  rows: items.map((one) => {
    const { employment, contract } = one;
    const last = contract && lastDay(contract);
    return [
      one.name,
      positionsOf(one),
      employment ? statusLabel[employment.status]() : "",
      employment?.joinedOn ? formatDate(employment.joinedOn) : "",
      employment?.education ? educationLabel[employment.education]() : "",
      employment ? (employment.certified ? m.hr_yes() : m.hr_no()) : "",
      contract ? paperLabel[contract.kind]() : "",
      contract?.number ?? "",
      last ? formatDate(last) : "",
    ];
  }),
  text: [7],
});
