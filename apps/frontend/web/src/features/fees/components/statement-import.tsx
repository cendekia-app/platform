import type { FeeStatementResult } from "@cendekia/api-client/finance";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Field } from "@cendekia/ui/components/field";
import { FileDrop } from "@cendekia/ui/components/file-drop";
import { Select } from "@cendekia/ui/components/select";
import { DownloadSimpleIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage, FormError } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { FormDialog } from "~/components/forms/form-sheet";

import { bankAccounts, uploadStatement } from "../hooks/fees-api";
import { readStatement, statementBytes, statementHeader } from "../model/statement";

export function StatementImport({
  unit,
  onClose,
  onSaved,
}: {
  unit: string;
  onClose: () => void;
  onSaved: (result: FeeStatementResult) => void;
}) {
  const [files, setFiles] = useState<File[]>([]);
  const [bank, setBank] = useState<string>();
  const accounts = useQuery({
    queryKey: ["fees", unit, "bank-accounts"],
    queryFn: () => bankAccounts(unit),
    gcTime: 0,
  });
  const selected = bank ?? (accounts.data?.length === 1 ? accounts.data[0]?.id : undefined);
  async function send(key: string) {
    const file = files[0];
    if (!selected) throw new FormError(m.fee_bank_none());
    if (!file || file.size > statementBytes) throw new FormError(m.fee_statement_bad_file());
    let text: string;
    try {
      text = new TextDecoder("utf-8", { fatal: true }).decode(await file.arrayBuffer());
    } catch {
      throw new FormError(m.fee_statement_bad_header());
    }
    const result = readStatement(text);
    if ("problem" in result) {
      if (result.problem === "header") throw new FormError(m.fee_statement_bad_header());
      if (result.problem === "size") throw new FormError(m.fee_statement_bad_size());
      throw new FormError(m.fee_statement_bad_row({ row: result.row }));
    }
    return uploadStatement(unit, key, { bankAccountId: selected, lines: result.lines });
  }
  return (
    <FormDialog
      title={m.fee_statement_import()}
      description={m.fee_statement_explain()}
      submit={m.fee_statement_save()}
      send={send}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          <ListState query={accounts} explain={errorMessage}>
            {(rows) =>
              rows.length === 0 ? (
                <p className="text-sm">{m.fee_bank_none()}</p>
              ) : (
                <Field label={m.fee_bank()} error={errors.bank}>
                  <Select
                    name="bank"
                    required
                    value={selected}
                    placeholder={m.search_select_prompt()}
                    onValueChange={(value) => {
                      setBank(value);
                      changed();
                    }}
                    options={rows.map((row) => ({
                      value: row.id,
                      label: `•••• ${row.accountNumberLast4} ${row.label}`,
                    }))}
                  />
                </Field>
              )
            }
          </ListState>
          <Field label={m.fee_statement_file()} hint={m.fee_statement_shape()}>
            <FileDrop
              files={files}
              onFiles={(value) => {
                setFiles(value);
                changed();
              }}
              accept=".csv"
              multiple={false}
              maxBytes={statementBytes}
              hint={m.fee_statement_hint()}
            />
          </Field>
          <Button variant="secondary" type="button" asChild className="w-fit">
            <a
              href={`data:text/csv;charset=utf-8,${encodeURIComponent(statementHeader + "\r\n")}`}
              download="mutasi-bank.csv"
            >
              <DownloadSimpleIcon aria-hidden />
              {m.fee_statement_template()}
            </a>
          </Button>
        </>
      )}
    </FormDialog>
  );
}
