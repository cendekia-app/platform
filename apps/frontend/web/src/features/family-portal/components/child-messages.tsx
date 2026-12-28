import type { ServiceHours, TeacherInbox } from "@cendekia/api-client/communication";
import { m } from "@cendekia/i18n/messages";
import { ChatsCircleIcon } from "@phosphor-icons/react";
import { useInfiniteQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { type ReactNode, useState } from "react";

import { MessageForm } from "~/components/conversation/message-form";
import { MessageList } from "~/components/conversation/message-list";
import { asTimeZone } from "~/lib/pin-lock";

import { childMessagesQuery, sendMessage, showedMessages } from "../hooks/child-api";
import { hoursText } from "../model/wording";
import { MoreButton } from "./more-button";
import { PartCard, PartNote } from "./part-card";
import { ReaderRow } from "./reader-row";

const icon = <ChatsCircleIcon />;

/** The conversation with the teacher who leads the child's class (0037). */
export function ChildMessages({ child }: { child: string }) {
  const query = useInfiniteQuery(childMessagesQuery(child));
  return (
    <PartCard title={m.nav_messages()} icon={icon} query={query}>
      {(inbox) =>
        inbox.teacherName && inbox.serviceHours && inbox.conversation ? (
          <Teacher
            key={inbox.conversation}
            conversation={inbox.conversation}
            child={child}
            name={inbox.teacherName}
            hours={inbox.serviceHours}
            inbox={inbox}
            readAt={query.dataUpdatedAt}
            older={<MoreButton query={query} label={m.msg_older()} />}
          />
        ) : (
          <PartNote>{m.msg_no_teacher()}</PartNote>
        )
      }
    </PartCard>
  );
}

function Teacher({
  conversation,
  child,
  name,
  hours,
  inbox,
  readAt,
  older,
}: {
  child: string;
  conversation: string;
  name: string;
  hours: ServiceHours;
  inbox: TeacherInbox;
  readAt: number;
  older: ReactNode;
}) {
  const client = useQueryClient();
  const [text, setText] = useState("");
  const refresh = () => client.invalidateQueries({ queryKey: childMessagesQuery(child).queryKey });
  const { mutate: shown } = useMutation({
    mutationFn: (until: string) => showedMessages(child, until),
    onSuccess: refresh,
  });
  const newest = inbox.items[0];
  return (
    <ul>
      <ReaderRow
        title={name}
        about={newest?.body ?? m.msg_none()}
        subtitle={m.role_homeroom_teacher()}
        isNew={inbox.new}
        foot={
          <MessageForm
            text={text}
            onText={setText}
            hint={hoursText(hours)}
            send={(key, body) => sendMessage(child, key, body, conversation)}
            onSent={() => void refresh()}
          />
        }
      >
        <MessageList
          side="guardian"
          other={name}
          messages={inbox.items}
          readAt={readAt}
          timeZone={asTimeZone(hours.timeZone)}
          older={older}
          onShown={shown}
        />
      </ReaderRow>
    </ul>
  );
}
