import { RuleConfigSeverity, type UserConfig } from "@commitlint/types";

/**
 * Conventional Commits. The scope is optional; when set, use an Nx project name
 * (backend, web, admin, ui, api-client, contracts, i18n, core, observability, config, tools), a backend
 * module name (finance, exam, org, ...), or a repo area (infra, ci, deps, docs, repo).
 */
const config: UserConfig = {
  extends: ["@commitlint/config-conventional"],
  // Dependabot's headers ("chore(deps): Bump x from 1 to 2", "chore(ci): Bump the actions group ...") start with a
  // capital it cannot be told to drop. Only that exact shape is exempt.
  ignores: [
    (message) => /^chore\((deps|ci)\): Bump (the \S+ group |\S+ from \S+ to \S+)/.test(message),
  ],
  rules: {
    "header-max-length": [RuleConfigSeverity.Error, "always", 100],
    "body-max-line-length": [RuleConfigSeverity.Warning, "always", 100],
    "subject-case": [
      RuleConfigSeverity.Error,
      "never",
      ["sentence-case", "start-case", "pascal-case", "upper-case"],
    ],
    "scope-case": [RuleConfigSeverity.Error, "always", "kebab-case"],
    "type-enum": [
      RuleConfigSeverity.Error,
      "always",
      [
        "build",
        "chore",
        "ci",
        "docs",
        "feat",
        "fix",
        "perf",
        "refactor",
        "revert",
        "style",
        "test",
      ],
    ],
  },
};

export default config;
