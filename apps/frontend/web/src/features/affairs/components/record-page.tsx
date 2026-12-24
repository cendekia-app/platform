import type { PupilRecord } from "@cendekia/api-client/affairs";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Card, CardBody, CardHeader } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { NotebookIcon, StairsIcon, TrophyIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";

import { Facts } from "~/components/display/fact-list";
import { BackTitle } from "~/components/page/back-title";
import { LoadingPage } from "~/components/page/loading-page";

import { affairsApi, keys } from "../hooks/affairs-api";
import { AchievementList } from "./achievement-list";
import { PupilReports } from "./report-list";

/** What counts for one pupil this school year, and what they achieved. */
export function RecordPage({
  unit,
  studentId,
  onBack,
}: {
  unit: string;
  studentId: string;
  onBack: () => void;
}) {
  const query = useQuery({
    queryKey: keys.record(unit, studentId),
    queryFn: () => affairsApi.record(unit, studentId),
    // A child's record leaves memory with the screen.
    gcTime: 0,
  });
  if (query.data) return <PupilPage record={query.data} onBack={onBack} />;
  return (
    <LoadingPage query={query} title={m.aff_record()} back={m.aff_record_back()} onBack={onBack} />
  );
}

function PupilPage({ record, onBack }: { record: PupilRecord; onBack: () => void }) {
  const { pupil, className, points, step, reports, achievements } = record;
  return (
    <Page className="wrap-anywhere">
      <PageHeader
        title={
          <BackTitle back={m.aff_record_back()} onBack={onBack}>
            {pupil.name || m.aff_gone()}
          </BackTitle>
        }
        meta={[className || m.aff_no_class()]}
      />
      <Block className="grid items-start gap-3 @4xl:grid-cols-[2fr_1fr]">
        <div className="flex min-w-0 flex-col gap-3">
          <Card>
            <CardHeader title={m.aff_record_reports()} icon={<NotebookIcon />} />
            {reports.length ? (
              <PupilReports items={reports} />
            ) : (
              <EmptyState title={m.aff_record_clean()} />
            )}
          </Card>
          <Card>
            <CardHeader title={m.aff_ach()} icon={<TrophyIcon />} />
            {achievements.length ? (
              <AchievementList items={achievements} />
            ) : (
              <EmptyState icon={<TrophyIcon />} title={m.aff_record_no_achievement()} />
            )}
          </Card>
        </div>
        <Card className="max-@4xl:order-first">
          <CardHeader title={m.aff_steps()} icon={<StairsIcon />} />
          <CardBody>
            <Facts
              items={[
                { label: m.aff_record_year(), value: formatNumber(points), strong: true },
                { label: m.aff_record_step(), value: step?.action ?? m.aff_record_no_step() },
              ]}
            />
          </CardBody>
        </Card>
      </Block>
    </Page>
  );
}
