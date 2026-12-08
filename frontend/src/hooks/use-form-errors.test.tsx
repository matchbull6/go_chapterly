// @vitest-environment happy-dom
import { act, cleanup, renderHook } from "@testing-library/react";
import { NextIntlClientProvider } from "next-intl";
import type { ReactNode } from "react";
import { useForm } from "react-hook-form";
import { afterEach, describe, expect, it } from "vitest";
import { z } from "zod";

import { text } from "@/lib/validation";

import messages from "../../../i18n/en.json";
import { useFormErrors, useSchemaResolver } from "./use-form-errors";

type Values = { login: string; password: string };
type ApiResult = { data?: unknown; error?: unknown; response: Response };

afterEach(() => {
  cleanup();
  document.body.innerHTML = "";
});

function wrapper({ children }: { children: ReactNode }) {
  return (
    <NextIntlClientProvider locale="en" messages={messages}>
      {children}
    </NextIntlClientProvider>
  );
}

const ok = (data: unknown) => async (): Promise<ApiResult> => ({
  data,
  response: new Response(null, { status: 200 }),
});

const apiError =
  (status: number, error: unknown, headers?: HeadersInit) =>
  async (): Promise<ApiResult> => ({
    error,
    response: new Response(null, { status, headers }),
  });

const networkDown = () => async (): Promise<ApiResult> => {
  throw new TypeError("Failed to fetch");
};

function renderForm() {
  const { result } = renderHook(
    () => {
      const form = useForm<Values>({
        defaultValues: { login: "", password: "" },
      });
      const { send } = useFormErrors(form);
      return { form, send, errors: form.formState.errors };
    },
    { wrapper },
  );

  const inputs = {
    login: document.createElement("input"),
    password: document.createElement("input"),
  };
  for (const [name, input] of Object.entries(inputs)) {
    document.body.append(input);
    result.current.form.register(name as keyof Values).ref(input);
  }

  return {
    send: (request: () => Promise<ApiResult>) =>
      act(() => result.current.send(request)),
    fieldError: (name: keyof Values) => result.current.errors[name]?.message,
    formError: () => result.current.errors.root?.server?.message,
    focused: () => document.activeElement,
    inputs,
  };
}

describe("useFormErrors", () => {
  it("returns data on success without errors", async () => {
    const form = renderForm();
    const result = await form.send(ok({ id: "u1" }));

    expect(result).toEqual({ data: { id: "u1" } });
    expect(form.fieldError("login")).toBeUndefined();
    expect(form.formError()).toBeUndefined();
  });

  it("shows server field errors and focuses the first field", async () => {
    const form = renderForm();
    const result = await form.send(
      apiError(422, {
        code: "VALIDATION_ERROR",
        fields: {
          password: { code: "too_short", params: { min: 8 } },
          login: { code: "required" },
        },
      }),
    );

    expect(result).toBeNull();
    expect(form.fieldError("login")).toBe("Required");
    expect(form.fieldError("password")).toBe("At least 8 characters");
    expect(form.formError()).toBeUndefined();
    expect(form.focused()).toBe(form.inputs.login);
  });

  it("focuses the only field with an error", async () => {
    const form = renderForm();
    await form.send(
      apiError(422, {
        code: "VALIDATION_ERROR",
        fields: { password: { code: "required" } },
      }),
    );

    expect(form.focused()).toBe(form.inputs.password);
  });

  it("adds a form message when a field is not in the form", async () => {
    const form = renderForm();
    await form.send(
      apiError(422, {
        code: "VALIDATION_ERROR",
        fields: {
          login: { code: "required" },
          email: { code: "invalid_email" },
        },
      }),
    );

    expect(form.fieldError("login")).toBe("Required");
    expect(form.formError()).toBe("Check the form for errors");
  });

  it("translates an error code without fields", async () => {
    const form = renderForm();
    await form.send(apiError(401, { code: "INVALID_CREDENTIALS" }));

    expect(form.formError()).toBe("Invalid login or password");
  });

  it("shows Retry-After when rate limited", async () => {
    const form = renderForm();
    await form.send(
      apiError(429, { code: "RATE_LIMITED" }, { "Retry-After": "30" }),
    );

    expect(form.formError()).toBe("Too many attempts. Try again in 30 seconds");
  });

  it("uses the generic rate limit message without Retry-After", async () => {
    const form = renderForm();
    await form.send(apiError(429, { code: "RATE_LIMITED" }));

    expect(form.formError()).toBe("Too many attempts. Try again later");
  });

  it("shows a network message when the request throws", async () => {
    const form = renderForm();
    const result = await form.send(networkDown());

    expect(result).toBeNull();
    expect(form.formError()).toBe(
      "Could not reach the server. Check your connection and try again",
    );
  });

  it("shows a generic message when the body is not an API error", async () => {
    const form = renderForm();
    await form.send(apiError(502, undefined));

    expect(form.formError()).toBe("Something went wrong. Try again later");
  });
});

describe("useSchemaResolver", () => {
  it("translates client validation errors", async () => {
    const schema = z.object({
      login: text({ min: 3, max: 10 }),
      password: text({ max: 10 }),
    });
    const { result } = renderHook(
      () => {
        const form = useForm<Values>({
          resolver: useSchemaResolver(schema),
          defaultValues: { login: "ab", password: "" },
        });
        return { form, errors: form.formState.errors };
      },
      { wrapper },
    );

    await act(() => result.current.form.trigger());

    expect(result.current.errors.login?.message).toBe("At least 3 characters");
  });
});
