import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { expect, it, vi } from "vitest";

import { ConfirmedForm } from "./confirmed-form";

it("replays a timeout with the same key and refreshes a refusal before another decision", async () => {
  const submit = vi
    .fn<(key: string) => Promise<void>>()
    .mockRejectedValueOnce("timeout")
    .mockRejectedValueOnce("conflict");
  const refresh = vi.fn<() => Promise<void>>().mockResolvedValue(undefined);
  render(
    <ConfirmedForm
      label="Ajukan"
      refresh={refresh}
      refusal={(error) => (error === "conflict" ? "Ditolak" : undefined)}
      prepare={() => ({ summary: "Rp200.000", submit })}
    />,
  );
  fireEvent.click(screen.getByText("Ajukan"));
  expect(submit).not.toHaveBeenCalled();
  fireEvent.click(screen.getByText("Konfirmasi"));
  fireEvent.click(await screen.findByText("Coba lagi"));
  await waitFor(() => expect(refresh).toHaveBeenCalledOnce());
  expect(submit).toHaveBeenCalledTimes(2);
  expect(submit.mock.calls[0]?.[0]).toBeTruthy();
  expect(submit.mock.calls[0]).toEqual(submit.mock.calls[1]);
  expect(screen.getByText("Ditolak")).toBeInTheDocument();
});
