/**
 * Clerk's own forms in our tokens, for the `appearance` of its provider. They sit flat in the entry card, which
 * already has a title, so only their line about the current step stays. The tokens follow the theme, so dark needs nothing more.
 */
export const signInLook = {
  variables: {
    colorPrimary: "var(--primary)",
    colorPrimaryForeground: "var(--primary-foreground)",
    colorBackground: "var(--card)",
    colorForeground: "var(--foreground)",
    colorMuted: "var(--muted)",
    colorMutedForeground: "var(--muted-foreground)",
    colorInput: "var(--card)",
    colorInputForeground: "var(--foreground)",
    colorBorder: "var(--border-strong)",
    colorRing: "var(--ring)",
    colorDanger: "var(--danger)",
    colorNeutral: "var(--foreground)",
    borderRadius: "0.625rem",
    fontSize: "0.875rem",
  },
  options: { elevation: "flush" },
  signIn: {
    elements: {
      rootBox: { width: "100%" },
      cardBox: { width: "100%" },
      headerTitle: { display: "none" },
      headerSubtitle: { textAlign: "start" },
    },
  },
} as const;
