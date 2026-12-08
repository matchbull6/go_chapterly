import { describe, expect, it } from "vitest";
import { z } from "zod";

import { email, text, toFieldError } from "./validation";

function errors(schema: z.ZodType, value: unknown) {
  const result = schema.safeParse(value, { reportInput: true });
  if (result.success) return [];
  return result.error.issues.map((issue) =>
    toFieldError(issue as z.core.$ZodRawIssue),
  );
}

describe("text", () => {
  it("accepts a value within limits", () => {
    expect(errors(text({ min: 2, max: 5 }), "abc")).toEqual([]);
  });

  it("requires a value when min is set", () => {
    expect(errors(text({ min: 1, max: 5 }), "")).toEqual([
      { code: "required" },
    ]);
  });

  it("treats whitespace as empty only with trim", () => {
    expect(errors(text({ min: 1, max: 5, trim: true }), "   ")).toEqual([
      { code: "required" },
    ]);
    expect(errors(text({ min: 1, max: 5 }), "   ")).toEqual([]);
  });

  it("allows an empty value when min is not set", () => {
    expect(errors(text({ max: 5 }), "")).toEqual([]);
  });

  it("reports too_short and too_long with limits", () => {
    expect(errors(text({ min: 3, max: 5 }), "ab")).toEqual([
      { code: "too_short", params: { min: 3 } },
    ]);
    expect(errors(text({ min: 3, max: 5 }), "abcdef")).toEqual([
      { code: "too_long", params: { max: 5 } },
    ]);
  });

  it("counts code points, not UTF-16 units", () => {
    expect("😀😀😀".length).toBe(6);
    expect(errors(text({ max: 3 }), "😀😀😀")).toEqual([]);
    expect(errors(text({ min: 4, max: 10 }), "😀😀😀")).toEqual([
      { code: "too_short", params: { min: 4 } },
    ]);
  });

  it("rejects control characters only with noControl", () => {
    for (const value of ["line\nbreak", "tab\there", "x\u0085"]) {
      expect(errors(text({ max: 20, noControl: true }), value)).toEqual([
        { code: "invalid" },
      ]);
      expect(errors(text({ max: 20 }), value)).toEqual([]);
    }
  });

  it("allows non-control unicode with noControl", () => {
    expect(errors(text({ max: 20, noControl: true }), "пароль ü 密码")).toEqual(
      [],
    );
  });
});

describe("email", () => {
  const schema = email({ max: 50 });

  it("accepts ascii and unicode addresses", () => {
    expect(errors(schema, "user@example.com")).toEqual([]);
    expect(errors(schema, "пользователь@пример.рф")).toEqual([]);
  });

  it("requires a value", () => {
    expect(errors(schema, "")).toEqual([{ code: "required" }]);
  });

  it("reports invalid_email for a malformed address", () => {
    expect(errors(schema, "not-an-email")).toEqual([{ code: "invalid_email" }]);
  });

  it("checks length before format", () => {
    expect(errors(email({ max: 5 }), "user@example.com")).toEqual([
      { code: "too_long", params: { max: 5 } },
    ]);
  });
});

describe("toFieldError", () => {
  it("maps a missing value to required", () => {
    expect(errors(z.object({ name: z.string() }), {})).toEqual([
      { code: "required" },
    ]);
  });

  it("maps other issues to invalid", () => {
    expect(errors(z.number(), "x")).toEqual([{ code: "invalid" }]);
  });
});
