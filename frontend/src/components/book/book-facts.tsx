import { useLocale, useTranslations } from "next-intl";

import type { components } from "@/lib/api/schema";

type Book = components["schemas"]["BookListItem"];

export function BookFacts({ book }: { book: Book }) {
  const tForm = useTranslations("BookForm");
  const tFormat = useTranslations("BookFormat");
  const tStatus = useTranslations("BookStatus");
  const locale = useLocale();
  const language = new Intl.DisplayNames([locale], { type: "language" }).of(
    book.language,
  );

  return (
    <p className="text-muted-foreground">
      {[
        tForm(book.form),
        tFormat(book.format),
        tStatus(book.status),
        language,
      ].join(" · ")}
      {book.is_18_plus && (
        <span className="ml-2 font-medium text-destructive">18+</span>
      )}
    </p>
  );
}
