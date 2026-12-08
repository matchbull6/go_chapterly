"use client";

import { useEffect } from "react";

import { useSession } from "@/hooks/use-session";
import { useRouter } from "@/i18n/navigation";

export function RedirectIfAuthenticated() {
  const { data: user } = useSession();
  const router = useRouter();

  useEffect(() => {
    if (user) router.replace("/");
  }, [user, router]);

  return null;
}
