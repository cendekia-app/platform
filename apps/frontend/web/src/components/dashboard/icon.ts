import type { ComponentProps, ComponentType } from "react";

/** A glyph component (Heroicons), passed by reference so a card draws it at its own size. */
export type Icon = ComponentType<ComponentProps<"svg">>;
