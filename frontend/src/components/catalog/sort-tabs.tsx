import { useTranslations } from "next-intl";

import { Link } from "@/i18n/navigation";
import { type BookSort, bookSorts, catalogQuery } from "@/lib/catalog";

export function SortTabs({ current }: { current: BookSort }) {
  const t = useTranslations("Catalog.sort");

  return (
    <nav
      aria-label={t("label")}
      className="flex gap-1 rounded-lg bg-muted p-1 text-sm"
    >
      {bookSorts.map((sort) => (
        <Link
          key={sort}
          href={{ pathname: "/books", query: catalogQuery({ page: 1, sort }) }}
          aria-current={sort === current ? "page" : undefined}
          className="rounded-md px-3 py-1 text-muted-foreground aria-[current=page]:bg-background aria-[current=page]:text-foreground aria-[current=page]:shadow-sm"
        >
          {t(sort)}
        </Link>
      ))}
    </nav>
  );
}
