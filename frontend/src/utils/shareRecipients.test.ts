import { describe, expect, it } from "vitest";
import { completeRecipients } from "./shareRecipients.ts";

describe("completeRecipients", () => {
  it.each([
    ["", ["anna", "bob"]],
    ["AN", ["anna"]],
    ["anna, ", ["anna, bob"]],
    ["anna,b", ["anna, bob"]],
    ["zed", []],
  ])("completes %j", (value, expected) => {
    expect(completeRecipients(value, ["anna", "bob"])).toEqual(expected);
  });
});
