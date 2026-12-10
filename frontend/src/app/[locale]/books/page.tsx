import type { Metadata } from "next";
import { useTranslations } from "next-intl";
import { getLocale, getTranslations } from "next-intl/server";
import { Suspense } from "react";

import { BookCard } from "@/components/catalog/book-card";
import { Pagination } from "@/components/catalog/pagination";
import { SortTabs } from "@/components/catalog/sort-tabs";
import { Link } from "@/i18n/navigation";
import { serverClient } from "@/lib/api/server";
import { catalogPageSize, parseCatalogParams } from "@/lib/catalog";

export async function generateMetadata(): Promise<Metadata> {
  const t = await getTranslations("Catalog");
  return { title: t("title") };
}

export default function CatalogPage({
  searchParams,
}: PageProps<"/[locale]/books">) {
  const t = useTranslations("Catalog");

  return (
    <main className="mx-auto flex w-full max-w-5xl flex-1 flex-col gap-6 px-6 py-10">
      <h1 className="font-heading text-3xl font-semibold tracking-tight">
        {t("title")}
      </h1>
      <Suspense fallback={<CatalogSkeleton />}>
        <Catalog searchParams={searchParams} />
      </Suspense>
    </main>
  );
}

async function Catalog({
  searchParams,
}: Pick<PageProps<"/[locale]/books">, "searchParams">) {
  const { page, sort } = parseCatalogParams(await searchParams);
  const locale = await getLocale();
  const t = await getTranslations("Catalog");

  const { data, response } = await serverClient.GET("/books", {
    params: { query: { page, limit: catalogPageSize, sort, locale } },
  });
  if (!data) throw new Error(`GET /books failed: ${response.status}`);

  const { items, pagination } = data;

  return (
    <div className="flex flex-col gap-6">
      <SortTabs current={sort} />
      {items.length === 0 ? (
        <div className="flex flex-col items-start gap-2 py-12">
          <p className="text-muted-foreground">
            {pagination.total === 0 ? t("empty") : t("emptyPage")}
          </p>
          {pagination.total > 0 && (
            <Link
              href="/books"
              className="text-sm underline underline-offset-4"
            >
              {t("firstPage")}
            </Link>
          )}
        </div>
      ) : (
        <ul className="grid gap-3 sm:grid-cols-2">
          {items.map((book) => (
            <li key={book.id}>
              <BookCard book={book} />
            </li>
          ))}
        </ul>
      )}
      {items.length > 0 && (
        <Pagination
          page={pagination.page}
          pages={pagination.pages}
          sort={sort}
        />
      )}
    </div>
  );
}

function CatalogSkeleton() {
  return (
    <ul className="grid gap-3 sm:grid-cols-2" aria-hidden>
      {Array.from({ length: 6 }, (_, i) => (
        <li key={i} className="h-36 animate-pulse rounded-xl bg-muted" />
      ))}
    </ul>
  );
}
