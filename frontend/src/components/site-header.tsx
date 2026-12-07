import Link from "next/link";

import { ThemeToggle } from "@/components/theme-toggle";

export function SiteHeader() {
  return (
    <header className="border-b">
      <div className="mx-auto flex h-14 w-full max-w-5xl items-center justify-between px-6">
        <Link href="/" className="font-heading text-lg font-semibold">
          Chapterly
        </Link>
        <ThemeToggle />
      </div>
    </header>
  );
}
