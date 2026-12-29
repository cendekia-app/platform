import { z } from "zod";

/**
 * Environment variables read at build time. Locally everything is optional, so
 * the app runs without Clerk. A build for development, staging or production
 * (VITE_APP_ENV) must point at an https API and carry a Clerk key, and
 * production must use Clerk's live instance.
 */
const schema = z
  .object({
    VITE_APP_ENV: z.enum(["local", "development", "staging", "production"]).default("local"),
    VITE_API_URL: z.url().default("http://localhost:8080"),
    VITE_CLERK_PUBLISHABLE_KEY: z.string().startsWith("pk_").optional(),
    /** Release tag of this build (vX.Y.Z), set by the deploy workflow; shown in error reports. */
    VITE_APP_VERSION: z.string().default("dev"),
    /**
     * Local only: answer API calls in the browser with the generated mocks (mocks/browser.ts), no backend needed.
     * Code that loads mocks checks import.meta.env.VITE_API_MOCK === "true" itself: Vite writes that value into the
     * build, so a production build drops the mocks instead of shipping them unused.
     */
    VITE_API_MOCK: z
      .enum(["true", "false"])
      .default("false")
      .transform((v) => v === "true"),
    MODE: z.string(),
  })
  .superRefine((env, ctx) => {
    if (env.VITE_APP_ENV === "local") return;
    if (env.VITE_API_MOCK) {
      ctx.addIssue({
        code: "custom",
        path: ["VITE_API_MOCK"],
        message: "mocks are for local only",
      });
    }
    if (!env.VITE_API_URL.startsWith("https://")) {
      ctx.addIssue({
        code: "custom",
        path: ["VITE_API_URL"],
        message: "must be https outside local",
      });
    }
    if (!env.VITE_CLERK_PUBLISHABLE_KEY) {
      ctx.addIssue({
        code: "custom",
        path: ["VITE_CLERK_PUBLISHABLE_KEY"],
        message: "required outside local",
      });
    } else if (
      (env.VITE_APP_ENV === "production") !==
      env.VITE_CLERK_PUBLISHABLE_KEY.startsWith("pk_live_")
    ) {
      ctx.addIssue({
        code: "custom",
        path: ["VITE_CLERK_PUBLISHABLE_KEY"],
        message: "production needs pk_live_, other environments pk_test_",
      });
    }
  });

const blankToUndefined = (env: Record<string, unknown>) =>
  Object.fromEntries(Object.entries(env).map(([k, v]) => [k, v === "" ? undefined : v]));

export const env = schema.parse(blankToUndefined(import.meta.env));

export const clerkKey = env.VITE_API_MOCK ? undefined : env.VITE_CLERK_PUBLISHABLE_KEY;
