import { Avatar } from "@cendekia/ui/components/avatar";

export function PersonAvatar({ name }: { name: string }) {
  return <Avatar name={name} size="md" aria-hidden />;
}
