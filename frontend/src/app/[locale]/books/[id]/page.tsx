import type { Metadata } from "next";
import { notFound } from "next/navigation";
import { getFormatter, getLocale, getTranslations } from "next-intl/server";
import { cache, Suspense } from "react";

import { BookFacts } from "@/components/book/book-facts";
import { GenreList } from "@/components/book/genre-list";
import { permanentRedirect } from "@/i18n/navigation";
import { serverClient } from "@/lib/api/server";
import { bookPath, excerpt } from "@/lib/book";

const getBook = cache(async (id: string) => {
  const locale = await getLocale();
  const { data, response } = await serverClient.GET("/books/{id}", {
    params: { path: { id }, query: { locale } },
  });
  if (response.status === 404) notFound();
  if (!data) throw new Error(`GET /books/{id} failed: ${response.status}`);
  if (id !== String(data.public_id)) {
    permanentRedirect({ href: bookPath(data.public_id), locale });
  }
  return data;
});

export async function generateMetadata({
  params,
}: PageProps<"/[locale]/books/[id]">): Promise<Metadata> {
  const book = await getBook((await params).id);
  return {
    title: book.title,
    description: excerpt(book.description, 200) || undefined,
  };
}

export default function BookPage({
  params,
}: PageProps<"/[locale]/books/[id]">) {
  return (
    <main className="mx-auto flex w-full max-w-3xl flex-1 flex-col gap-6 px-6 py-10">
      <Suspense fallback={<BookSkeleton />}>
        <Book params={params} />
      </Suspense>
    </main>
  );
}

async function Book({
  params,
}: Pick<PageProps<"/[locale]/books/[id]">, "params">) {
  const book = await getBook((await params).id);
  const t = await getTranslations("Book");
  const format = await getFormatter();
  const locale = await getLocale();
  const date = (value: string) =>
    format.dateTime(new Date(value), { dateStyle: "medium" });
  const originalLanguage =
    book.original_language &&
    new Intl.DisplayNames([locale], { type: "language" }).of(
      book.original_language,
    );

  return (
    <>
      <header className="flex flex-col gap-2">
        <h1 className="font-heading text-3xl font-semibold tracking-tight">
          {book.title}
        </h1>
        <p className="text-lg">
          {book.authors.map((author) => author.display_name).join(", ")}
        </p>
      </header>
      <div className="flex flex-col gap-2 text-sm">
        <BookFacts book={book} />
        {originalLanguage && (
          <p className="text-muted-foreground">
            {t("originalLanguage", { language: originalLanguage })}
          </p>
        )}
        <GenreList genres={book.genres} />
      </div>
      {book.description && (
        <p className="whitespace-pre-line">{book.description}</p>
      )}
      {book.tags.length > 0 && (
        <ul className="flex flex-wrap gap-x-3 gap-y-1 text-sm text-muted-foreground">
          {book.tags.map((tag) => (
            <li key={tag}>#{tag}</li>
          ))}
        </ul>
      )}
      <dl className="grid grid-cols-[auto_1fr] gap-x-4 gap-y-1 text-sm text-muted-foreground">
        <dt>{t("published")}</dt>
        <dd>{date(book.published_at)}</dd>
        <dt>{t("updated")}</dt>
        <dd>{date(book.updated_at)}</dd>
      </dl>
    </>
  );
}

function BookSkeleton() {
  return (
    <div className="flex flex-col gap-6" aria-hidden>
      <div className="h-9 w-2/3 animate-pulse rounded-md bg-muted" />
      <div className="h-6 w-1/3 animate-pulse rounded-md bg-muted" />
      <div className="h-24 animate-pulse rounded-xl bg-muted" />
    </div>
  );
}
