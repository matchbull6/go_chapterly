import type { Metadata } from "next";
import { useTranslations } from "next-intl";
import { getTranslations } from "next-intl/server";

import { AuthCard } from "@/components/auth/auth-card";
import { LoginForm } from "@/components/auth/login-form";

export async function generateMetadata(): Promise<Metadata> {
  const t = await getTranslations("Auth.login");
  return { title: t("title") };
}

export default function LoginPage() {
  const t = useTranslations("Auth.login");

  return (
    <AuthCard
      title={t("title")}
      description={t("description")}
      switchPrompt={t("switchPrompt")}
      switchLink={t("switchLink")}
      switchHref="/register"
    >
      <LoginForm />
    </AuthCard>
  );
}
