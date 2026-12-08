"use client";

import { LogOut } from "lucide-react";
import { useLocale, useTranslations } from "next-intl";

import { Button } from "@/components/ui/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { useSession } from "@/hooks/use-session";
import { getPathname, Link } from "@/i18n/navigation";
import { fetchClient } from "@/lib/api/client";

export function UserMenu() {
  const t = useTranslations("UserMenu");
  const locale = useLocale();
  const { data: user, isPending } = useSession();

  if (isPending) {
    return (
      <div aria-hidden className="h-8 w-16 animate-pulse rounded-lg bg-muted" />
    );
  }

  if (!user) {
    return (
      <Button
        variant="outline"
        nativeButton={false}
        render={<Link href="/login" />}
      >
        {t("login")}
      </Button>
    );
  }

  async function logout() {
    await fetchClient.POST("/auth/logout").catch(() => undefined);
    window.location.assign(getPathname({ href: "/", locale }));
  }

  return (
    <DropdownMenu>
      <DropdownMenuTrigger
        render={<Button variant="ghost" className="max-w-40" />}
      >
        <span className="truncate">{user.display_name}</span>
      </DropdownMenuTrigger>
      <DropdownMenuContent align="end" className="w-56">
        <DropdownMenuGroup>
          <DropdownMenuLabel className="truncate">
            {user.email}
          </DropdownMenuLabel>
        </DropdownMenuGroup>
        <DropdownMenuSeparator />
        <DropdownMenuItem onClick={logout}>
          <LogOut />
          {t("logout")}
        </DropdownMenuItem>
      </DropdownMenuContent>
    </DropdownMenu>
  );
}
