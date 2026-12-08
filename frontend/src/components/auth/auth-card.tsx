import type { ReactNode } from "react";

import {
  Card,
  CardContent,
  CardDescription,
  CardFooter,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { Link } from "@/i18n/navigation";

import { RedirectIfAuthenticated } from "./redirect-if-authenticated";

type AuthCardProps = {
  title: string;
  description: string;
  switchPrompt: string;
  switchLink: string;
  switchHref: "/login" | "/register";
  children: ReactNode;
};

export function AuthCard({
  title,
  description,
  switchPrompt,
  switchLink,
  switchHref,
  children,
}: AuthCardProps) {
  return (
    <main className="mx-auto flex w-full max-w-sm flex-1 flex-col justify-center px-6 py-16">
      <RedirectIfAuthenticated />
      <Card>
        <CardHeader>
          <CardTitle>
            <h1>{title}</h1>
          </CardTitle>
          <CardDescription>{description}</CardDescription>
        </CardHeader>
        <CardContent>{children}</CardContent>
        <CardFooter className="justify-center gap-1 text-sm text-muted-foreground">
          {switchPrompt}
          <Link
            href={switchHref}
            className="font-medium text-foreground underline-offset-4 hover:underline"
          >
            {switchLink}
          </Link>
        </CardFooter>
      </Card>
    </main>
  );
}
