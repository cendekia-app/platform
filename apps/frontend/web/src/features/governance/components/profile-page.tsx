import type { FoundationMember, FoundationProfile } from "@cendekia/api-client/consolidation";
import { formatShortDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { DataList } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Notice } from "@cendekia/ui/components/notice";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { DocumentCheckIcon, PhoneIcon, UserGroupIcon } from "@heroicons/react/24/outline";
import { useQuery } from "@tanstack/react-query";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { Facts } from "~/components/display/fact-list";
import { AskDialog } from "~/components/forms/ask-dialog";

import { governanceApi, governanceQueries } from "../hooks/governance-api";
import { useSteps } from "../hooks/use-steps";
import { formOf, isEmpty, organs, termMark, termText, withMember } from "../model/profile";
import type { Reader } from "../model/reader";
import { MemberDialog, ProfileDialog } from "./profile-dialogs";

/** `at` is the place of a member in the list; without it a new one is added. */
type Step = { kind: "profile" } | { kind: "member"; at?: number } | { kind: "remove"; at: number };

/** The legal record of a foundation and who sits in its organs. The office writes it, the board reads it. */
export function ProfilePage({ reader, canWrite }: { reader: Reader; canWrite: boolean }) {
  const query = useQuery(governanceQueries.profile(reader));
  const { step, go, close, done } = useSteps<Step>(reader);
  const profile = query.data;
  const unit = canWrite && "unit" in reader ? reader.unit : undefined;
  const started = profile && !isEmpty(profile);
  return (
    <Page>
      <PageHeader
        title={m.gov_profile()}
        actions={
          unit &&
          started && (
            <>
              <Button onClick={() => go({ kind: "member" })}>{m.gov_member_add()}</Button>
              <Button variant="primary" onClick={() => go({ kind: "profile" })}>
                {m.gov_profile_change()}
              </Button>
            </>
          )
        }
      />
      {started ? (
        <Record
          profile={profile}
          onMember={unit ? (at) => go({ kind: "member", at }) : undefined}
        />
      ) : (
        <Block>
          <Card>
            <ListState
              query={query}
              explain={errorMessage}
              empty={
                query.data !== undefined && (
                  <NoProfile onFill={unit ? () => go({ kind: "profile" }) : undefined} />
                )
              }
            >
              {() => null}
            </ListState>
          </Card>
        </Block>
      )}
      {unit && profile && step && (
        <ProfileDialogs {...{ unit, profile, step }} onStep={go} onDone={done} onClose={close} />
      )}
    </Page>
  );
}

/** `onFill` is absent for those who only read. */
function NoProfile({ onFill }: { onFill: (() => void) | undefined }) {
  return (
    <EmptyState
      title={m.gov_profile_none()}
      description={onFill ? m.gov_profile_none_office() : m.gov_profile_none_board()}
      action={
        onFill && (
          <Button variant="primary" onClick={onFill}>
            {m.gov_profile_fill()}
          </Button>
        )
      }
    />
  );
}

function ProfileDialogs({
  unit,
  profile,
  step,
  onStep,
  onDone,
  onClose,
}: {
  unit: string;
  profile: FoundationProfile;
  step: Step;
  onStep: (step: Step) => void;
  onDone: (message: string) => void;
  onClose: () => void;
}) {
  switch (step.kind) {
    case "profile":
      return (
        <ProfileDialog
          {...{ unit, profile }}
          onSaved={() => onDone(m.gov_profile_saved())}
          onClose={onClose}
        />
      );
    case "member":
      return (
        <MemberDialog
          {...{ unit, profile }}
          at={step.at}
          onRemove={(at) => onStep({ kind: "remove", at })}
          onSaved={() => onDone(m.gov_member_saved())}
          onClose={onClose}
        />
      );
    case "remove":
    default:
      return (
        <AskDialog
          title={m.gov_member_remove_title({ name: profile.members[step.at]?.name ?? "" })}
          about={m.gov_member_remove_about()}
          action={m.gov_member_remove()}
          send={() =>
            governanceApi.saveProfile(
              unit,
              profile.version,
              formOf(profile, { members: withMember(profile.members, step.at) }),
            )
          }
          onDone={() => onDone(m.gov_member_removed())}
          onClose={onClose}
        />
      );
  }
}

const paper = ({ number, on }: FoundationProfile["deed"]) =>
  number ? (on ? m.gov_paper({ number, day: formatShortDate(on) }) : number) : "–";

function Record({
  profile,
  onMember,
}: {
  profile: FoundationProfile;
  onMember?: (at: number) => void;
}) {
  const due = profile.members.filter((one) => termMark(one, profile.today)).length;
  return (
    <>
      {due > 0 && (
        <Block>
          <Notice tone="warning" title={m.gov_terms_due({ count: due })} />
        </Block>
      )}
      <Block className="grid items-start gap-3 @3xl:grid-cols-2">
        <Card>
          <CardHeader icon={<DocumentCheckIcon />} title={m.gov_profile_legal()} />
          <Facts
            className="px-5 pb-3"
            items={[
              { label: m.gov_deed(), value: paper(profile.deed) },
              { label: m.gov_decree(), value: paper(profile.decree) },
              { label: m.gov_tax(), value: profile.taxNumber || "–" },
            ]}
          />
        </Card>
        <Card>
          <CardHeader icon={<PhoneIcon />} title={m.gov_profile_contact()} />
          <Facts
            className="px-5 pb-3"
            items={[
              { label: m.gov_address(), value: profile.address || "–" },
              { label: m.gov_phone(), value: profile.phone || "–" },
              { label: m.gov_email(), value: profile.email || "–" },
              { label: m.gov_website(), value: profile.website || "–" },
            ]}
          />
        </Card>
      </Block>
      {organs.map(({ key, label }) => {
        const seats = profile.members.flatMap((member, at) =>
          member.organ === key ? [{ member, at }] : [],
        );
        return (
          <Block key={key}>
            <Card>
              <CardHeader icon={<UserGroupIcon />} title={label()} />
              {seats.length ? (
                <Seats {...{ seats, onMember }} today={profile.today} />
              ) : (
                <p className="px-5 pt-1 pb-5 text-sm text-muted-foreground">
                  {m.gov_organ_empty()}
                </p>
              )}
            </Card>
          </Block>
        );
      })}
    </>
  );
}

function Seats({
  seats,
  today,
  onMember,
}: {
  seats: readonly { member: FoundationMember; at: number }[];
  today: string;
  onMember?: (at: number) => void;
}) {
  return (
    <DataList
      columns={[
        { label: m.gov_member_name(), main: true },
        { label: m.gov_member_position(), width: "w-40", strong: true },
        { label: m.gov_member_term(), width: "w-64" },
      ]}
      rows={seats.map(({ member, at }) => {
        const mark = termMark(member, today);
        return {
          key: `${at}`,
          ...(onMember && { onClick: () => onMember(at) }),
          cells: [
            <span key="name" className="min-w-0 wrap-anywhere">
              {member.name}
              {mark && (
                <span className="mt-1 block">
                  <Badge tone={mark.tone}>{mark.text}</Badge>
                </span>
              )}
            </span>,
            <span key="position" className="min-w-0 wrap-anywhere">
              {member.position}
            </span>,
            termText(member),
          ],
        };
      })}
    />
  );
}
