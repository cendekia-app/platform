import type { CompetencyMarkOutcome, CompetencyTestPage } from "@cendekia/api-client/vocational";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { DataList } from "@cendekia/ui/components/data-list";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { CertificateIcon, PencilSimpleIcon, UsersThreeIcon } from "@phosphor-icons/react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";

import { isClientError } from "~/api/errors";
import { Facts } from "~/components/display/fact-list";
import { ReasonDialog } from "~/components/forms/reason-dialog";
import { SaveBar } from "~/components/forms/save-bar";
import { TapChoice } from "~/components/forms/tap-choice";
import { BackTitle } from "~/components/page/back-title";
import { LoadingPage } from "~/components/page/loading-page";
import { shortPlainDay } from "~/lib/day-text";
import { outcomes, testPatterns } from "~/lib/vocational";

import { keys, vocationalApi } from "../hooks/vocational-api";
import {
  changesIn,
  type Draft,
  draftOf,
  type Drafts,
  resultsOf,
  withOutcome,
} from "../model/results";
import { testStanding } from "../model/standing";
import { TestSheet } from "./test-sheet";

type Props = { unit: string; id: string; canManage: boolean; onBack: () => void };

/** One competency test: who sits it, and how each of them did (0066 FR-012). */
export function TestPage(props: Props) {
  const { unit, id, onBack } = props;
  const query = useQuery({
    queryKey: keys.test(unit, id),
    queryFn: () => vocationalApi.test(unit, id),
    gcTime: 0,
  });
  if (query.data) return <OpenTest {...props} test={query.data} />;
  return (
    <LoadingPage query={query} title={m.voc_test()} back={m.voc_test_back()} onBack={onBack} />
  );
}

function OpenTest({ unit, test, canManage, onBack }: Props & { test: CompetencyTestPage }) {
  const client = useQueryClient();
  const [asked, ask] = useState<"change" | "cancel">();
  const { scheme, today, on, judged, cancelReason } = test;
  const standing = testStanding(test, today);
  const stands = cancelReason === undefined;
  const close = () => ask(undefined);
  const settle = (text: string) => {
    toast.success(text);
    close();
    return client.invalidateQueries({ queryKey: keys.all(unit) });
  };
  return (
    <Page className="wrap-anywhere">
      <PageHeader
        title={
          <BackTitle back={m.voc_test_back()} onBack={onBack}>
            {scheme}
          </BackTitle>
        }
        meta={[
          <Badge key="standing" tone={standing.tone}>
            {standing.name()}
          </Badge>,
        ]}
        actions={
          canManage &&
          stands &&
          !judged && (
            <>
              <Button
                variant="ghost"
                className="pointer-coarse:min-h-11"
                onClick={() => ask("cancel")}
              >
                {m.voc_test_cancel()}
              </Button>
              <Button className="pointer-coarse:min-h-11" onClick={() => ask("change")}>
                <PencilSimpleIcon aria-hidden />
                {m.voc_test_change()}
              </Button>
            </>
          )
        }
      />
      <Block className="grid items-start gap-3 @4xl:grid-cols-[2fr_3fr]">
        <Card>
          <CardHeader icon={<CertificateIcon />} title={m.voc_test()} />
          <div className="px-5 pb-3">
            <Facts items={factsOf(test)} />
          </div>
        </Card>
        {canManage && stands && on <= today ? (
          <Results
            {...{ unit, test }}
            onSaved={() => settle(m.voc_results_saved())}
            onStale={() => client.invalidateQueries({ queryKey: keys.test(unit, test.id) })}
          />
        ) : (
          <Sitters test={test} />
        )}
      </Block>
      {asked === "change" && (
        <TestSheet
          {...{ unit, test, today }}
          onSaved={() => void settle(m.voc_test_saved())}
          onClose={close}
        />
      )}
      {asked === "cancel" && (
        <ReasonDialog
          title={m.voc_test_cancel()}
          about={m.voc_test_cancel_about()}
          action={m.voc_test_cancel()}
          example={m.voc_test_cancel_example()}
          send={(reason) => vocationalApi.cancelTest(unit, test.id, reason)}
          onDone={() => void settle(m.voc_test_cancelled())}
          onClose={close}
        />
      )}
    </Page>
  );
}

