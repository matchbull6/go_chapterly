import { zodResolver } from "@hookform/resolvers/zod";
import { useTranslations } from "next-intl";
import type { FieldValues, Path, UseFormReturn } from "react-hook-form";
import type { z } from "zod";

import { type FieldError, isApiError } from "@/lib/api/errors";
import { toFieldError } from "@/lib/validation";

type ApiResult<D = unknown> = {
  data?: D;
  error?: unknown;
  response: Response;
};

function useFieldMessage() {
  const t = useTranslations("Errors.fields");
  return ({ code, params }: FieldError) =>
    t(code, {
      min: params?.min ?? 0,
      max: params?.max ?? 0,
      allowed: params?.allowed?.join(", ") ?? "",
    });
}

export function useSchemaResolver<
  T extends z.ZodObject<Record<string, z.ZodType<FieldValues[string]>>>,
>(schema: T) {
  const fieldMessage = useFieldMessage();
  return zodResolver(schema, {
    error: (issue) => fieldMessage(toFieldError(issue)),
  });
}

export function useFormErrors<T extends FieldValues>(form: UseFormReturn<T>) {
  const t = useTranslations("Errors");
  const fieldMessage = useFieldMessage();

  function showRoot(message: string) {
    form.setError("root.server", { message });
  }

  function report({ error, response }: ApiResult) {
    if (!isApiError(error)) {
      showRoot(t("unexpected"));
      return;
    }

    const known = Object.keys(form.getValues());
    const fields = Object.entries(error.fields ?? {});
    let focused = false;
    for (const name of known) {
      const fieldError = error.fields?.[name];
      if (!fieldError) continue;
      form.setError(
        name as Path<T>,
        { type: "server", message: fieldMessage(fieldError) },
        { shouldFocus: !focused },
      );
      focused = true;
    }
    if (fields.length > 0 && fields.every(([name]) => known.includes(name))) {
      return;
    }

    const retryAfter = Number(response.headers.get("Retry-After"));
    if (error.code === "RATE_LIMITED" && retryAfter > 0) {
      showRoot(t("retryAfter", { seconds: retryAfter }));
      return;
    }
    showRoot(t(`api.${error.code}`));
  }

  async function send<D>(request: () => Promise<ApiResult<D>>) {
    let result: ApiResult<D>;
    try {
      result = await request();
    } catch {
      showRoot(t("network"));
      return null;
    }
    if (result.response.ok) return { data: result.data as D };
    report(result);
    return null;
  }

  return { send };
}
