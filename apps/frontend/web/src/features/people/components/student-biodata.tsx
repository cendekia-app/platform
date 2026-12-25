import type { BiodataPart, Student } from "@cendekia/api-client/people";
import { m } from "@cendekia/i18n/messages";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { ClipboardTextIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";

import { ListState } from "~/components/directory/directory-card";
import { AnswerParts } from "~/components/forms/answer-parts";

import { biodata, savePart, sensitivePart } from "../hooks/biodata-api";
import type { BiodataAccess } from "../model/biodata";
import { studentProblem } from "../model/student-status";

type Props = { unit: string; student: Student; can: BiodataAccess };

/** The long biodata of a pupil, one row per part. Sensitive parts are fetched only when somebody opens them. */
export function StudentBiodata({ unit, student, can }: Props) {
  const query = useQuery({
    queryKey: ["student-biodata", unit, student.id],
    queryFn: () => biodata(unit, student.id),
    gcTime: 0,
  });
  const writes = (part: BiodataPart) =>
    student.status === "active" && (part.sensitive ? can.editSensitive : can.edit);
  return (
    <Card>
      <CardHeader icon={<ClipboardTextIcon />} title={m.bio_title()} />
      <ListState query={query} explain={studentProblem}>
        {(parts) => (
          <div className="px-5 pb-2">
            <AnswerParts
              parts={parts.filter(({ sensitive }) => !sensitive || can.sensitive)}
              writes={writes}
              open={(part) => sensitivePart(unit, student.id, part.key)}
              save={(part, answers) => savePart(unit, student.id, part, answers)}
              onSaved={() => void query.refetch()}
              explain={studentProblem}
            />
          </div>
        )}
      </ListState>
    </Card>
  );
}
