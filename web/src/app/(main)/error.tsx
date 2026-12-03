"use client";

import * as Sentry from "@sentry/nextjs";
import posthog from "posthog-js";
import { startTransition, useEffect } from "react";
import { useRouter } from "next/navigation";
import { useTranslations } from "next-intl";
import { Button } from "@/components/ui/button";

// A crash in one public page's components lands here, inside the root and
// (main) layouts, so the header, styles and translations stay. Without it the
// error went all the way up to global-error.tsx, which replaces the whole
// document (WATCHTOWER-FRONTEND-3 blanked the home page that way).
export default function MainError({
  error,
  reset,
}: {
  error: Error & { digest?: string };
  reset: () => void;
}) {
  const t = useTranslations("Common");
  const router = useRouter();

  useEffect(() => {
    Sentry.captureException(error);
    posthog.captureException(error);
  }, [error]);

  // reset() alone re-renders from the server output already cached, so a
  // page that failed on the server (Sanity down, say) would fail again. The
  // refresh fetches it anew; for a crash in the browser it is harmless.
  const retry = () =>
    startTransition(() => {
      router.refresh();
      reset();
    });

  return (
    <div className="flex min-h-[60vh] flex-col items-center justify-center gap-4 px-4 text-center">
      <h2 className="text-lg font-semibold">{t("error")}</h2>
      <Button onClick={retry}>{t("tryAgain")}</Button>
    </div>
  );
}
