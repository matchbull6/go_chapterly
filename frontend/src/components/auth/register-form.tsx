"use client";

import { useTranslations } from "next-intl";
import { useForm } from "react-hook-form";
import { z } from "zod";

import { TextField } from "@/components/text-field";
import { Button } from "@/components/ui/button";
import { FieldError, FieldGroup } from "@/components/ui/field";
import { useFormErrors, useSchemaResolver } from "@/hooks/use-form-errors";
import { useSetSessionUser } from "@/hooks/use-session";
import { useRouter } from "@/i18n/navigation";
import { fetchClient } from "@/lib/api/client";
import { email, text } from "@/lib/validation";

const schema = z.object({
  display_name: text({ min: 1, max: 100, trim: true }),
  email: email({ max: 254 }),
  password: text({ min: 8, max: 128, noControl: true }),
});

type Values = z.infer<typeof schema>;

export function RegisterForm() {
  const t = useTranslations("Auth.register");
  const router = useRouter();
  const form = useForm<Values>({
    resolver: useSchemaResolver(schema),
    defaultValues: { display_name: "", email: "", password: "" },
  });
  const { send } = useFormErrors(form);
  const setSessionUser = useSetSessionUser();

  async function onSubmit(body: Values) {
    const result = await send(() =>
      fetchClient.POST("/auth/register", { body }),
    );
    if (!result) return;
    await setSessionUser(result.data.user);
    form.reset();
    router.replace("/");
  }

  return (
    <form
      noValidate
      onSubmit={form.handleSubmit(onSubmit)}
      className="flex flex-col gap-6"
    >
      <FieldGroup>
        <TextField
          control={form.control}
          name="display_name"
          label={t("displayName")}
          autoComplete="name"
          required
        />
        <TextField
          control={form.control}
          name="email"
          label={t("email")}
          type="email"
          autoComplete="email"
          required
        />
        <TextField
          control={form.control}
          name="password"
          label={t("password")}
          type="password"
          autoComplete="new-password"
          required
        />
      </FieldGroup>
      <FieldError errors={[form.formState.errors.root?.server]} />
      <Button type="submit" size="lg" disabled={form.formState.isSubmitting}>
        {t("submit")}
      </Button>
    </form>
  );
}
