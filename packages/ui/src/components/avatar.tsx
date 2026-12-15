import { cva, type VariantProps } from "class-variance-authority";
import type { ComponentProps } from "react";

import { cn } from "../lib/utils";

const avatarVariants = cva(
  "inline-grid shrink-0 place-items-center rounded-full bg-muted font-semibold text-foreground select-none",
  {
    variants: {
      size: {
        sm: "size-6 text-xs",
        md: "size-8 text-xs",
        lg: "size-10 text-sm",
      },
    },
    defaultVariants: { size: "md" },
  },
);

type AvatarProps = Omit<ComponentProps<"span">, "children"> &
  VariantProps<typeof avatarVariants> & {
    /** The person's name as the school writes it; screen readers read it in place of the initials. */
    name: string;
  };

const graphemes = new Intl.Segmenter("id-ID", { granularity: "grapheme" });

/** The first user-perceived character of a word, so a surrogate pair or a combining mark stays whole. */
function firstGrapheme(word: string | undefined): string {
  if (!word) return "";
  return graphemes.segment(word)[Symbol.iterator]().next().value?.segment ?? "";
}

/** Up to two initials: the first letter of the first and the last word. */
function initialsOf(name: string): string {
  const words = name.trim().split(/\s+/).filter(Boolean);
  const first = firstGrapheme(words[0]);
  const last = words.length > 1 ? firstGrapheme(words.at(-1)) : "";
  return (first + last).toLocaleUpperCase("id-ID");
}

/** A person's initials on a neutral disc; no photos are loaded. Pass `aria-hidden` when the name is written beside it. */
export function Avatar({ name, size, className, ...props }: AvatarProps) {
  return (
    <span data-slot="avatar" className={cn(avatarVariants({ size, className }))} {...props}>
      <span aria-hidden="true">{initialsOf(name)}</span>
      <span className="sr-only">{name}</span>
    </span>
  );
}
