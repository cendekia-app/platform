import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { CalendarDaysIcon } from "@heroicons/react/24/outline";
import { useMemo } from "react";

import { DataList } from "~/components/common/data-list";
import { ChartCard } from "~/components/dashboard/chart-card";
import { Notice } from "~/components/feedback/notice";
import { Bento } from "~/components/page/bento";
import { Block, Page, PageHeader } from "~/components/page/page";

import { demoFamilyData } from "../hooks/demo-family";
import {
  AttendanceCard,
  BillsCard,
  buildFamilyStats,
  CanteenCard,
  ExamsCard,
  GradesCard,
  NewsCard,
  RecentCard,
  SavingsCard,
} from "./family-home-cards";
import { FamilyLiveGate } from "./family-live-gate";

export function GuardianHomePage({
  unitName,
  onNavigate,
}: {
  unitName?: string | null;
  onNavigate?: (route: string) => void;
}) {
  if (import.meta.env.VITE_API_MOCK !== "true") {
    return <FamilyLiveGate title={m.nav_child_school()} />;
  }
  return <GuardianHomeView unitName={unitName} onNavigate={onNavigate ?? (() => {})} />;
}

function GuardianHomeView({
  unitName,
  onNavigate,
}: {
  unitName?: string | null;
  onNavigate: (route: string) => void;
}) {
  const { child, charges } = demoFamilyData(unitName);
  const pending = charges.find((charge) => charge.state === "approve");
  const upcoming = charges.filter(
    (charge) => charge.state === "approve" || charge.state === "auto",
  );
  const stats = buildFamilyStats("guardian", child);

  const noticeAction = useMemo(
    () => (
      <Button size="sm" variant="secondary" onClick={() => onNavigate("/family-savings/charges")}>
        {m.family_view()}
      </Button>
    ),
    [onNavigate],
  );

  return (
    <Page>
      <PageHeader title={child.name} meta={[m.family_semester()]} />

      {pending && (
        <Block>
          <Notice
            tone="warning"
            title={`${pending.title}, ${formatRupiah(pending.amount)}`}
            action={noticeAction}
          >
            Setujui atau tolak dengan PIN wali di meja tabungan. Acara {pending.date}.
          </Notice>
        </Block>
      )}

      <Block className="grid grid-cols-2 gap-3 @5xl:grid-cols-4">{stats}</Block>

      <Bento
        items={[
          { key: "news", size: "wide", render: (c) => <NewsCard key="news" className={c} /> },
          {
            key: "attendance",
            size: "narrow",
            render: (c) => <AttendanceCard key="attendance" className={c} />,
          },
          {
            key: "grades",
            size: "narrow",
            render: (c) => <GradesCard key="grades" className={c} />,
          },
          {
            key: "exams",
            size: "narrow",
            render: (c) => <ExamsCard key="exams" className={c} />,
          },
          {
            key: "canteen",
            size: "narrow",
            render: (c) => <CanteenCard key="canteen" who="guardian" child={child} className={c} />,
          },
          { key: "bills", size: "wide", render: (c) => <BillsCard key="bills" className={c} /> },
          {
            key: "upcoming",
            size: "narrow",
            render: (c) => (
              <ChartCard
                key="upcoming"
                className={c}
                icon={CalendarDaysIcon}
                title="Akan dipotong"
                figure={upcoming.length}
                all="/family-savings/charges"
              >
                <DataList
                  columns={[
                    { label: "Potongan", main: true },
                    { label: "PIN", width: "w-24" },
                    { label: "Jumlah", width: "w-20", align: "right", strong: true },
                  ]}
                  rows={upcoming.map((charge) => ({
                    key: charge.id,
                    cells: [
                      <span key="t" className="truncate" title={charge.date}>
                        {charge.title}
                      </span>,
                      charge.state === "approve" ? (
                        <Badge key="b" tone="warning">
                          Menunggu
                        </Badge>
                      ) : (
                        <Badge key="b" tone="success">
                          Disetujui
                        </Badge>
                      ),
                      formatRupiah(charge.amount),
                    ],
                  }))}
                />
              </ChartCard>
            ),
          },
          {
            key: "savings",
            size: "wide",
            render: (c) => <SavingsCard key="savings" child={child} className={c} />,
          },
          {
            key: "recent",
            size: "narrow",
            render: (c) => <RecentCard key="recent" who="guardian" className={c} />,
          },
        ]}
      />
    </Page>
  );
}
