import { formatTime } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { BusIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";

import { shortPlainDay } from "~/lib/day-text";

import { ridesQuery } from "../hooks/child-api";
import { PartCard, PartNote } from "./part-card";

const icon = <BusIcon />;
export function ChildRides({ child }: { child: string }) {
  const query = useQuery(ridesQuery(child));
  return (
    <PartCard title={m.trs_title()} icon={icon} query={query} only>
      {({ items }) =>
        !items.length ? (
          <PartNote>{m.trs_no_journey()}</PartNote>
        ) : (
          <>
            <PartNote>{m.trs_later()}</PartNote>
            <ul className="divide-y text-sm">
              {items.map((trip, i) => (
                <li
                  key={
                    JSON.stringify(trip) +
                    items
                      .slice(0, i)
                      .filter((prior) => JSON.stringify(prior) === JSON.stringify(trip)).length
                  }
                  className="grid gap-1 py-3"
                >
                  <strong>
                    {trip.direction === "home" ? m.trs_to_home() : m.trs_to_school()},{" "}
                    {shortPlainDay(trip.day)}
                  </strong>
                  {trip.absent ? (
                    <span>{m.trs_absent()}</span>
                  ) : trip.aboard ? (
                    <span className="tabular-nums">
                      {m.trs_board()} {formatTime(new Date(trip.aboard))}
                      {trip.alighted &&
                        ", " + m.trs_alight() + " " + formatTime(new Date(trip.alighted))}
                    </span>
                  ) : (
                    <span>{m.trs_uncertain()}</span>
                  )}
                </li>
              ))}
            </ul>
          </>
        )
      }
    </PartCard>
  );
}
