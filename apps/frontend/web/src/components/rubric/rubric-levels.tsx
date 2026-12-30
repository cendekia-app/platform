import type { Judged } from "@cendekia/api-client/learning";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";

/** The level a pupil reached on each criterion, as a family reads it. */
export function RubricLevels({ criteria }: { criteria: readonly Judged[] }) {
  return (
    <dl className="flex flex-col divide-y text-sm">
      {criteria.map((one) => (
        <div key={one.criterion} className="flex flex-col gap-0.5 py-2.5 first:pt-0 last:pb-0">
          <dt className="wrap-anywhere text-muted-foreground">{one.criterion}</dt>
          <dd className="flex justify-between gap-4 font-medium">
            <span className="wrap-anywhere">{one.level}</span>
            <span className="shrink-0 tabular">
              {m.rub_points_of({ points: formatNumber(one.points), most: formatNumber(one.most) })}
            </span>
          </dd>
          {one.description && <dd className="wrap-anywhere">{one.description}</dd>}
        </div>
      ))}
    </dl>
  );
}
