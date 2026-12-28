import type { ShuttleList, ShuttlePlan, ShuttleRoute } from "@cendekia/api-client/transport";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardBody, CardHeader } from "@cendekia/ui/components/card";
import { DateInput } from "@cendekia/ui/components/date-input";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Page, PageHeader, Block } from "@cendekia/ui/components/page";
import { SearchSelect } from "@cendekia/ui/components/search-select";
import { Select } from "@cendekia/ui/components/select";
import { useFormCheck } from "@cendekia/ui/lib/use-form-check";
import { ArrowLeftIcon, ArrowUpIcon, CheckIcon, XIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import { useMemo, useState } from "react";

import { readClassMembers, readClasses } from "~/api/class-members";
import { FormError, errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { Failure, type FormErrors } from "~/components/forms/form-sheet";
import { useCommand } from "~/components/forms/use-command";
import { formText } from "~/lib/form-text";

import { dispatch } from "../api/journeys";

type Rider = { studentId: string; name: string; stop: string };
function AddRider({
  unit,
  today,
  riders,
  add,
}: {
  unit: string;
  today: string;
  riders: Rider[];
  add: (one: Rider) => void;
}) {
  const [asked, ask] = useState("");
  const classes = useQuery({
    queryKey: ["class-pupils", unit, "classes"],
    queryFn: () => readClasses(unit, today),
  });
  const group = asked || classes.data?.items[0]?.id || "";
  const pupils = useQuery({
    queryKey: ["class-pupils", unit, "members", group],
    queryFn: () => readClassMembers(unit, classes.data?.semesterId ?? "", group),
    enabled: !!group,
    gcTime: 0,
  });
  return (
    <ListState query={classes} explain={errorMessage}>
      {({ items }) =>
        items.length ? (
          <div className="grid gap-3 sm:grid-cols-2">
            <Field label={m.hlq_from_class()}>
              <Select
                value={group}
                onValueChange={ask}
                options={items.map((p) => ({ value: p.id, label: p.name }))}
              />
            </Field>
            <ListState query={pupils} explain={errorMessage}>
              {(rows) => (
                <Field label={m.thf_pupil()}>
                  <SearchSelect
                    key={group + "-" + riders.length}
                    onValueChange={(id) => {
                      const student = rows.find((p) => p.studentId === id);
                      if (student) add({ studentId: id, name: student.studentName, stop: "" });
                    }}
                    options={rows
                      .filter((p) => !riders.some((r) => r.studentId === p.studentId))
                      .map((p) => ({ value: p.studentId, label: p.studentName }))}
                  />
                </Field>
              )}
            </ListState>
          </div>
        ) : (
          <p>{m.gate_no_class_hint()}</p>
        )
      }
    </ListState>
  );
}

function Expiry({
  name,
  label,
  initial,
  errors,
}: {
  name: string;
  label: string;
  initial?: string;
  errors: FormErrors;
}) {
  const [value, change] = useState(initial ?? "");
  return (
    <Field label={label} error={errors[name]}>
      <DateInput name={name} value={value} onChange={change} required pattern="\d{2}/\d{2}/\d{4}" />
    </Field>
  );
}
const providers = { school: m.trs_school, hired: m.trs_hired, municipal: m.trs_municipal };
function Vehicle({
  data,
  plan,
  errors,
}: {
  data: ShuttleList;
  plan?: ShuttlePlan;
  errors: FormErrors;
}) {
  const options = data.staff.map((p) => ({ value: p.id, label: p.name }));
  return (
    <>
      <Card>
        <CardHeader title={m.trs_vehicle()} />
        <CardBody>
          <div className="grid gap-4 sm:grid-cols-2">
            <Field label={m.trs_name()} error={errors.label}>
              <Input
                name="label"
                placeholder={m.trs_example()}
                maxLength={80}
                required
                defaultValue={plan?.label}
              />
            </Field>
            <Field label={m.trs_provider()}>
              <Select
                name="provider"
                defaultValue={plan?.provider ?? "school"}
                options={Object.entries(providers).map(([value, label]) => ({
                  value,
                  label: label(),
                }))}
              />
            </Field>
            <Field label={m.trs_plate()} error={errors.plate}>
              <Input name="plate" required maxLength={16} defaultValue={plan?.plate} />
            </Field>
            <Field label={m.trs_seats()} error={errors.seats}>
              <Input
                name="seats"
                required
                type="number"
                inputMode="numeric"
                min={1}
                max={100}
                defaultValue={plan?.seats}
              />
            </Field>
            <Field label={m.trs_driver()} error={errors.driverId}>
              <SearchSelect
                name="driverId"
                required
                options={options}
                defaultValue={plan?.driverId}
              />
            </Field>
            <Field
              label={m.trs_attendant()}
              hint={m.trs_attendant_hint()}
              error={errors.attendantId}
            >
              <SearchSelect
                name="attendantId"
                required
                options={options}
                defaultValue={plan?.attendantId}
              />
            </Field>
          </div>
        </CardBody>
      </Card>
      <Card>
        <CardHeader title={m.trs_papers()} />
        <CardBody>
          <div className="grid gap-4 md:grid-cols-3">
            <Expiry
              name="registration"
              label={m.trs_registration()}
              errors={errors}
              initial={plan?.registration}
            />
            <Expiry
              name="inspection"
              label={m.trs_inspection()}
              errors={errors}
              initial={plan?.inspection}
            />
            <Expiry
              name="licence"
              label={m.trs_licence()}
              errors={errors}
              initial={plan?.licence}
            />
          </div>
        </CardBody>
      </Card>
    </>
  );
}

function planOf(form: FormData, riders: Rider[]): ShuttlePlan {
  const field = (name: string) => formText(form, name);
  const until = (name: string) => field(name).split("/").toReversed().join("-");
  const driverId = field("driverId"),
    attendantId = field("attendantId"),
    seats = Number(field("seats"));
  if (!driverId || !attendantId || driverId === attendantId) throw new FormError(m.trs_two());
  if (!riders.length) throw new FormError(m.trs_none());
  if (riders.length > seats) throw new FormError(m.trs_capacity());
  return {
    driverId,
    attendantId,
    seats,
    label: field("label"),
    plate: field("plate"),
    provider: field("provider") as ShuttlePlan["provider"],
    registration: until("registration"),
    inspection: until("inspection"),
    licence: until("licence"),
    archived: false,
    riders: riders.map(({ studentId, stop }) => ({ studentId, stop: stop.trim() })),
  };
}

function Stops({
  unit,
  today,
  riders,
  replace,
  errors,
}: {
  unit: string;
  today: string;
  riders: Rider[];
  replace: (rows: Rider[]) => void;
  errors: FormErrors;
}) {
  return (
    <Card>
      <CardHeader title={m.trs_stops()} />
      <CardBody>
        <div className="grid gap-3">
          <p className="text-sm text-muted-foreground">
            {m.trs_stops_hint()} {m.trs_meeting()}
          </p>
          {riders.map((row, i) => (
            <div key={row.studentId} className="flex items-end gap-2">
              <div className="min-w-0 flex-1 wrap-anywhere">
                <Field label={formatNumber(i + 1) + ". " + row.name} error={errors["stop" + i]}>
                  <Input
                    aria-label={m.trs_stop() + " " + row.name}
                    name={"stop" + i}
                    placeholder={m.trs_stop()}
                    maxLength={80}
                    required
                    value={row.stop}
                    onChange={(e) =>
                      replace(
                        riders.map((r) => (r === row ? { ...r, stop: e.currentTarget.value } : r)),
                      )
                    }
                  />
                </Field>
              </div>
              {i > 0 && (
                <Button
                  type="button"
                  aria-label={m.trs_move({ name: row.name })}
                  onClick={() => {
                    const next = riders.toSpliced(i, 1);
                    next.splice(i - 1, 0, row);
                    replace(next);
                  }}
                >
                  <ArrowUpIcon />
                </Button>
              )}
              <Button
                type="button"
                aria-label={m.trs_remove({ name: row.name })}
                onClick={() => replace(riders.filter((r) => r !== row))}
              >
                <XIcon />
              </Button>
            </div>
          ))}
          <AddRider
            unit={unit}
            today={today}
            riders={riders}
            add={(row) => replace([...riders, row])}
          />
          <p className="text-sm text-muted-foreground">{m.trs_consent()}</p>
        </div>
      </CardBody>
    </Card>
  );
}
export function PlanEntry({
  unit,
  data,
  route,
  close,
  done,
}: {
  unit: string;
  data: ShuttleList;
  route?: ShuttleRoute;
  close: () => void;
  done: (id: string) => void;
}) {
  const [riders, set] = useState<Rider[]>(
    () =>
      route?.plan.riders.map((r) => ({
        ...r,
        name: data.pupils.find((p) => p.id === r.studentId)?.name ?? m.trs_missing(),
      })) ?? [],
  );
  const [dirty, touch] = useState(false);
  const { check, errors, clear } = useFormCheck();
  const command = useCommand({
    send: (key: string, form: FormData) => dispatch(unit).save(key, planOf(form, riders), route),
    done: (saved) => done(saved.id),
  });
  function changed() {
    touch(true);
    clear();
    command.changed();
  }
  function replace(next: Rider[]) {
    set(next);
    changed();
  }
  const back = useMemo(
    () => (
      <Button
        disabled={command.busy}
        onClick={() => {
          if (!dirty || window.confirm(m.policy_discard_title())) close();
        }}
      >
        <ArrowLeftIcon />
        {m.prc_cancel()}
      </Button>
    ),
    [close, dirty, command.busy],
  );
  return (
    <Page>
      <PageHeader title={route ? m.trs_edit() : m.trs_add()} actions={back} />
      <Block>
        <form
          autoComplete="off"
          noValidate
          onChange={changed}
          onSubmit={(event) => {
            event.preventDefault();
            if (check(event.currentTarget)) command.run(new FormData(event.currentTarget));
          }}
        >
          <fieldset disabled={command.busy} className="grid min-w-0 gap-3">
            <Vehicle data={data} plan={route?.plan} errors={errors} />
            <Stops unit={unit} today={data.day} riders={riders} replace={replace} errors={errors} />
            <div className="sticky bottom-0 grid gap-2 rounded-2xl bg-card p-4 ring-hairline sm:flex sm:items-center sm:justify-between">
              <strong aria-live="polite" className="tabular-nums">
                {m.trs_count({ n: formatNumber(riders.length) })}
              </strong>
              <Failure text={command.failure} />
              <Button variant="primary" type="submit" loading={command.busy}>
                <CheckIcon />
                {m.trs_save()}
              </Button>
            </div>
          </fieldset>
        </form>
      </Block>
    </Page>
  );
}
