export interface Sheet {
  name: string;
  columns: string[];
  rows: string[][];
  truncated: boolean;
}

export const MAX_ROWS = 2000;
const MAX_COLUMNS = 200;

export function isSpreadsheet(filename: string): boolean {
  return /\.(xlsx|xlsm|xlsb|xls|ods)$/i.test(filename);
}

export async function parseSpreadsheet(data: ArrayBuffer): Promise<Sheet[]> {
  const [XLSX, codepages] = await Promise.all([import("xlsx"), import("xlsx/dist/cpexcel.full.mjs")]);
  XLSX.set_cptable(codepages);
  const book = XLSX.read(data, { sheetRows: MAX_ROWS + 1 });

  return book.SheetNames.map((name) => {
    const sheet = book.Sheets[name];
    if (!sheet?.["!ref"]) return { name, columns: [], rows: [], truncated: false };

    const { e: end } = XLSX.utils.decode_range(sheet["!ref"]);
    const lastColumn = Math.min(end.c, MAX_COLUMNS - 1);
    const rows = XLSX.utils.sheet_to_json<string[]>(sheet, {
      header: 1,
      raw: false,
      defval: "",
      blankrows: true,
      range: { s: { r: 0, c: 0 }, e: { r: end.r, c: lastColumn } },
    });
    return {
      name,
      columns: Array.from({ length: lastColumn + 1 }, (_, c) => XLSX.utils.encode_col(c)),
      rows: rows.slice(0, MAX_ROWS),
      truncated: rows.length > MAX_ROWS || end.c > lastColumn,
    };
  });
}
