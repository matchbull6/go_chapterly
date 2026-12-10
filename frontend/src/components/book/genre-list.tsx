import type { components } from "@/lib/api/schema";

type Genre = components["schemas"]["Genre"];

export function GenreList({ genres }: { genres: Genre[] }) {
  if (genres.length === 0) return null;

  return (
    <ul className="flex flex-wrap gap-1.5">
      {genres.map((genre) => (
        <li
          key={genre.id}
          className="rounded-md bg-muted px-2 py-0.5 text-xs text-muted-foreground"
        >
          {genre.name}
        </li>
      ))}
    </ul>
  );
}
