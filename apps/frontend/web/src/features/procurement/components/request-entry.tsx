import type { RepairJob, PurchaseLine, PurchaseRules } from "@cendekia/api-client/procurement";
import { formatNumber, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardBody, CardHeader } from "@cendekia/ui/components/card";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { RupiahInput } from "@cendekia/ui/components/rupiah-input";
import { Select } from "@cendekia/ui/components/select";
import { useFormCheck } from "@cendekia/ui/lib/use-form-check";
import {
  ArrowLeftIcon,
  ClipboardTextIcon,
  PaperPlaneTiltIcon,
  PlusIcon,
  TrashIcon,
} from "@phosphor-icons/react";
import { useMemo, useState } from "react";

import { FormError } from "~/api/errors";
import { PasteTableSheet } from "~/components/data-transfer/paste-table-sheet";
import { Failure, FormDialog, type FormErrors } from "~/components/forms/form-sheet";
import { useCommand } from "~/components/forms/use-command";
import { formText } from "~/lib/form-text";

import { rupiah } from "../model/fields";
import { estimated, importedLines } from "../model/register";
import { type ActionProps, Price, TextField } from "./controls";

function Limit({
  name,
  label,
  initial,
  configured,
  errors,
}: {
  name: string;
  label: string;
  initial?: number;
  configured: boolean;
  errors: FormErrors;
}) {
  const [mode, set] = useState(configured ? (initial ? "yes" : "no") : "");
  return (
    <div className="grid min-w-0 gap-2">
      <Field label={label} error={errors[name + "Mode"]}>
        <Select
          name={name + "Mode"}
          required
          placeholder={m.prc_choose()}
          value={mode}
          onValueChange={set}
          options={[
            { value: "no", label: m.prc_without() },
            { value: "yes", label: m.prc_with() },
          ]}
        />
      </Field>
      {mode === "yes" && (
        <Price name={name} label={m.prc_limit()} errors={errors} initial={initial} />
      )}
    </div>
  );
}

export function RulesForm({
  api,
  rules,
  version,
  done,
  close,
}: ActionProps & { rules?: PurchaseRules; version: number }) {
  return (
    <FormDialog
      title={m.prc_policies()}
      description={m.prc_rule_hint()}
      submit={m.prc_save_rules()}
      onClose={close}
      onSaved={() => done(m.prc_rules_saved())}
      send={(key, form) => {
        if (!form.get("foundationMode") || !form.get("compareMode"))
          throw new FormError(m.form_required());
        return api.setPurchaseRules(key, version, {
          reference: formText(form, "reference"),
          foundationAbove: rupiah(form, "foundation") || undefined,
          compareAbove: rupiah(form, "compare") || undefined,
        });
      }}
    >
      {(errors) => (
        <>
          <Field label={m.prc_rule_ref()} error={errors.reference}>
            <Input name="reference" maxLength={100} required defaultValue={rules?.reference} />
          </Field>
          <Limit
            configured={!!rules}
            label={m.prc_foundation_limit()}
            name="foundation"
            initial={rules?.foundationAbove}
            errors={errors}
          />
          <Limit
            configured={!!rules}
            label={m.prc_compare_limit()}
            name="compare"
            initial={rules?.compareAbove}
            errors={errors}
          />
        </>
      )}
    </FormDialog>
  );
}

const draftLine = (line: PurchaseLine = { item: "", quantity: 1, unitAmount: 0 }) => ({
  ...line,
  key: crypto.randomUUID(),
});

