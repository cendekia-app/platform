import { m } from "./paraglide/messages.js";

/** Clerk's sign-in and account texts in our words, for the `localization` of its provider. */
export const signInText = {
  locale: "id-ID",
  dividerText: m.entry_or(),
  socialButtonsBlockButton: m.entry_provider({ provider: "{{provider|titleize}}" }),
  formFieldLabel__emailAddress: m.entry_address(),
  formFieldLabel__backupCode: m.entry_backup(),
  formButtonPrimary: m.wizard_next(),
  formButtonPrimary__verify: m.entry_verify(),
  signIn: {
    start: { title: m.entry_signin(), subtitle: m.entry_method() },
    emailCode: {
      title: m.entry_verify(),
      subtitle: m.entry_sent_code(),
      formTitle: m.entry_code(),
      resendButton: m.entry_resend(),
    },
    totpMfa: { title: m.entry_verify(), subtitle: m.entry_totp(), formTitle: m.entry_code() },
    backupCodeMfa: { title: m.entry_backup(), subtitle: m.entry_backup_help() },
    alternativeMethods: {
      title: m.entry_method(),
      blockButton__backupCode: m.entry_backup(),
      blockButton__totp: m.entry_totp(),
    },
  },
  userProfile: {
    formButtonPrimary__save: m.entry_save(),
    formButtonPrimary__continue: m.wizard_next(),
    formButtonReset: m.entry_cancel(),
    navbar: { title: m.nav_profile(), account: m.nav_profile(), security: m.nav_security() },
    start: { headerTitle__account: m.nav_profile(), headerTitle__security: m.nav_security() },
  },
};
