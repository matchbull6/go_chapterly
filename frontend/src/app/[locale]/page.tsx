import { useTranslations } from "next-intl";

export default function Home() {
  const t = useTranslations("HomePage");

  return (
    <main className="mx-auto flex w-full max-w-5xl flex-1 flex-col justify-center px-6 py-24">
      <h1 className="font-heading text-4xl font-semibold tracking-tight">
        Chapterly
      </h1>
      <p className="mt-4 text-lg text-muted-foreground">{t("tagline")}</p>
    </main>
  );
}
