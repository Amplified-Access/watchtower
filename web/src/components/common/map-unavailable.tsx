"use client";

import { MapPinOff } from "lucide-react";
import { useTranslations } from "next-intl";
import { cn } from "@/lib/utils";

// Shown in place of a Mapbox map when the browser can't run WebGL (see
// createMap in lib/mapbox.ts). It fills the map's frame, so layouts keep
// their shape.
const MapUnavailable = ({ className }: { className?: string }) => {
  const t = useTranslations("Common");
  return (
    <div
      role="status"
      className={cn(
        "flex h-full w-full items-center justify-center rounded-lg bg-muted p-4 text-center",
        className,
      )}
    >
      <div className="flex max-w-xs flex-col items-center gap-2 text-sm text-muted-foreground">
        <MapPinOff className="size-6" aria-hidden />
        <p>{t("mapUnavailable")}</p>
      </div>
    </div>
  );
};

export default MapUnavailable;
