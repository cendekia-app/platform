import { listBoardMembers, revokeBoardMember, type BoardMember } from "@cendekia/api-client/access";
import {
  createBoardInvitation,
  listBoardInvitations,
  revokeBoardInvitation,
  type BoardInvitation,
} from "@cendekia/api-client/auth";
import { formatDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Block } from "@cendekia/ui/components/page";
import { useState } from "react";

import { ConfirmAction } from "~/components/confirm-action";
import { FormDialog, text } from "~/components/form-dialog";
import { RecordList } from "~/components/record-list";
import { ok, readOptions, writeOptions } from "~/lib/console-api";
import { usePages } from "~/lib/use-pages";

const states = {
  pending: { label: m.console_invite_pending, tone: "warning" },
  accepted: { label: m.console_invite_accepted, tone: "success" },
  revoked: { label: m.console_invite_revoked, tone: "neutral" },
  expired: { label: m.console_invite_expired, tone: "neutral" },
} as const;

type Step =
  | { kind: "invite" }
  | { kind: "cancel"; invitation: BoardInvitation }
  | { kind: "revoke"; member: BoardMember };

/** The board: they see every school of the foundation and change nothing. */
export function Board({ foundation }: { foundation: string }) {
  const [step, setStep] = useState<Step>();
  const members = usePages<BoardMember>(["board", foundation], (cursor) =>
    ok(listBoardMembers(foundation, { cursor, limit: 50 }, readOptions)),
  );
  const invitations = usePages<BoardInvitation>(["board-invitations", foundation], (cursor) =>
    ok(listBoardInvitations({ foundationId: foundation, cursor, limit: 50 }, readOptions)),
  );
  // An accepted invitation is the only place the console may see who the account belongs to.
  const names = new Map(invitations.items.map((item) => [item.accountId, item.maskedEmail]));
  const close = () => setStep(undefined);
  return (
    <>
      <Block>
        <RecordList<BoardMember>
          title={m.console_board()}
          actions={
            <Button variant="primary" onClick={() => setStep({ kind: "invite" })}>
              {m.console_board_invite()}
            </Button>
          }
          pages={members}
          columns={[
            { label: m.console_account(), main: true },
            { label: m.console_since(), width: "w-36", hide: "@xl" },
            { label: m.console_next_step(), width: "w-32", strong: true },
          ]}
          row={(member) => ({
            key: member.accountId,
            cells: [
              <span key="account" className="truncate">
                {names.get(member.accountId) ?? `#${member.accountId.slice(-6)}`}
              </span>,
              formatDate(new Date(member.createdAt)),
              <Button
                key="revoke"
                size="sm"
                variant="ghost"
                onClick={() => setStep({ kind: "revoke", member })}
              >
                {m.access_revoke()}
              </Button>,
            ],
          })}
          empty={{ title: m.console_board_none(), description: m.console_board_none_next() }}
        />
      </Block>
      {(invitations.items.length > 0 || invitations.error) && (
        <Block>
          <RecordList<BoardInvitation>
            title={m.console_invites()}
            pages={invitations}
            columns={[
              { label: m.console_account(), main: true },
              { label: m.console_invite_until(), width: "w-36", hide: "@2xl" },
              { label: m.console_status(), width: "w-28", hide: "@lg" },
              { label: m.console_next_step(), width: "w-32", strong: true },
            ]}
            row={(invitation) => ({
              key: invitation.id,
              cells: [
                <span key="email" className="truncate">
                  {invitation.maskedEmail}
                </span>,
                formatDate(new Date(invitation.expiresAt)),
                <Badge key="state" tone={states[invitation.status].tone}>
                  {states[invitation.status].label()}
                </Badge>,
                invitation.status === "pending" ? (
                  <Button
                    key="cancel"
                    size="sm"
                    variant="ghost"
                    onClick={() => setStep({ kind: "cancel", invitation })}
                  >
                    {m.console_cancel()}
                  </Button>
                ) : (
                  "–"
                ),
              ],
            })}
            empty={{ title: m.console_no_match() }}
          />
        </Block>
      )}
      {step?.kind === "invite" && <InviteForm foundation={foundation} onClose={close} />}
      {step?.kind === "revoke" && (
        <ConfirmAction
          title={m.console_board_revoke_title()}
          description={m.console_board_revoke_body()}
          confirm={m.access_revoke()}
          send={() => revokeBoardMember(foundation, step.member.accountId, readOptions)}
          onClose={close}
        />
      )}
      {step?.kind === "cancel" && (
        <ConfirmAction
          title={m.console_invite_cancel_title()}
          description={m.console_invite_cancel_body()}
          confirm={m.console_invite_cancel()}
          send={() => revokeBoardInvitation(step.invitation.id, readOptions)}
          onClose={close}
        />
      )}
    </>
  );
}

function InviteForm({ foundation, onClose }: { foundation: string; onClose: () => void }) {
  return (
    <FormDialog
      title={m.console_board_invite()}
      description={m.console_board_invite_hint()}
      submit={m.console_invite_send()}
      onClose={onClose}
      send={(form, key) =>
        createBoardInvitation(
          { foundationId: foundation, email: text(form, "email") ?? "" },
          writeOptions(key),
        )
      }
    >
      {(errors) => (
        <Field label={m.console_email()} error={errors.email}>
          <Input name="email" type="email" required maxLength={254} />
        </Field>
      )}
    </FormDialog>
  );
}
