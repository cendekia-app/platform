import { formatDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Card } from "@cendekia/ui/components/card";
import { DataList, type DataColumn } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import type { Found } from "~/components/directory/person-picker";

import { consentOf } from "../hooks/privacy-api";
import { answersOf, guardiansOf, type Answer, type Guardian } from "../model/consent";
import { isNotOpen } from "../model/requests";
import { AnswerBadge } from "./answer-badge";
import { ConsentSheet } from "./consent-sheet";
import { NotOpenYet } from "./not-open-yet";
import { SubjectPicker } from "./subject-picker";

const columns: DataColumn[] = [
  { label: m.privacy_purpose(), main: true },
  { label: m.privacy_date(), width: "w-32", hide: "@xl" },
  { label: m.privacy_answer(), width: "w-28", strong: true },
];

/** One child at a time: each guardian's standing answer to every use of data that needs their consent. */
export function ConsentPanel({ unit, canRecord }: { unit: string; canRecord: boolean }) {
  const [student, setStudent] = useState<Found>();
  return (
    <>
      <Card className="p-4">
        <div className="max-w-md">
          <SubjectPicker
            unit={unit}
            kind="student"
            label={m.privacy_subject_student()}
            picked={student}
            onPick={setStudent}
          />
        </div>
      </Card>
      {student ? (
        <Answers key={student.id} unit={unit} student={student} canRecord={canRecord} />
      ) : (
        <Card>
          <EmptyState
            title={m.privacy_consent_choose()}
            description={m.privacy_consent_choose_next()}
          />
        </Card>
      )}
    </>
  );
}

function Answers({
  unit,
  student,
  canRecord,
}: {
  unit: string;
  student: Found;
  canRecord: boolean;
}) {
  const cache = useQueryClient();
  const [opened, setOpened] = useState<{ guardian: Guardian; answer: Answer }>();
  const queryKey = ["privacy-consent", unit, student.id];
  const query = useQuery({
    queryKey,
    queryFn: () => consentOf(unit, student.id),
    gcTime: 0,
    retry: (count, error) => !isNotOpen(error) && count < 2,
  });
  if (isNotOpen(query.error)) return <NotOpenYet />;
  const guardians = query.data ? guardiansOf(query.data.links, query.data.latest) : [];
  return (
    <>
      <ListState
        query={query}
        explain={errorMessage}
        empty={
          query.data && guardians.length === 0 ? (
            <Card>
              <EmptyState
                title={m.privacy_no_guardian()}
                description={m.privacy_no_guardian_next()}
              />
            </Card>
          ) : undefined
        }
      >
        {({ purposes, latest }) =>
          guardians.map((guardian) => {
            const answers = answersOf(guardian.guardianId, purposes, latest);
            return (
              <Card key={guardian.guardianId}>
                <h2 className="border-b px-4 py-3 font-semibold wrap-anywhere">{guardian.name}</h2>
                {answers.length === 0 ? (
                  <EmptyState
                    title={m.privacy_no_purpose()}
                    description={m.privacy_no_purpose_next()}
                  />
                ) : (
                  <DataList
                    columns={columns}
                    rows={answers.map((answer) => ({
                      key: answer.purpose.id,
                      onClick: () => setOpened({ guardian, answer }),
                      cells: [
                        <span key="purpose" className="min-w-0 wrap-anywhere">
                          {answer.purpose.title}
                        </span>,
                        answer.decision ? formatDate(new Date(answer.decision.decidedOn)) : "–",
                        <AnswerBadge key="answer" answer={answer} />,
                      ],
                    }))}
                  />
                )}
              </Card>
            );
          })
        }
      </ListState>
      {opened && (
        <ConsentSheet
          unit={unit}
          student={student}
          canRecord={canRecord}
          {...opened}
          onClose={(saved) => {
            setOpened(undefined);
            if (saved) void cache.invalidateQueries({ queryKey });
          }}
        />
      )}
    </>
  );
}
