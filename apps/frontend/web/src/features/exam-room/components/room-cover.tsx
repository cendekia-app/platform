import type { StudentExamPresence } from "@cendekia/api-client/exam";
import { formatIsoDate, formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { DevicesIcon, EyeSlashIcon, type Icon, LockKeyIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import { type ReactNode, useState } from "react";

import { myChildrenQuery } from "~/api/my-children";

import { enterFullScreen } from "../hooks/full-screen";

/** What stands in place of the questions while they may not be read. */
export function RoomCover({
  standing,
  leaves,
  onLook,
}: {
  standing: StudentExamPresence["standing"];
  leaves: number;
  onLook: () => void;
}) {
  if (standing === "held") return <HeldNotice />;
  if (standing === "moved")
    return (
      <Notice icon={DevicesIcon} title={m.exr_moved()} about={m.exr_moved_about()}>
        <Button className="min-h-11" onClick={() => location.reload()}>
          {m.exr_moved_here()}
        </Button>
      </Notice>
    );
  return (
    <Notice
      icon={EyeSlashIcon}
      title={m.exr_covered()}
      about={leaves ? m.exr_covered_times({ count: formatNumber(leaves) }) : m.exr_covered_about()}
    >
      <Button
        variant="primary"
        className="min-h-11"
        onClick={() => void enterFullScreen().then(onLook)}
      >
        {m.exr_covered_back()}
      </Button>
    </Notice>
  );
}

/** Only the teacher can open it again; the page notices by itself when that happens. */
export const HeldNotice = () => (
  <Notice icon={LockKeyIcon} title={m.exr_held()} about={m.exr_held_about()} />
);

function Notice({
  icon: Picture,
  title,
  about,
  children,
}: {
  icon: Icon;
  title: string;
  about: string;
  children?: ReactNode;
}) {
  return (
    <div role="alert" className="grid flex-1 place-items-center p-6 text-center">
      <div className="flex max-w-md flex-col items-center gap-3">
        <span className="grid size-16 place-items-center rounded-full bg-warning-soft text-warning-ink">
          <Picture aria-hidden className="size-8" />
        </span>
        <h2 className="text-xl font-semibold">{title}</h2>
        <p className="text-muted-foreground">{about}</p>
        {children}
      </div>
    </div>
  );
}

const repeats = Array.from({ length: 40 }, (_, i) => i);

/** A photo of the screen shows whose screen it was. */
export function Watermark({ child }: { child: string }) {
  const { data } = useQuery(myChildrenQuery);
  const [today] = useState(() => formatIsoDate(new Date()));
  const me = data?.find(({ id }) => id === child);
  if (!me) return null;
  const text = [me.fullName, me.className, today].filter(Boolean).join(" · ");
  return (
    <div
      aria-hidden
      className="pointer-events-none fixed inset-0 z-10 overflow-hidden opacity-[0.07] select-none"
    >
      <div className="absolute -inset-1/4 flex -rotate-[24deg] flex-wrap content-around justify-around gap-x-16 gap-y-20 text-sm font-semibold">
        {repeats.map((i) => (
          <span key={i} className="whitespace-nowrap">
            {text}
          </span>
        ))}
      </div>
    </div>
  );
}
