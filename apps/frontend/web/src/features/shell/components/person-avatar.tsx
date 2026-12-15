import { Avatar } from "@cendekia/ui/components/avatar";

/**
 * The signed-in person's picture in the shell. The prototype draws a DiceBear illustration; until that dependency is
 * approved it shows initials, and this file is the one place to change when it is.
 */
export function PersonAvatar({ name }: { name: string }) {
  return <Avatar name={name} size="md" aria-hidden />;
}
