import { describe, expect, it } from "vitest";
import * as XLSX from "xlsx";
import { isSpreadsheet, MAX_ROWS, parseSpreadsheet } from "./spreadsheet.ts";

function workbook(bookType: XLSX.BookType, sheets: Record<string, unknown[][]>): ArrayBuffer {
  const book = XLSX.utils.book_new();
  for (const [name, rows] of Object.entries(sheets)) {
    XLSX.utils.book_append_sheet(book, XLSX.utils.aoa_to_sheet(rows), name);
  }
  return XLSX.write(book, { type: "array", bookType }) as ArrayBuffer;
}

describe("parseSpreadsheet", () => {
  it.each(["xlsx", "biff8", "ods"] as const)("reads every sheet of a %s file", async (bookType) => {
    const data = workbook(bookType, { Faktúry: [["Názov", "Suma"], ["Žltý kôň", 12.5]], Empty: [] });

    const [invoices, empty] = await parseSpreadsheet(data);
    expect(invoices).toEqual({
      name: "Faktúry",
      columns: ["A", "B"],
      rows: [["Názov", "Suma"], ["Žltý kôň", "12.5"]],
      truncated: false,
    });
    expect(empty?.name).toBe("Empty");
    expect(empty?.rows.flat().join("")).toBe("");
  });

  it("shows values the way the workbook formats them", async () => {
    const sheet = XLSX.utils.aoa_to_sheet([[0.256, 1234.5, true]]);
    sheet.A1.z = "0.0%";
    sheet.B1.z = "#,##0.00";
    const book = XLSX.utils.book_new(sheet, "S");
    const data = XLSX.write(book, { type: "array", bookType: "xlsx" }) as ArrayBuffer;

    expect((await parseSpreadsheet(data))[0]?.rows).toEqual([["25.6%", "1,234.50", "TRUE"]]);
  });

  it("keeps blank rows and leading blank columns so cells match their address", async () => {
    const data = workbook("xlsx", { S: [[], [null, null, "C2"]] });

    expect((await parseSpreadsheet(data))[0]).toMatchObject({
      columns: ["A", "B", "C"],
      rows: [["", "", ""], ["", "", "C2"]],
    });
  });

  it("cuts long sheets and says so", async () => {
    const rows = Array.from({ length: MAX_ROWS + 5 }, (_, i) => [i]);
    const [sheet] = await parseSpreadsheet(workbook("xlsx", { S: rows }));

    expect(sheet?.rows).toHaveLength(MAX_ROWS);
    expect(sheet?.truncated).toBe(true);
  });
});

describe("isSpreadsheet", () => {
  it.each([["a.xlsx", true], ["A.XLS", true], ["b.ods", true], ["c.xlsm", true], ["d.docx", false], ["xls", false], ["e.csv", false]])(
    "%s -> %s",
    (name, expected) => expect(isSpreadsheet(name)).toBe(expected),
  );
});
