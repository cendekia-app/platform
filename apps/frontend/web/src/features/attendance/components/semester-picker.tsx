import { formatCalendarMonth } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Select } from "@cendekia/ui/components/select";
import { useQuery } from "@tanstack/react-query";

import { readSchoolYears } from "~/api/school-years";

/** Every semester that has begun, newest first, and the one picked: the newest until the person chooses. */
export function useSemesters(unit: string, today: string, picked: string) {
  const query = useQuery({
    queryKey: ["school-years", unit],
    queryFn: () => readSchoolYears(unit),
  });
  const options = (query.data ?? [])
    .flatMap((year) =>
      year.semesters
        .filter(({ startsOn }) => startsOn <= today)
        .map((semester) => ({ ...semester, year: year.name })),
    )
    .toSorted((a, b) => b.startsOn.localeCompare(a.startsOn));
  return { query, options, semester: options.find(({ id }) => id === picked) ?? options[0] };
}

export function SemesterSelect({
  options,
  value,
  onChange,
}: {
  options: ReturnType<typeof useSemesters>["options"];
  value: string;
  onChange: (id: string) => void;
}) {
  return (
    <Select
      aria-label={m.recap_semester()}
      className="sm:w-72"
      value={value}
      onValueChange={onChange}
      options={options.map(({ id, number, year, startsOn, endsOn }) => ({
        value: id,
        label: m.recap_semester_name({
          number,
          year,
          from: formatCalendarMonth(startsOn.slice(0, 7)),
          to: formatCalendarMonth(endsOn.slice(0, 7)),
        }),
      }))}
    />
  );
}
