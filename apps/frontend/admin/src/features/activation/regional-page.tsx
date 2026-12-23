import { RecordRegionalCheckBody } from "@cendekia/contracts/finance";
import { formatIsoDate, formatDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader, CardBody } from "@cendekia/ui/components/card";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Select } from "@cendekia/ui/components/select";
import { Textarea } from "@cendekia/ui/components/textarea";
import { useEffect, useState, type FormEvent } from "react";

import { consoleError, forbidden } from "./hooks/console-api";
import { useRegional } from "./hooks/use-regional";
import { regionalStatus } from "./model/regional";

export function RegionalPage() {
  const [unit, setUnit] = useState("");
  const [busy, setBusy] = useState(false);
  return (
    <>
      <h1 className="text-2xl font-semibold">{m.regional_title()}</h1>
      <Field label={m.activation_unit()}>
        <Input
          disabled={busy}
          required
          pattern="[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}"
          onChange={(event) =>
            setUnit(event.currentTarget.validity.valid ? event.currentTarget.value : "")
          }
        />
      </Field>
      {unit && <RegionalReview key={unit} unit={unit} onBusy={setBusy} />}
    </>
  );
}

function RegionalReview({ unit, onBusy }: { unit: string; onBusy: (busy: boolean) => void }) {
  const { history, save } = useRegional(unit);
  const [invalid, setInvalid] = useState(false);
  const [today, setToday] = useState(() => formatIsoDate(new Date()));
  useEffect(() => {
    const timer = window.setInterval(() => setToday(formatIsoDate(new Date())), 60000);
    return () => window.clearInterval(timer);
  }, []);
  const outcomes = outcomeLabels();
  const edited = () => {
    setInvalid(false);
    save.reset();
  };
  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const form = event.currentTarget;
    const parsed = RecordRegionalCheckBody.safeParse({
      ...Object.fromEntries(new FormData(form)),
      scope: "school_held_voluntary_savings",
    });
    if (!parsed.success || parsed.data.reviewBy <= parsed.data.checkedOn) {
      setInvalid(true);
      return;
    }
    const input = parsed.data;
    if (
      !window.confirm(
        m.regional_confirm({
          unit,
          date: input.checkedOn,
          outcome: outcomes[input.outcome],
          region: input.region,
        }),
      )
    )
      return;
    onBusy(true);
    try {
      await save.mutateAsync(input);
      form.reset();
    } catch {
      return;
    } finally {
      onBusy(false);
    }
  }
  if (forbidden(history.error) || forbidden(save.error))
    return <p role="alert">{m.console_denied()}</p>;
  if (history.isPending)
    return <output className="rounded-md bg-muted p-4">{m.activation_loading()}</output>;
  if (history.error)
    return (
      <div role="alert">
        {consoleError(history.error)}{" "}
        <Button onClick={() => void history.refetch()}>{m.activation_retry()}</Button>
      </div>
    );
  return (
    <div className="grid items-start gap-5 lg:grid-cols-2">
      <RegionalHistory history={history} today={today} />
      <Card>
        <CardHeader title={m.regional_save()} />
        <CardBody>
          <form onSubmit={(event) => void submit(event)} onChange={edited}>
            <fieldset className="grid min-w-0 gap-4" disabled={save.isPending}>
              <p className="text-sm text-muted-foreground">{m.regional_scope()}</p>
              <Field label={m.regional_region()}>
                <Input required name="region" minLength={2} maxLength={100} />
              </Field>
              <Field label={m.regional_authority()}>
                <Input required name="authority" maxLength={200} />
              </Field>
              <Field label={m.regional_checked()}>
                <DatePicker
                  required
                  name="checkedOn"
                  defaultValue={today}
                  today={today}
                  onChange={edited}
                />
              </Field>
              <Field label={m.regional_review()}>
                <DatePicker required name="reviewBy" today={today} onChange={edited} />
              </Field>
              <Field label={m.regional_sources()} hint={m.regional_source_hint()}>
                <Textarea required name="sources" minLength={20} maxLength={2000} />
              </Field>
              <Field label={m.regional_outcome()}>
                <Select
                  name="outcome"
                  required
                  defaultValue="unresolved"
                  options={Object.entries(outcomes).map(([value, label]) => ({ value, label }))}
                />
              </Field>
              {(invalid || save.error) && (
                <p role="alert">{invalid ? m.regional_invalid() : consoleError(save.error)}</p>
              )}
              {save.isSuccess && <output>{m.regional_saved()}</output>}
              <Button type="submit" variant="primary" loading={save.isPending}>
                {m.regional_save()}
              </Button>
            </fieldset>
          </form>
        </CardBody>
      </Card>
    </div>
  );
}

function outcomeLabels() {
  return {
    unresolved: m.regional_unresolved(),
    ban_found: m.regional_ban(),
    no_ban_found: m.regional_clear(),
  };
}

function RegionalHistory({
  history,
  today,
}: {
  history: ReturnType<typeof useRegional>["history"];
  today: string;
}) {
  const outcomes = outcomeLabels();
  const labels = { ...outcomes, expired: m.regional_expired(), future: m.regional_future() };
  const rows = history.data?.pages.flatMap((page) => page.items) ?? [];
  return (
    <Card>
      <CardHeader title={m.regional_history()} />
      <CardBody>
        {rows.length === 0 && <p>{m.regional_empty()}</p>}
        <ol className="divide-y">
          {rows.map((row, index) => (
            <li key={row.id} className="grid gap-2 py-4 text-sm wrap-anywhere">
              <strong>
                {row.region} {index !== 0 && outcomes[row.outcome]}
              </strong>
              {index === 0 && (
                <output className="font-medium text-primary">
                  {labels[regionalStatus(row, today)]}
                </output>
              )}
              <p>
                {row.authority} · {formatDate(new Date(row.checkedOn))}
              </p>
              <p>
                {m.regional_review()} {formatDate(new Date(row.reviewBy))}
              </p>
              <p className="whitespace-pre-wrap">{row.sources}</p>
            </li>
          ))}
        </ol>
        {history.hasNextPage && (
          <Button loading={history.isFetchingNextPage} onClick={() => void history.fetchNextPage()}>
            {m.activation_more()}
          </Button>
        )}
      </CardBody>
    </Card>
  );
}
