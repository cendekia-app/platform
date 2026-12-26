import { describe, expect, it } from "vitest";

import { terbilang } from "./terbilang";

describe("terbilang", () => {
  it("handles zero, negative zero, fractional zero, and non-finite inputs", () => {
    expect(terbilang(0)).toBe("Nol rupiah");
    expect(terbilang(-0)).toBe("Nol rupiah");
    expect(terbilang(0.75)).toBe("Nol rupiah");
    expect(terbilang(-0.5)).toBe("Nol rupiah");
    expect(terbilang(Number.NaN)).toBe("Nol rupiah");
    expect(terbilang(Number.POSITIVE_INFINITY)).toBe("Nol rupiah");
    expect(terbilang(Number.NEGATIVE_INFINITY)).toBe("Nol rupiah");
  });

  it("formats units, teens, and tens", () => {
    expect(terbilang(1)).toBe("Satu rupiah");
    expect(terbilang(10)).toBe("Sepuluh rupiah");
    expect(terbilang(11)).toBe("Sebelas rupiah");
    expect(terbilang(12)).toBe("Dua belas rupiah");
    expect(terbilang(19)).toBe("Sembilan belas rupiah");
    expect(terbilang(20)).toBe("Dua puluh rupiah");
    expect(terbilang(45)).toBe("Empat puluh lima rupiah");
  });

  it("distinguishes seratus/seribu from dua ratus/dua ribu", () => {
    expect(terbilang(100)).toBe("Seratus rupiah");
    expect(terbilang(101)).toBe("Seratus satu rupiah");
    expect(terbilang(250)).toBe("Dua ratus lima puluh rupiah");
    expect(terbilang(1000)).toBe("Seribu rupiah");
    expect(terbilang(1250)).toBe("Seribu dua ratus lima puluh rupiah");
    expect(terbilang(2000)).toBe("Dua ribu rupiah");
    expect(terbilang(11_000)).toBe("Sebelas ribu rupiah");
  });

  it("formats millions, billions, and trillions", () => {
    expect(terbilang(1_250_000)).toBe("Satu juta dua ratus lima puluh ribu rupiah");
    expect(terbilang(2_500_000_000)).toBe("Dua miliar lima ratus juta rupiah");
    expect(terbilang(1_000_000_000_000)).toBe("Satu triliun rupiah");
  });

  it("handles negative integers cleanly", () => {
    expect(terbilang(-1)).toBe("Minus satu rupiah");
    expect(terbilang(-1_500)).toBe("Minus seribu lima ratus rupiah");
  });
});
