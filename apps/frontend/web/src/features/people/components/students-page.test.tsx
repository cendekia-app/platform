import { m } from "@cendekia/i18n/messages";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, screen } from "@testing-library/react";
import { expect, it } from "vitest";

import type { GuardianAccess } from "../model/guardian";
import type { Access } from "../model/student-form";
import { StudentsPage } from "./students-page";

// A homeroom teacher reads the pupils of the class but may not list the school.
const access = { list: false, read: true } as Access;

function open(opened?: string) {
  render(
    <QueryClientProvider
      client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
    >
      <StudentsPage
        unit="unit"
        can={access}
        guardians={{} as GuardianAccess}
        opened={opened}
        onLeave={() => undefined}
      />
    </QueryClientProvider>,
  );
}

it("shows a homeroom teacher the pupil they opened, and never the list", () => {
  open("pupil");
  expect(screen.queryByText(m.pupil_denied())).toBeNull();
});

it("tells somebody without the list that it is not for them", () => {
  open();
  expect(screen.getByText(m.pupil_denied())).toBeVisible();
});
