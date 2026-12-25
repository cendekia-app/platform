import type { LibraryLoan } from "@cendekia/api-client/library";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { DataList } from "@cendekia/ui/components/data-list";
import { Block } from "@cendekia/ui/components/page";
import { ArrowUUpLeftIcon } from "@phosphor-icons/react";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage } from "~/api/errors";

import { libraryApi } from "../hooks/library-api";
import { inPlace } from "../hooks/use-lending";
import { groupOf, lateText, nameOf, type Answer } from "../model/loan";
import { ScanForm } from "./scan-form";

const returnIcon = <ArrowUUpLeftIcon />;

/** Takes books back, whoever brings them: one scan for each book. */
export function ReturnDesk({ unit }: { unit: string }) {
  const client = useQueryClient();
  const [answer, setAnswer] = useState<Answer>();
  const [returned, setReturned] = useState<readonly LibraryLoan[]>([]);
  const back = useMutation({
    gcTime: 0,
    meta: inPlace,
    mutationFn: (code: string) => libraryApi.takeBack(unit, code),
    onSuccess: (loan) => {
      setReturned((before) => [loan, ...before]);
      setAnswer({ ok: true, text: m.lib_returned({ title: loan.title }) });
      void client.invalidateQueries({ queryKey: ["library", unit] });
    },
    onError: (error) => setAnswer({ ok: false, text: errorMessage(error) }),
  });
  return (
    <Block className="grid items-start gap-3 lg:grid-cols-2">
      <Card>
        <ScanForm
          label={m.lib_scan_book()}
          submit={m.lib_return()}
          busy={back.isPending}
          answer={answer}
          onAnswer={setAnswer}
          onScan={(code) => {
            if ("card" in code) return setAnswer({ ok: false, text: m.lib_not_a_book() });
            setAnswer(undefined);
            return back.mutate(code.copy);
          }}
        />
      </Card>
      {returned.length > 0 && (
        <Card>
          <CardHeader icon={returnIcon} title={m.lib_just_returned()} />
          <DataList
            columns={[
              { label: m.lib_book(), main: true },
              { label: m.lib_condition(), width: "w-32", strong: true },
            ]}
            rows={returned.map((loan) => ({
              key: loan.id,
              cells: [
                <span key="book" className="flex min-w-0 flex-col">
                  <span className="line-clamp-2">{loan.title}</span>
                  <span className="font-normal text-muted-foreground">
                    {`${nameOf(loan.reader)}, ${groupOf(loan.reader)}`}
                  </span>
                </span>,
                loan.lateDays > 0 ? (
                  <Badge key="late" tone="danger">
                    {lateText(loan.lateDays)}
                  </Badge>
                ) : (
                  <Badge key="late" tone="success">
                    {m.lib_on_time()}
                  </Badge>
                ),
              ],
            }))}
          />
        </Card>
      )}
    </Block>
  );
}
