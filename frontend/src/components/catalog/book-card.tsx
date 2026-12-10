import { useFormatter, useTranslations } from "next-intl";

import { BookFacts } from "@/components/book/book-facts";
import { GenreList } from "@/components/book/genre-list";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { Link } from "@/i18n/navigation";
import type { components } from "@/lib/api/schema";
import { bookPath } from "@/lib/book";

type Book = components["schemas"]["BookListItem"];

export function BookCard({ book }: { book: Book }) {
  const t = useTranslations("Catalog");
  const format = useFormatter();

  return (
    <Card size="sm">
      <CardHeader>
        <CardTitle>
          <Link
            href={bookPath(book.public_id)}
            className="hover:underline hover:underline-offset-4"
          >
            {book.title}
          </Link>
        </CardTitle>
        <CardDescription>
          {book.authors.map((author) => author.display_name).join(", ")}
        </CardDescription>
      </CardHeader>
      <CardContent className="flex flex-col gap-2">
        <BookFacts book={book} />
        <GenreList genres={book.genres} />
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
