import { describe, expect, it } from "vitest";
import {
  formatRupiah,
  isRenovationCategory,
  TICKET_STATUS_META,
} from "./format";
import {
  createTicketSchema,
  feeCatalogSchema,
  reopenSchema,
} from "./validation";

describe("ClusterCare format utilities", () => {
  it("formats IDR currency cleanly", () => {
    const out = formatRupiah(1250000);
    expect(out).toContain("1.250.000");
  });

  it("maps all 10 ticket statuses to Indonesian labels", () => {
    expect(Object.keys(TICKET_STATUS_META)).toHaveLength(10);
    expect(TICKET_STATUS_META.UNDER_REVIEW.label).toBe("Sedang Direview PIC");
    expect(TICKET_STATUS_META.COMPLETED.label).toBe("Selesai");
  });

  it("identifies renovation categories accurately", () => {
    expect(isRenovationCategory("MINOR_RENOVATION")).toBe(true);
    expect(isRenovationCategory("MAJOR_RENOVATION")).toBe(true);
    expect(isRenovationCategory("UNIT_COMPLAINT")).toBe(false);
    expect(isRenovationCategory("PUBLIC_FACILITY")).toBe(false);
  });
});

describe("ClusterCare Zod validation schemas", () => {
  it("validates ticket creation payload", () => {
    expect(
      createTicketSchema.safeParse({
        category: "UNIT_COMPLAINT",
        title: "Atap Ruang Tamu Bocor",
        description: "Air menetes dari plafon saat hujan deras sejak kemarin.",
      }).success
    ).toBe(true);

    expect(
      createTicketSchema.safeParse({
        category: "UNIT_COMPLAINT",
        title: "No",
        description: "short",
      }).success
    ).toBe(false);
  });

  it("requires reason when reopening ticket", () => {
    expect(reopenSchema.safeParse({ reason: "" }).success).toBe(false);
    expect(
      reopenSchema.safeParse({ reason: "Masih bocor di sudut kanan" }).success
    ).toBe(true);
  });

  it("enforces non-negative integer fee catalog prices", () => {
    expect(
      feeCatalogSchema.safeParse({
        renovation_type: "MINOR",
        complexity_level: "MEDIUM",
        item_name: "Izin Kanopi Carport",
        unit_price_idr: -5000,
        is_deposit: false,
      }).success
    ).toBe(false);
  });
});