type Line = ReturnType<typeof draftLine>;
function Items({
  lines,
  replace,
  errors,
  open,
}: {
  lines: Line[];
  replace: (rows: Line[]) => void;
  errors: FormErrors;
  open: (value: boolean) => void;
}) {
  const add = useMemo(
    () => (
      <Button type="button" onClick={() => open(true)}>
        <ClipboardTextIcon />
        {m.prc_import()}
      </Button>
    ),
    [open],
  );
  return (
    <Card>
      <CardHeader title={m.prc_lines()} actions={add} />
      <CardBody>
        <div className="divide-y">
          {lines.map((line, index) => {
            const n = formatNumber(index + 1);
            function update(patch: Partial<PurchaseLine>) {
              replace(lines.map((row) => (row === line ? { ...line, ...patch } : row)));
            }
            return (
              <div
                key={line.key}
                className="grid min-w-0 grid-cols-[minmax(4rem,1fr)_minmax(0,2fr)] items-end gap-3 py-4 first:pt-0 lg:grid-cols-[minmax(0,1fr)_7rem_12rem_3rem]"
              >
                <div className="col-span-2 lg:col-span-1">
                  <Field label={m.prc_line({ n })} error={errors["item" + n]}>
                    <Input
                      name={"item" + n}
                      value={line.item}
                      required
                      maxLength={120}
                      placeholder={m.prc_item_hint()}
                      onChange={(e) => update({ item: e.target.value })}
                    />
                  </Field>
                </div>
                <Field label={m.prc_qty()} error={errors["qty" + n]}>
                  <Input
                    type="number"
                    name={"qty" + n}
                    inputMode="numeric"
                    min={1}
                    max={100000}
                    step={1}
                    value={line.quantity || ""}
                    onChange={(e) => update({ quantity: Number(e.target.value) })}
                    required
                  />
                </Field>
                <Field label={m.prc_unit_price()} error={errors["price" + n]}>
                  <RupiahInput
                    required
                    name={"price" + n}
                    value={line.unitAmount}
                    onValueChange={(unitAmount) => update({ unitAmount })}
                  />
                </Field>
                {lines.length > 1 && (
                  <Button
                    type="button"
                    aria-label={m.prc_remove_line({ n })}
                    onClick={() => replace(lines.filter((l) => l !== line))}
                  >
                    <TrashIcon />
                  </Button>
                )}
              </div>
            );
          })}
        </div>
        {lines.length < 30 && (
          <Button type="button" onClick={() => replace([...lines, draftLine()])}>
            <PlusIcon />
            {m.prc_add_line()}
          </Button>
        )}
      </CardBody>
    </Card>
  );
}
export function RequestEntry({ api, done, close, job }: ActionProps & { job?: RepairJob }) {
  const [lines, set] = useState(() => [draftLine()]);
  const [paste, open] = useState(false);
  const [dirty, touch] = useState(false);
  const { errors, check, clear } = useFormCheck();
  const command = useCommand({
    send: (key: string, form: FormData) => {
      if (estimated(lines) === undefined) throw new FormError(m.prc_over());
      const request = {
        budget: formText(form, "budget"),
        reason: formText(form, "reason"),
        lines: lines.map(({ item, quantity, unitAmount }) => ({
          item: item.trim(),
          quantity,
          unitAmount,
        })),
      };
      return job ? api.requestRepairParts(key, job, request) : api.requestPurchase(key, request);
    },
    done: () => done(m.prc_submit_done()),
  });
  function changed() {
    clear();
    command.changed();
    touch(true);
  }
  function replace(next: typeof lines) {
    set(next);
    changed();
  }
  const total = estimated(lines);
  const previous = lines.filter((l) => l.item || l.unitAmount || l.quantity !== 1);
  const back = useMemo(() => {
    function cancel() {
      if (!dirty || window.confirm(m.policy_discard_title())) close();
    }
    return (
      <Button disabled={command.busy} onClick={cancel}>
        <ArrowLeftIcon />
        {m.prc_cancel()}
      </Button>
    );
  }, [dirty, command.busy, close]);
  return (
    <Page>
      <PageHeader title={m.prc_draft()} actions={back} />
      <Block>
        <form
          noValidate
          autoComplete="off"
          onChange={changed}
          onSubmit={(event) => {
            event.preventDefault();
            if (check(event.currentTarget)) command.run(new FormData(event.currentTarget));
          }}
        >
          <fieldset disabled={command.busy} className="grid min-w-0 gap-3">
            <Card>
              <CardBody>
                <div className="grid gap-3 sm:grid-cols-2">
                  <TextField name="budget" label={m.prc_budget()} errors={errors} />
                  <TextField
                    name="reason"
                    label={m.prc_reason()}
                    max={300}
                    errors={errors}
                    initial={job ? [job.place, job.issue].join(", ").slice(0, 300) : undefined}
                  />
                </div>
              </CardBody>
            </Card>
            <Items lines={lines} errors={errors} replace={replace} open={open} />
            <div className="sticky bottom-0 grid gap-3 rounded-2xl bg-card p-4 ring-hairline sm:flex sm:flex-wrap sm:items-center sm:justify-between">
              <div aria-live="polite" className="grid text-sm text-muted-foreground">
                {m.prc_estimate()}
                <strong className="text-lg text-foreground tabular-nums">
                  {total === undefined ? m.prc_over() : formatRupiah(total)}
                </strong>
              </div>
              <Failure text={command.failure} />
              <Button type="submit" variant="primary">
                <PaperPlaneTiltIcon />
                {m.prc_request()}
              </Button>
            </div>
          </fieldset>
        </form>
      </Block>
      {paste && (
        <PasteTableSheet
          title={m.prc_paste()}
          hint={m.prc_paste_hint()}
          fileHint={m.prc_tab_file()}
          submit={m.prc_use_rows()}
          noHeader={m.prc_paste_error()}
          example={m.prc_paste_example()}
          onClose={() => open(false)}
          read={(text) => {
            const rows = importedLines(text);
            if (!rows) return undefined;
            const all = [...previous, ...rows];
            return all.length <= 30 && estimated(all) !== undefined
              ? {
                  summary: m.prc_count_total({ count: formatNumber(rows.length) }),
                  unknown: [],
                  value: rows,
                }
              : { summary: m.prc_remaining_lines(), unknown: [] };
          }}
          onBring={(rows) => {
            replace([...previous, ...rows.map(draftLine)]);
            open(false);
          }}
        />
      )}
    </Page>
  );
}
