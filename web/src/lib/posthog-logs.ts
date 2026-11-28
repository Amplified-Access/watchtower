import { SeverityNumber } from "@opentelemetry/api-logs";
import { OTLPLogExporter } from "@opentelemetry/exporter-logs-otlp-http";
import { resourceFromAttributes } from "@opentelemetry/resources";
import { BatchLogRecordProcessor, LoggerProvider } from "@opentelemetry/sdk-logs";

const key = process.env.NEXT_PUBLIC_POSTHOG_KEY;
const host = process.env.NEXT_PUBLIC_POSTHOG_HOST;

if ((!key || !host) && process.env.NODE_ENV !== "production") {
  if (!key) {
    console.warn(
      "NEXT_PUBLIC_POSTHOG_KEY variable required by PostHog is missing or un-configured, this causes events to be silently missed. This error stops appearing once NEXT_PUBLIC_POSTHOG_KEY is configured",
    );
  }
  if (!host) {
    console.warn(
      "NEXT_PUBLIC_POSTHOG_HOST variable required by PostHog is missing or un-configured, this causes events to be silently missed. This error stops appearing once NEXT_PUBLIC_POSTHOG_HOST is configured",
    );
  }
}

export const posthogLoggerProvider =
  key && host
    ? new LoggerProvider({
        resource: resourceFromAttributes({ "service.name": "watchtower-web" }),
        processors: [
          new BatchLogRecordProcessor({
            exporter: new OTLPLogExporter({
              url: `${host.replace(/\/$/, "")}/i/v1/logs`,
              headers: {
                Authorization: `Bearer ${key}`,
                "Content-Type": "application/json",
              },
            }),
          }),
        ],
      })
    : null;

// This dedicated logger intentionally exports only records added by this integration.
export const posthogLogger = posthogLoggerProvider?.getLogger("watchtower-posthog-logs");
export const flushPosthogLogs = () => posthogLoggerProvider?.forceFlush() ?? Promise.resolve();
export { SeverityNumber };
