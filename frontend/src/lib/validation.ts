import { z } from "zod";

import type { FieldError } from "@/lib/api/errors";

type TextRules = {
  min?: number;
  max: number;
  trim?: boolean;
  noControl?: boolean;
};

const controlChar = /\p{Cc}/u;

export function text({
  min = 0,
  max,
  trim = false,
  noControl = false,
}: TextRules) {
  return z.string().check((ctx) => {
    const fail = (error: FieldError) =>
      ctx.issues.push({ code: "custom", input: ctx.value, params: error });

    const length = [...ctx.value].length;
    const empty = (trim ? ctx.value.trim() : ctx.value) === "";
    if (min > 0 && empty) fail({ code: "required" });
    else if (length < min) fail({ code: "too_short", params: { min } });
    else if (length > max) fail({ code: "too_long", params: { max } });
    else if (noControl && controlChar.test(ctx.value)) {
      fail({ code: "invalid" });
    }
  });
}

export function email({ max }: { max: number }) {
  return text({ min: 1, max }).pipe(
    z.email({ pattern: z.regexes.unicodeEmail }),
  );
}

export function toFieldError(issue: z.core.$ZodRawIssue): FieldError {
  if (issue.code === "custom" && issue.params) {
    return issue.params as FieldError;
  }
  if (issue.code === "invalid_format" && issue.format === "email") {
    return { code: "invalid_email" };
  }
  if (issue.code === "invalid_type" && issue.input === undefined) {
    return { code: "required" };
  }
  return { code: "invalid" };
}
