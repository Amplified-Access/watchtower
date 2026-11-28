import * as Sentry from "@sentry/nextjs";

Sentry.init({
  dsn: process.env.NEXT_PUBLIC_SENTRY_DSN,
  environment: process.env.NODE_ENV,
  // Sample every trace locally, a tenth in production.
  tracesSampleRate: process.env.NODE_ENV === "production" ? 0.1 : 1.0,
});
