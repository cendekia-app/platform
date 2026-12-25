import { formatDate, formatTime } from "@cendekia/i18n";
import { Avatar } from "@cendekia/ui/components/avatar";

/** Who did it: the face, the name and the role they acted in. */
export function PersonCell({ name, role }: { name: string; role?: string }) {
  return (
    <>
      <Avatar name={name} size="sm" aria-hidden="true" />
      <span className="grid min-w-0">
        <span className="truncate text-foreground">{name}</span>
        {role && <span className="truncate text-xs">{role}</span>}
      </span>
    </>
  );
}

/** The main cell: what happened, then one quiet line. On a phone, where the person has no column, the line starts with the name. */
export function EventCell({ title, name, note }: { title: string; name: string; note?: string }) {
  return (
    <span className="grid min-w-0">
      <span className="line-clamp-2">{title}</span>
      <span className="line-clamp-2 text-xs font-normal text-muted-foreground">
        <span className="@2xl:hidden">{name}</span>
        {note && (
          <>
            <span className="@2xl:hidden">{" · "}</span>
            {note}
          </>
        )}
      </span>
    </span>
  );
}

/** When it happened: the day, and the time of day under it. */
export function TimeCell({ at }: { at: string }) {
  const date = new Date(at);
  return (
    <span className="grid">
      <span>{formatDate(date, { month: "short" })}</span>
      <span className="text-xs font-normal text-muted-foreground">{formatTime(date)}</span>
    </span>
  );
}
