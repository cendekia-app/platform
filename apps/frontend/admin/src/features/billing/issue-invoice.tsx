import { issueInvoice, previewInvoice, type InvoicePreview } from "@cendekia/api-client/billing";
import { formatDate, formatIsoDate, formatMonthYear, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { ListLoading } from "@cendekia/ui/components/list-state";
import { Notice } from "@cendekia/ui/components/notice";
import { SearchSelect } from "@cendekia/ui/components/search-select";
import { Select } from "@cendekia/ui/components/select";
import { SubscriptionInvoiceLines } from "@cendekia/ui/components/subscription-invoice";
import { invoiceMonths } from "@cendekia/ui/lib/subscription-invoice";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { Section } from "~/components/detail-sheet";
import { type FormErrors, FormDialog, text } from "~/components/form-dialog";
import { billableMonths } from "~/lib/billable-months";
import { changeError, ok, readOptions, Refusal, writeOptions } from "~/lib/console-api";
import { useDirectory } from "~/lib/directory";
import { useAgreements } from "~/lib/use-agreements";

const day = 86_400_000;
const inDays = (n: number) => formatIsoDate(new Date(Date.now() + n * day));

/** Bills whole months of one agreement: the amount is worked out as soon as the months are chosen, then issued. */
export function IssueInvoice({ onClose }: { onClose: () => void }) {
  const [chosen, choose] = useState({ agreement: "", from: "", to: "" });
  const [days] = useState(() => ({ today: inDays(0), usual: inDays(14), last: inDays(90) }));
  const { agreement, from, to } = chosen;
  const preview = useQuery({
    queryKey: ["billing", "invoice-preview", agreement, from, to],
    queryFn: () => ok(previewInvoice(agreement, { fromMonth: from, toMonth: to }, readOptions)),
    enabled: !!agreement && !!from && !!to,
    retry: false,
    gcTime: 0,
  });
  return (
    <FormDialog
      title={m.sub_inv_make()}
      description={m.sub_inv_make_hint()}
      submit={m.sub_inv_issue()}
      saved={m.sub_inv_issued_done()}
      confirm={(form) =>
        preview.data
          ? m.sub_inv_issue_ask({
              foundation: preview.data.foundationName,
              months: invoiceMonths({ fromMonth: from, toMonth: to }),
              total: formatRupiah(preview.data.total),
              due: formatDate(new Date(text(form, "dueOn") ?? "")),
            })
          : m.sub_inv_preview_wait()
      }
      send={async (form, key) => {
        if (!preview.data) throw new Refusal(m.sub_inv_preview_wait());
        const { total } = preview.data;
        const dueOn = text(form, "dueOn") ?? "";
        try {
          const body = { agreementId: agreement, fromMonth: from, toMonth: to, dueOn, total };
          return await issueInvoice(body, writeOptions(key));
        } catch (error) {
          // The amount may have changed since it was shown, so it is worked out again beside the refusal.
          void preview.refetch();
          throw error;
        }
      }}
      onClose={onClose}
    >
      {(errors) => (
        <>
          <Period chosen={chosen} onChoose={choose} today={days.today} errors={errors} />
          <Field label={m.sub_inv_due()} error={errors.dueOn}>
            <DatePicker
              name="dueOn"
              required
              min={days.today}
              max={days.last}
              today={days.today}
              defaultValue={days.usual}
            />
          </Field>
          <Preview query={preview} />
        </>
      )}
    </FormDialog>
  );
}

type Chosen = { agreement: string; from: string; to: string };

function Period({
  chosen,
  onChoose,
  today,
  errors,
}: {
  chosen: Chosen;
  onChoose: (next: Chosen) => void;
  today: string;
  errors: FormErrors;
}) {
  const { data: agreements = [] } = useAgreements();
  const { nameOf } = useDirectory();
  const picked = agreements.find(({ id }) => id === chosen.agreement);
  const months = (picked ? billableMonths(picked, today) : []).map((value) => ({
    value,
    label: formatMonthYear(new Date(value), { timeZone: "UTC" }),
  }));
  return (
    <>
      <Field label={m.sub_inv_agreement()} error={errors.agreementId}>
        <SearchSelect
          name="agreementId"
          required
          placeholder={m.sub_inv_pick_agreement()}
          value={chosen.agreement}
          onValueChange={(agreement) => onChoose({ agreement, from: "", to: "" })}
          options={agreements.map(({ id, foundationId, reference }) => ({
            value: id,
            label: nameOf(foundationId),
            hint: reference,
          }))}
        />
      </Field>
      {picked && !months.length && <Notice tone="warning" title={m.sub_inv_no_months()} />}
      <div className="grid items-start gap-4 sm:grid-cols-2">
        <Field label={m.sub_inv_from()} error={errors.fromMonth}>
          <Select
            name="fromMonth"
            required
            disabled={!months.length}
            placeholder={m.sub_inv_pick_month()}
            value={chosen.from}
            onValueChange={(from) =>
              onChoose({ ...chosen, from, to: chosen.to < from ? from : chosen.to })
            }
            options={months}
          />
        </Field>
        <Field label={m.sub_inv_to()} error={errors.toMonth}>
          <Select
            name="toMonth"
            required
            disabled={!chosen.from}
            placeholder={m.sub_inv_pick_month()}
            value={chosen.to}
            onValueChange={(to) => onChoose({ ...chosen, to })}
            options={months.filter(({ value }) => value >= chosen.from)}
          />
        </Field>
      </div>
    </>
  );
}

function Preview({
  query,
}: {
  query: { data?: InvoicePreview; error: unknown; isFetching: boolean };
}) {
  if (query.isFetching) return <ListLoading columns={2} />;
  if (query.error) return <Notice tone="danger" title={changeError(query.error)} />;
  if (!query.data) return null;
  return (
    <Section title={m.sub_inv_preview()}>
      <SubscriptionInvoiceLines lines={query.data.lines} total={query.data.total} />
    </Section>
  );
}
