import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";

import { formText } from "~/lib/form-text";

import { StepDialog } from "./step-dialog";

function open(
  send = vi.fn<(key: string, form: object) => Promise<string>>().mockResolvedValue("ok"),
) {
  const onSaved = vi.fn<(saved: string) => void>();
  const onClose = vi.fn<() => void>();
  render(
    <QueryClientProvider client={new QueryClient()}>
      <StepDialog
        title="Tambah biaya"
        submit="Ajukan"
        steps={[
          {
            key: "name",
            label: "Nama",
            fields: (errors) => (
              <Field label="Nama biaya" error={errors.name}>
                <Input name="name" required />
              </Field>
            ),
          },
          {
            key: "seats",
            label: "Kursi",
            missing: () => undefined,
            fields: (errors) => (
              <Field label="Jumlah kursi" error={errors.seats}>
                <Input name="seats" required />
              </Field>
            ),
          },
        ]}
        review={(form) => [{ label: "Nama biaya", value: formText(form, "name") }]}
        send={(key, form) => send(key, Object.fromEntries(form))}
        onSaved={onSaved}
        onClose={onClose}
      />
    </QueryClientProvider>,
  );
  return { send, onSaved, onClose };
}

const press = (name: string) => fireEvent.click(screen.getByRole("button", { name }));
const fill = (name: string, value: string) =>
  fireEvent.change(screen.getByRole("textbox", { name }), { target: { value } });

describe("StepDialog", () => {
  it("waits for what a step needs instead of calling it missing", () => {
    const sheet = (loading: boolean) => (
      <QueryClientProvider client={client}>
        <StepDialog
          title="Tambah biaya"
          submit="Ajukan"
          steps={[
            {
              key: "year",
              label: "Tahun",
              loading,
              missing: () => (loading ? "Pilih" : undefined),
              fields: () => null,
            },
          ]}
          review={() => []}
          send={async () => "ok"}
          onSaved={() => undefined}
          onClose={() => undefined}
        />
      </QueryClientProvider>
    );
    const client = new QueryClient();
    const { rerender } = render(sheet(true));
    press("Lanjut");
    expect(screen.queryByText("Pilih")).toBeNull();
    rerender(sheet(false));
    press("Lanjut");
    expect(screen.getByRole("button", { name: "Ajukan" })).toBeInTheDocument();
  });

  it("stays on a step until its own fields are right", () => {
    open();
    press("Lanjut");
    expect(screen.getByRole("textbox", { name: "Nama biaya" })).toBeInvalid();
    fill("Nama biaya", "SPP");
    press("Lanjut");
    expect(screen.getByRole("textbox", { name: "Jumlah kursi" })).toBeVisible();
    expect(screen.queryByRole("textbox", { name: "Nama biaya" })).toBeNull();
  });

  it("opens each step at its top", () => {
    open();
    const body = document.querySelector('[data-slot="dialog-body"]')!;
    body.scrollTop = 200;
    fill("Nama biaya", "SPP");
    press("Lanjut");
    expect(body.scrollTop).toBe(0);
  });

  it("keeps answers when going back and sends all of them once, after the review", async () => {
    const { send, onSaved } = open();
    fill("Nama biaya", "SPP");
    press("Lanjut");
    fill("Jumlah kursi", "30");
    press("Kembali");
    expect(screen.getByRole("textbox", { name: "Nama biaya" })).toHaveValue("SPP");
    press("Lanjut");
    press("Lanjut");
    expect(within(screen.getByRole("group", { name: "Periksa" })).getByText("SPP")).toBeVisible();
    expect(send).not.toHaveBeenCalled();
    press("Ajukan");
    await waitFor(() => expect(onSaved).toHaveBeenCalledWith("ok"));
    expect(send).toHaveBeenCalledExactlyOnceWith(expect.any(String), { name: "SPP", seats: "30" });
  });

  it("does not run past the review on the second press of a double click", () => {
    open();
    fill("Nama biaya", "SPP");
    fireEvent.click(screen.getByRole("button", { name: "Lanjut" }), { detail: 2 });
    expect(screen.getByRole("textbox", { name: "Nama biaya" })).toBeVisible();
  });

  it("asks before the cross throws answers away", () => {
    const { onClose } = open();
    fill("Nama biaya", "SPP");
    press("Tutup");
    expect(onClose).not.toHaveBeenCalled();
    press("Buang isian");
    expect(onClose).toHaveBeenCalledOnce();
  });

  it("closes at once when nothing was filled in", () => {
    const { onClose } = open();
    press("Tutup");
    expect(onClose).toHaveBeenCalledOnce();
  });
});