const factsOf = (test: CompetencyTestPage) =>
  [
    { label: m.pkl_pattern(), value: testPatterns[test.pattern]() },
    { label: m.pkl_test_body(), value: test.body },
    { label: m.voc_examiner(), value: test.examiner },
    { label: m.voc_test_day(), value: shortPlainDay(test.on) },
    { label: m.pkl_test_place(), value: test.place },
    { label: m.grd_reason(), value: test.cancelReason ?? "" },
  ].filter(({ value }) => value !== "");

/** The pupils for somebody who only reads, or before the day of the test. */
const Sitters = ({ test: { sitters } }: { test: CompetencyTestPage }) => (
  <Card>
    <CardHeader icon={<UsersThreeIcon />} title={m.voc_sitters()} />
    <DataList
      columns={[
        { label: m.thf_pupil(), main: true },
        { label: m.pkl_certificate(), width: "w-44", hide: "@xl" },
        { label: m.pkl_score(), width: "w-20", align: "right", hide: "@md" },
        { label: m.voc_result(), width: "w-36", align: "right", strong: true },
      ]}
      rows={sitters.map(({ studentId, name, result }) => ({
        key: studentId,
        cells: [
          name,
          result?.certificate || "–",
          result?.score === undefined ? "–" : formatNumber(result.score),
          result ? (
            <Badge key="outcome" tone={outcomes[result.outcome].tone}>
              {outcomes[result.outcome].name()}
            </Badge>
          ) : (
            "–"
          ),
        ],
      }))}
    />
  </Card>
);

const choices = (Object.keys(outcomes) as CompetencyMarkOutcome[]).map((value) => ({
  value,
  label: outcomes[value].name(),
}));

/** Everybody's result on one page, saved together because the server takes all of them or none. */
function Results({
  unit,
  test,
  onSaved,
  onStale,
}: {
  unit: string;
  test: CompetencyTestPage;
  onSaved: () => Promise<void>;
  onStale: () => Promise<void>;
}) {
  const { sitters } = test;
  const [drafts, setDrafts] = useState<Drafts>({});
  const changes = changesIn(sitters, drafts);
  const { items, invalid } = resultsOf(sitters, drafts);
  const save = useMutation({
    gcTime: 0,
    mutationFn: () => vocationalApi.judge(unit, test, items),
    onSuccess: async () => {
      await onSaved();
      setDrafts({});
    },
    onError: (error) => {
      if (isClientError(error) && error.status === 412) void onStale();
    },
  });
  const set = (student: string, draft: Draft) => {
    save.reset();
    setDrafts({ ...drafts, [student]: draft });
  };
  return (
    <div className="flex min-w-0 flex-col gap-3">
      <Card>
        <CardHeader icon={<UsersThreeIcon />} title={m.voc_results()} />
        <fieldset disabled={save.isPending} className="min-w-0 divide-y divide-border px-5">
          {sitters.map((sitter) => (
            <SitterRow
              key={sitter.studentId}
              name={sitter.name}
              draft={drafts[sitter.studentId] ?? draftOf(sitter)}
              onChange={(draft) => set(sitter.studentId, draft)}
            />
          ))}
        </fieldset>
      </Card>
      {changes > 0 && (
        <SaveBar
          action={m.voc_results_save()}
          work={{
            changes,
            invalid,
            failure: save.error,
            stale: isClientError(save.error) && save.error.status === 412,
            saving: save.isPending,
            undo: () => {
              save.reset();
              setDrafts({});
            },
            save: () => save.mutate(),
          }}
        />
      )}
    </div>
  );
}

function SitterRow({
  name,
  draft,
  onChange,
}: {
  name: string;
  draft: Draft;
  onChange: (draft: Draft) => void;
}) {
  const { outcome, score, certificate } = draft;
  return (
    <div className="flex flex-col gap-3 py-4">
      <TapChoice
        label={name}
        options={choices}
        value={outcome}
        onChange={(next) => onChange(withOutcome(draft, next))}
      />
      {outcome && outcome !== "absent" && (
        <div className="flex flex-wrap gap-3">
          <Field label={m.pkl_score()} className="w-20">
            <Input
              inputMode="numeric"
              maxLength={3}
              aria-label={m.voc_score_of({ name })}
              value={score}
              onChange={(event) => onChange({ ...draft, score: event.target.value.trim() })}
            />
          </Field>
          {outcome === "competent" && (
            <Field label={m.pkl_certificate()} className="min-w-40 flex-1">
              <Input
                maxLength={100}
                aria-label={m.voc_certificate_of({ name })}
                value={certificate}
                onChange={(event) => onChange({ ...draft, certificate: event.target.value })}
              />
            </Field>
          )}
        </div>
      )}
    </div>
  );
}
