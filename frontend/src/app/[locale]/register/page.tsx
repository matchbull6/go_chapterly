import type { Metadata } from "next";
import { useTranslations } from "next-intl";
import { getTranslations } from "next-intl/server";

import { AuthCard } from "@/components/auth/auth-card";
import { RegisterForm } from "@/components/auth/register-form";

export async function generateMetadata(): Promise<Metadata> {
  const t = await getTranslations("Auth.register");
  return { title: t("title") };
}

export default function RegisterPage() {
  const t = useTranslations("Auth.register");

  return (
    <AuthCard
      title={t("title")}
      description={t("description")}
      switchPrompt={t("switchPrompt")}
      switchLink={t("switchLink")}
      switchHref="/login"
    >
      <RegisterForm />
    </AuthCard>
  );
}
