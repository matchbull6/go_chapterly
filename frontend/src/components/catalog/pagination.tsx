import { ChevronLeft, ChevronRight } from "lucide-react";
import { useTranslations } from "next-intl";
import type { ReactNode } from "react";

import { Link } from "@/i18n/navigation";
import { type BookSort, catalogQuery } from "@/lib/catalog";

type PaginationProps = {
  page: number;
  pages: number;
  sort: BookSort;
};

const stepClass =
  "inline-flex items-center gap-1 rounded-md px-3 py-1.5 hover:bg-muted aria-disabled:opacity-50 aria-disabled:hover:bg-transparent";

export function Pagination({ page, pages, sort }: PaginationProps) {
  const t = useTranslations("Catalog.pagination");
  if (pages <= 1) return null;

  return (
    <nav
      aria-label={t("label")}
      className="flex items-center justify-between text-sm"
    >
      <Step target={page > 1 ? page - 1 : null} sort={sort}>
        <ChevronLeft className="size-4" aria-hidden />
        {t("previous")}
      </Step>
      <span className="text-muted-foreground">
        {t("page", { page, pages })}
      </span>
      <Step target={page < pages ? page + 1 : null} sort={sort}>
        {t("next")}
        <ChevronRight className="size-4" aria-hidden />
      </Step>
    </nav>
  );
}

type StepProps = {
  target: number | null;
  sort: BookSort;
  children: ReactNode;
};

function Step({ target, sort, children }: StepProps) {
  if (target === null) {
    return (
      <span aria-disabled className={stepClass}>
        {children}
      </span>
    );
  }
  return (
    <Link
      href={{ pathname: "/books", query: catalogQuery({ page: target, sort }) }}
      className={stepClass}
    >
      {children}
    </Link>
  );
}
