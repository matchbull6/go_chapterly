import type { ReactNode } from "react";

type StatusPageProps = {
  code?: string;
  title: string;
  description: string;
  action: ReactNode;
};

export function StatusPage({
  code,
  title,
  description,
  action,
}: StatusPageProps) {
  return (
    <main className="mx-auto flex w-full max-w-5xl flex-1 flex-col items-start justify-center gap-4 px-6 py-24">
      {code && (
        <p className="text-sm font-medium text-muted-foreground">{code}</p>
      )}
      <h1 className="font-heading text-3xl font-semibold tracking-tight">
        {title}
      </h1>
      <p className="text-muted-foreground">{description}</p>
      <div className="mt-2">{action}</div>
    </main>
  );
}
