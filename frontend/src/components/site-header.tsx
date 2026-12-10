import { useTranslations } from "next-intl";

import { LocaleSwitcher } from "@/components/locale-switcher";
import { ThemeToggle } from "@/components/theme-toggle";
import { UserMenu } from "@/components/user-menu";
import { Link } from "@/i18n/navigation";

export function SiteHeader() {
  const t = useTranslations("SiteHeader");

  return (
    <header className="border-b">
      <div className="mx-auto flex h-14 w-full max-w-5xl items-center justify-between px-6">
        <div className="flex items-center gap-6">
          <Link href="/" className="font-heading text-lg font-semibold">
            Chapterly
          </Link>
          <nav className="text-sm">
            <Link
              href="/books"
              className="text-muted-foreground hover:text-foreground"
            >
              {t("catalog")}
            </Link>
          </nav>
        </div>
        <div className="flex items-center gap-1">
          <LocaleSwitcher />
          <ThemeToggle />
          <UserMenu />
        </div>
      </div>
    </header>
  );
}
