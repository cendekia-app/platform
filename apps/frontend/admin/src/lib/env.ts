const { VITE_APP_ENV, VITE_API_URL, VITE_CLERK_PUBLISHABLE_KEY } = import.meta.env as Record<
  string,
  string | undefined
>;

/**
 * What the build was given. On a laptop everything is optional: the API answers on the console's own origin and there
 * is no sign-in. Any other environment must name an https API and carry a Clerk key, or the console refuses to start:
 * a deployment that forgot its key must not open without a sign-in.
 */
export const env = {
  apiUrl: VITE_API_URL || "",
  clerkKey: VITE_CLERK_PUBLISHABLE_KEY || undefined,
};

if (VITE_APP_ENV && VITE_APP_ENV !== "local") {
  const live = VITE_APP_ENV === "production";
  if (!env.apiUrl.startsWith("https://")) throw new Error("VITE_API_URL must be https");
  if (!env.clerkKey?.startsWith(live ? "pk_live_" : "pk_test_"))
    throw new Error("VITE_CLERK_PUBLISHABLE_KEY does not fit VITE_APP_ENV");
}
