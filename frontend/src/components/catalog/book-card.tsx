import { useFormatter, useLocale, useTranslations } from "next-intl";

import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import type { components } from "@/lib/api/schema";

type Book = components["schemas"]["BookListItem"];

export function BookCard({ book }: { book: Book }) {
  const t = useTranslations("Catalog");
  const tForm = useTranslations("BookForm");
  const tFormat = useTranslations("BookFormat");
  const tStatus = useTranslations("BookStatus");
  const format = useFormatter();
  const locale = useLocale();
  const language = new Intl.DisplayNames([locale], { type: "language" }).of(
    book.language,
  );

  return (
    <Card size="sm">
      <CardHeader>
        <CardTitle>{book.title}</CardTitle>
        <CardDescription>
          {book.authors.map((author) => author.display_name).join(", ")}
        </CardDescription>
      </CardHeader>
      <CardContent className="flex flex-col gap-2">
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
        {book.genres.length > 0 && (
          <ul className="flex flex-wrap gap-1.5">
            {book.genres.map((genre) => (
              <li
                key={genre.id}
                className="rounded-md bg-muted px-2 py-0.5 text-xs text-muted-foreground"
              >
                {genre.name}
              </li>
            ))}
          </ul>
        )}
        <p className="text-xs text-muted-foreground">
          {t("updated", {
            date: format.dateTime(new Date(book.updated_at), {
              dateStyle: "medium",
            }),
          })}
        </p>
      </CardContent>
    </Card>
  );
}
