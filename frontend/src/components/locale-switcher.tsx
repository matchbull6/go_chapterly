"use client";

import { Languages } from "lucide-react";
import { type Locale, useLocale, useTranslations } from "next-intl";
import { Suspense, useTransition } from "react";

import { Button } from "@/components/ui/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuRadioGroup,
  DropdownMenuRadioItem,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { usePathname, useRouter } from "@/i18n/navigation";
import { routing } from "@/i18n/routing";

const localeNames: Record<Locale, string> = {
  en: "English",
  ru: "Русский",
};

export function LocaleSwitcher() {
  return (
    <Suspense fallback={<SwitcherFallback />}>
      <Switcher />
    </Suspense>
  );
}

function SwitcherFallback() {
  const t = useTranslations("LocaleSwitcher");

  return (
    <Button variant="ghost" size="icon" aria-label={t("label")} disabled>
      <Languages />
    </Button>
  );
}

function Switcher() {
  const t = useTranslations("LocaleSwitcher");
  const locale = useLocale();
  const router = useRouter();
  const pathname = usePathname();
  const [isPending, startTransition] = useTransition();

  function onValueChange(next: Locale) {
    startTransition(() => router.replace(pathname, { locale: next }));
  }

  return (
    <DropdownMenu>
      <DropdownMenuTrigger
        render={
          <Button
            variant="ghost"
            size="icon"
            aria-label={t("label")}
            disabled={isPending}
          />
        }
      >
        <Languages />
      </DropdownMenuTrigger>
      <DropdownMenuContent align="end">
        <DropdownMenuRadioGroup value={locale} onValueChange={onValueChange}>
          {routing.locales.map((l) => (
            <DropdownMenuRadioItem key={l} value={l} lang={l}>
              {localeNames[l]}
            </DropdownMenuRadioItem>
          ))}
        </DropdownMenuRadioGroup>
      </DropdownMenuContent>
    </DropdownMenu>
  );
}
