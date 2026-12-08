import { useTranslations } from "next-intl";

import { StatusPage } from "@/components/status-page";
import { Button } from "@/components/ui/button";
import { Link } from "@/i18n/navigation";

export default function NotFound() {
  const t = useTranslations("NotFoundPage");

  return (
    <StatusPage
      code="404"
      title={t("title")}
      description={t("description")}
      action={
        <Button nativeButton={false} render={<Link href="/" />}>
          {t("home")}
        </Button>
      }
    />
  );
}
