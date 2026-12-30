import type { EmployeeSummary } from "@cendekia/api-client/hr";
import { formatIsoDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardBody, CardHeader } from "@cendekia/ui/components/card";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { Block } from "@cendekia/ui/components/page";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";

import { hrApi } from "../hooks/hr-api";
import { degreeGap, hierarchy } from "../model/credentials";
import { positionsOf } from "../model/employee";

export function StaffChart({
  unit,
  employees,
  onOpen,
}: {
  unit: string;
  employees: EmployeeSummary[];
  onOpen: (id: string) => void;
}) {
  const [on, select] = useState(() => formatIsoDate(new Date()));
  const query = useQuery({
    queryKey: ["hr", unit, "chart", on],
    queryFn: () => hrApi.chart(unit, on),
    gcTime: 0,
  });
  const gaps = employees.filter((person) => degreeGap(person));
  return (
    <Block className="grid items-start gap-3 lg:grid-cols-[3fr_2fr]">
      <Card>
        <CardHeader title={m.hr_chart()} />
        <CardBody>
          <Field label={m.hr_chart_on()}>
            <DatePicker
              required
              value={on}
              onChange={(next) => {
                if (next) select(next);
              }}
            />
          </Field>
          <ListState query={query} explain={errorMessage}>
            {({ items }) =>
              items.length === 0 ? (
                <p>{m.hr_no_positions()}</p>
              ) : (
                <ul className="divide-y">
                  {hierarchy(items).map(({ person, depth, superior }) => (
                    <li key={person.staffId} className="py-3">
                      <div
                        className={
                          [
                            "",
                            "ms-3 border-s-2 ps-3",
                            "ms-6 border-s-2 ps-3",
                            "ms-9 border-s-2 ps-3",
                          ][depth] ?? "ms-12 border-s-2 ps-3"
                        }
                      >
                        <strong>{person.name}</strong>
                        <p className="text-sm">{positionsOf(person)}</p>
                        <p className="text-sm">
                          {superior ? m.hr_superior() + " · " + superior : m.hr_no_superior()}
                        </p>
                      </div>
                    </li>
                  ))}
                </ul>
              )
            }
          </ListState>
        </CardBody>
      </Card>
      <Card>
        <CardHeader title={m.hr_gaps()} />
        <CardBody>
          <p className="text-sm">{m.hr_qualification()}</p>
          <a
            className="text-sm underline"
            href="https://peraturan.go.id/files/permendikbudristek-no-19-tahun-2024.pdf#page=3"
          >
            {m.hr_rule()}
          </a>
          {gaps.length === 0 && <p className="py-3">{m.hr_no_gaps()}</p>}
          <ul className="divide-y">
            {gaps.map((person) => (
              <li className="py-3" key={person.staffId}>
                <Button onClick={() => onOpen(person.staffId)}>{person.name}</Button>
                <p className="text-sm">{degreeGap(person)}</p>
              </li>
            ))}
          </ul>
        </CardBody>
      </Card>
    </Block>
  );
}
