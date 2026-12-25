import type { ApiKeyDataItem, IssuedApiKey } from "@cendekia/api-client/integration";
import { formatIsoDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { ChoiceGroup, ChoiceItem } from "@cendekia/ui/components/choice-group";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { type FormStep, StepDialog } from "~/components/forms/step-dialog";
import { plainDay } from "~/lib/day-text";
import { formText } from "~/lib/form-text";
import { asTimeZone, unitZoneQuery } from "~/lib/pin-lock";
import { addDays } from "~/lib/week";

import { integrationApi } from "../hooks/integration-api";
import { allData, dataKinds, dataNames } from "../model/standing";
import { Choices } from "./choices";

/** The operator asks for a key: who reads, what, and until when (UX-001). */
export function KeyDialog({
  unit,
  onSaved,
  onClose,
}: {
  unit: string;
  onSaved: (made: IssuedApiKey) => void;
  onClose: () => void;
}) {
  const [test, setTest] = useState(false);
  const [data, setData] = useState<ApiKeyDataItem[]>(["classes"]);
  const [now] = useState(() => new Date());
  const today = formatIsoDate(now, { timeZone: asTimeZone(useQuery(unitZoneQuery(unit)).data) });
  const steps: FormStep[] = [
    {
      key: "receiver",
      label: m.api_step_receiver(),
      fields: (errors) => (
        <>
          <Field label={m.api_receiver()} error={errors.receiver}>
            <Input
              name="receiver"
              required
              maxLength={100}
              pattern=".*\S.*"
              placeholder={m.api_receiver_example()}
            />
          </Field>
          <Field label={m.api_purpose()} error={errors.purpose}>
            <Input
              name="purpose"
              required
              maxLength={300}
              pattern=".*\S.*"
              placeholder={m.api_purpose_example()}
            />
          </Field>
        </>
      ),
    },
    {
      key: "data",
      label: m.api_step_data(),
      missing: () => (data.length ? undefined : m.api_data_missing()),
      fields: (errors, changed) => (
        <>
          <Field label={m.api_kind()}>
            <ChoiceGroup
              value={test ? "test" : "live"}
              onValueChange={(kind) => {
                changed();
                setTest(kind === "test");
              }}
            >
              <ChoiceItem value="live">
                <span className="block font-medium">{m.api_kind_live()}</span>
                <span className="block text-muted-foreground">{m.api_kind_live_about()}</span>
              </ChoiceItem>
              <ChoiceItem value="test">
                <span className="block font-medium">{m.api_kind_test()}</span>
                <span className="block text-muted-foreground">{m.api_kind_test_about()}</span>
              </ChoiceItem>
            </ChoiceGroup>
          </Field>
          <Choices
            label={m.api_data()}
            options={allData.map((value) => ({ value, label: dataKinds[value].about() }))}
            value={data}
            onChange={(next) => {
              changed();
              setData(next);
            }}
          />
          <Field label={m.api_until()} hint={m.api_until_hint()} error={errors.expiresOn}>
            <DatePicker
              name="expiresOn"
              required
              today={today}
              min={addDays(today, 1)}
              max={addDays(today, 366)}
              onChange={changed}
            />
          </Field>
        </>
      ),
    },
  ];
  return (
    <StepDialog
      title={m.api_ask()}
      submit={test ? m.api_make_test() : m.api_ask()}
      steps={steps}
      review={(form) => [
        { label: m.api_receiver(), value: formText(form, "receiver") },
        { label: m.api_purpose(), value: formText(form, "purpose") },
        { label: m.api_kind(), value: test ? m.api_kind_test() : m.api_kind_live() },
        { label: m.api_data(), value: dataNames(data).join(", ") },
        { label: m.api_until(), value: plainDay(formText(form, "expiresOn")) },
      ]}
      send={(key, form) =>
        integrationApi.askKey(unit, key, {
          receiver: formText(form, "receiver"),
          purpose: formText(form, "purpose"),
          data,
          test,
          expiresOn: formText(form, "expiresOn"),
        })
      }
      onSaved={onSaved}
      onClose={onClose}
    />
  );
}
