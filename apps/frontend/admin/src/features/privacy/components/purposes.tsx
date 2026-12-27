import {
  createConsentPurpose,
  deactivateConsentPurpose,
  listFoundationConsentPurposes,
  type ConsentPurpose,
} from "@cendekia/api-client/privacy";
import {
  createConsentPurposeBodyCodeMax,
  createConsentPurposeBodyDescriptionMax,
  createConsentPurposeBodyDescriptionMin,
  createConsentPurposeBodyTitleMax,
  createConsentPurposeBodyTitleMin,
} from "@cendekia/contracts/privacy";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Textarea } from "@cendekia/ui/components/textarea";
import { useState } from "react";

import { ConfirmAction } from "~/components/confirm-action";
import { FormDialog, text } from "~/components/form-dialog";
import { RecordList } from "~/components/record-list";
import { TwoLine } from "~/components/two-line";
import { ok, readOptions, writeOptions } from "~/lib/console-api";
import { usePages } from "~/lib/use-pages";

/** Uses of data beyond schooling itself, each answered by every guardian on their own. */
export function Purposes({ foundation }: { foundation: string }) {
  const [adding, setAdding] = useState(false);
  const [closing, setClosing] = useState<ConsentPurpose>();
  const pages = usePages<ConsentPurpose>(["consent-purposes", foundation], (cursor) =>
    ok(listFoundationConsentPurposes(foundation, { cursor, limit: 100 }, readOptions)),
  );
  return (
    <>
      <RecordList<ConsentPurpose>
        title={m.console_purposes()}
        actions={
          !pages.error &&
          !pages.loading && (
            <Button onClick={() => setAdding(true)}>{m.console_purpose_new()}</Button>
          )
        }
        pages={pages}
        columns={[
          { label: m.console_purpose_title(), main: true },
          { label: m.console_status(), width: "w-24", hide: "@xl" },
          { label: m.console_next_step(), width: "w-20", strong: true },
        ]}
        row={(purpose) => ({
          key: purpose.id,
          cells: [
            <TwoLine key="title" title={purpose.title} note={purpose.description} />,
            <Badge key="state" tone={purpose.active ? "success" : "neutral"}>
              {purpose.active ? m.console_purpose_open() : m.console_purpose_closed()}
            </Badge>,
            purpose.active ? (
              <Button key="close" size="sm" variant="ghost" onClick={() => setClosing(purpose)}>
                {m.console_purpose_close()}
              </Button>
            ) : (
              "–"
            ),
          ],
        })}
        empty={{ title: m.console_purposes_none(), description: m.console_purposes_none_next() }}
      />
      {adding && <PurposeForm foundation={foundation} onClose={() => setAdding(false)} />}
      {closing && (
        <ConfirmAction
          title={m.console_purpose_close_title()}
          description={m.console_purpose_close_body({ title: closing.title })}
          confirm={m.console_purpose_close()}
          send={() => deactivateConsentPurpose(closing.id, readOptions)}
          onClose={() => setClosing(undefined)}
        />
      )}
    </>
  );
}

function PurposeForm({ foundation, onClose }: { foundation: string; onClose: () => void }) {
  return (
    <FormDialog
      title={m.console_purpose_new()}
      description={m.console_purpose_new_hint()}
      saved={m.console_purpose_saved()}
      onClose={onClose}
      send={(form, key) =>
        createConsentPurpose(
          foundation,
          {
            title: text(form, "title") ?? "",
            description: text(form, "description") ?? "",
            code: text(form, "code") ?? "",
          },
          writeOptions(key),
        )
      }
    >
      {(errors) => (
        <>
          <Field
            label={m.console_purpose_title()}
            hint={m.console_purpose_title_hint()}
            error={errors.title}
          >
            <Input
              name="title"
              required
              minLength={createConsentPurposeBodyTitleMin}
              maxLength={createConsentPurposeBodyTitleMax}
            />
          </Field>
          <Field
            label={m.console_purpose_text()}
            hint={m.console_purpose_text_hint()}
            error={errors.description}
          >
            <Textarea
              name="description"
              required
              rows={4}
              minLength={createConsentPurposeBodyDescriptionMin}
              maxLength={createConsentPurposeBodyDescriptionMax}
            />
          </Field>
          <Field
            label={m.console_purpose_code()}
            hint={m.console_purpose_code_hint()}
            error={errors.code}
          >
            <Input
              name="code"
              required
              autoCapitalize="none"
              spellCheck={false}
              pattern="[a-z][a-z0-9_]{2,40}"
              maxLength={createConsentPurposeBodyCodeMax}
            />
          </Field>
        </>
      )}
    </FormDialog>
  );
}
