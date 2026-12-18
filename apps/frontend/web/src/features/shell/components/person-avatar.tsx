import { Avatar } from "@cendekia/ui/components/avatar";

export function PersonAvatar({ name }: { name: string }) {
  if (import.meta.env.VITE_API_MOCK === "true")
    return (
      <img alt="" src="/demo/profile.svg" className="size-8 shrink-0 rounded-full object-cover" />
    );
  return <Avatar name={name} size="md" aria-hidden />;
}
