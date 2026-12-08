"use client";

import { useTranslations } from "next-intl";
import { useEffect } from "react";

import { StatusPage } from "@/components/status-page";
import { Button } from "@/components/ui/button";

export default function ErrorPage({
  error,
  retry,
}: {
  error: unknown;
  retry: () => void;
}) {
  const t = useTranslations("ErrorPage");

  useEffect(() => {
    console.error(error);
  }, [error]);

  return (
    <StatusPage
      title={t("title")}
      description={t("description")}
      action={<Button onClick={() => retry()}>{t("retry")}</Button>}
    />
  );
}
