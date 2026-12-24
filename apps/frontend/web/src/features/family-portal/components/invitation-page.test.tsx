import { ApiError } from "@cendekia/api-client";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";

import { acceptInvitation, inspectInvitation } from "../hooks/portal-api";
import { InvitationPage } from "./invitation-page";

vi.mock("../hooks/portal-api", () => ({
  acceptInvitation: vi.fn<typeof acceptInvitation>(),
  inspectInvitation: vi.fn<typeof inspectInvitation>(),
}));
afterEach(() => vi.clearAllMocks());

const open = (status: "pending" | "revoked" = "pending", token: string | undefined = "t") => {
  vi.mocked(inspectInvitation).mockResolvedValue({
    status,
    unitName: "SD Contoh",
    maskedEmail: "w***@example.test",
    expiresAt: "2099-01-01T00:00:00Z",
  });
  const client = new QueryClient();
  render(
    <QueryClientProvider client={client}>
      <InvitationPage who="guardian" token={token} />
    </QueryClientProvider>,
  );
  return client;
};
const refuse = (status: number, code: string, title = "") =>
  vi
    .mocked(acceptInvitation)
    .mockRejectedValue(
      new ApiError(status, title, undefined, `https://cendekia.app/problems/${code}`),
    );
const submit = async (pin: string) => {
  fireEvent.change(await screen.findByLabelText("PIN 6 angka dari loket sekolah"), {
    target: { value: pin },
  });
  fireEvent.click(screen.getByRole("button", { name: "Buka data anak" }));
};

it("sends nothing until the PIN is complete and keeps no wrong one", async () => {
  const client = open();
  await submit("123");
  expect(screen.getByRole("alert")).toHaveTextContent("PIN terdiri dari 6 angka.");
  expect(acceptInvitation).not.toHaveBeenCalled();
  refuse(422, "pin-incorrect", "PIN salah. Sisa 4 percobaan.");
  await submit("739214");
  expect(await screen.findByText("PIN salah. Sisa 4 percobaan.")).toBeVisible();
  expect(screen.getByLabelText("PIN 6 angka dari loket sekolah")).toHaveValue("");
  expect(
    JSON.stringify(
      client
        .getQueryCache()
        .getAll()
        .map((query) => query.state),
    ),
  ).not.toContain("739214");
});

it("names the invited address to someone signed in with another", async () => {
  open();
  refuse(403, "invitation-email-mismatch");
  await submit("739214");
  expect(await screen.findByText(/Undangan ini untuk w\*\*\*@example.test/)).toBeVisible();
});

it("asks for a new invitation once this one is over", async () => {
  open();
  refuse(409, "invitation-used");
  await submit("739214");
  expect(await screen.findByText(/Minta undangan baru ke sekolah/)).toBeVisible();
  expect(screen.queryByRole("button", { name: "Buka data anak" })).toBeNull();
});

it("shows no form for a revoked invitation", async () => {
  open("revoked");
  expect(await screen.findByText(/Minta undangan baru ke sekolah/)).toBeVisible();
});

it("repeats the server's reason when the invitation cannot be shown", async () => {
  vi.mocked(inspectInvitation).mockRejectedValue(
    new ApiError(403, "Aktifkan verifikasi dua langkah untuk melanjutkan"),
  );
  render(
    <QueryClientProvider client={new QueryClient()}>
      <InvitationPage who="guardian" token="t" />
    </QueryClientProvider>,
  );
  expect(await screen.findByRole("alert")).toHaveTextContent(
    "Aktifkan verifikasi dua langkah untuk melanjutkan",
  );
});

it("asks a student for a complete date of birth and sends it once", async () => {
  vi.mocked(inspectInvitation).mockResolvedValue({
    status: "pending",
    unitName: "SD Contoh",
    maskedEmail: "m***@example.test",
    expiresAt: "2099-01-01T00:00:00Z",
  });
  refuse(422, "birth-date-incorrect", "Tanggal lahir tidak cocok. Sisa 4 percobaan.");
  render(
    <QueryClientProvider client={new QueryClient()}>
      <InvitationPage who="student" token="t" />
    </QueryClientProvider>,
  );
  const birth = await screen.findByLabelText("Tanggal lahir");
  const send = screen.getByRole("button", { name: "Buka data saya" });
  fireEvent.change(birth, { target: { value: "0204" } });
  fireEvent.click(send);
  expect(screen.getByRole("alert")).toHaveTextContent("Isi tanggal lahir lengkap");
  expect(acceptInvitation).not.toHaveBeenCalled();
  fireEvent.change(birth, { target: { value: "02/04/2016" } });
  fireEvent.click(send);
  expect(await screen.findByText("Tanggal lahir tidak cocok. Sisa 4 percobaan.")).toBeVisible();
  expect(acceptInvitation).toHaveBeenCalledExactlyOnceWith("student", "t", "2016-04-02");
});
