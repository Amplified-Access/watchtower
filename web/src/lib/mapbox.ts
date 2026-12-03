import mapboxgl from "mapbox-gl";

// Mapbox throws this from its constructor when the browser won't give it a
// WebGL2 context: hardware acceleration turned off, a blocklisted GPU or
// driver, or a headless browser. That is the visitor's setup, not a bug, and
// thrown from an effect it took down the whole page (WATCHTOWER-FRONTEND-3),
// so the maps show <MapUnavailable /> in its place instead.
const WEBGL_FAILURE = "Failed to initialize WebGL";

/**
 * `new mapboxgl.Map(options)`, or null when the browser can't run WebGL.
 * Any other error is rethrown, so real bugs still reach the error boundary.
 */
export const createMap = (options: mapboxgl.MapOptions): mapboxgl.Map | null => {
  try {
    return new mapboxgl.Map(options);
  } catch (error) {
    if (error instanceof Error && error.message.startsWith(WEBGL_FAILURE)) return null;
    throw error;
  }
};
