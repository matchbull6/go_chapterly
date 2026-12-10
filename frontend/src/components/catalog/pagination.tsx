import { ChevronLeft, ChevronRight } from "lucide-react";
import { useTranslations } from "next-intl";

import { Link } from "@/i18n/navigation";
import { type BookSort, catalogQuery } from "@/lib/catalog";

type PaginationProps = {
  page: number;
  pages: number;
  sort: BookSort;
};

const linkClass =
  "inline-flex items-center gap-1 rounded-md px-3 py-1.5 hover:bg-muted aria-disabled:pointer-events-none aria-disabled:opacity-50";

export function Pagination({ page, pages, sort }: PaginationProps) {
  const t = useTranslations("Catalog.pagination");
  if (pages <= 1) return null;

  const href = (target: number) => ({
    pathname: "/books",
    query: catalogQuery({ page: target, sort }),
  });
  const hasPrevious = page > 1;
  const hasNext = page < pages;

  return (
    <nav
      aria-label={t("label")}
      className="flex items-center justify-between text-sm"
    >
      <Link
        href={href(page - 1)}
        aria-disabled={!hasPrevious}
        tabIndex={hasPrevious ? undefined : -1}
        className={linkClass}
      >
        <ChevronLeft className="size-4" aria-hidden />
        {t("previous")}
      </Link>
      <span className="text-muted-foreground">
        {t("page", { page, pages })}
      </span>
      <Link
        href={href(page + 1)}
        aria-disabled={!hasNext}
        tabIndex={hasNext ? undefined : -1}
        className={linkClass}
      >
        {t("next")}
        <ChevronRight className="size-4" aria-hidden />
      </Link>
    </nav>
  );
}
