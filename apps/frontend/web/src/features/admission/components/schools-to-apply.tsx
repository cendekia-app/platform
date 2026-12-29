import type { SchoolOnPage } from "@cendekia/api-client/admission";
import { formatDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Skeleton } from "@cendekia/ui/components/skeleton";
import { useQuery } from "@tanstack/react-query";

import { errorMessage, refusalOf } from "~/api/errors";
import { applyLink } from "~/lib/admission-paths";

import { centralApi } from "../hooks/central-api";
import { PublicFailure, PublicPage } from "./public-page";

/** Every school of a foundation that takes applications, for a family that has not chosen yet (spec 0057 FR-002). */
export function SchoolsToApply({ address }: { address: string }) {
  const page = useQuery({
    queryKey: ["admission", "schools", address],
    queryFn: () => centralApi.publicPage(address),
  });
  if (page.isError)
    return refusalOf(page.error) === "not-found" ? (
      <PublicPage title={m.apply_no_page()} description={m.central_no_page_about()} />
    ) : (
      <PublicPage title={m.apply_label()}>
        <PublicFailure text={errorMessage(page.error)} retry={() => void page.refetch()} />
      </PublicPage>
    );
  if (!page.data)
    return (
      <PublicPage title={m.apply_label()}>
        <Skeleton className="h-96" />
      </PublicPage>
    );
  const { name, schools } = page.data;
  return (
    <PublicPage
      title={m.apply_title({ school: name })}
      description={schools.length ? m.central_choose() : m.central_no_school()}
    >
      {schools.length > 0 && (
        <ul className="flex flex-col gap-3">
          {schools.map((school) => (
            <School key={school.address} school={school} />
          ))}
        </ul>
      )}
    </PublicPage>
  );
}

function School({ school: { name, address, waves } }: { school: SchoolOnPage }) {
  return (
    <li className="flex flex-col gap-3 rounded-xl bg-subtle p-4 sm:flex-row sm:items-center sm:justify-between">
      <div className="min-w-0">
        <h2 className="text-md font-semibold wrap-anywhere">{name}</h2>
        {waves.length ? (
          <ul className="mt-1 flex flex-col gap-1 text-sm text-muted-foreground">
            {waves.map((wave) => (
              <li key={wave.id} className="wrap-anywhere">
                {m.onward_wave_line({
                  wave: wave.name,
                  grade: wave.gradeLevel,
                  year: wave.schoolYear,
                  date: formatDate(wave.endsOn),
                })}
              </li>
            ))}
          </ul>
        ) : (
          <p className="mt-1 text-sm text-muted-foreground">{m.central_no_wave()}</p>
        )}
      </div>
      {waves.length > 0 && (
        <Button asChild variant="primary" className="shrink-0">
          <a href={applyLink("", address)} aria-label={m.apply_title({ school: name })}>
            {m.central_apply()}
          </a>
        </Button>
      )}
    </li>
  );
}
