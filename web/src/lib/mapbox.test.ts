import mapboxgl from "mapbox-gl";
import { createMap } from "./mapbox";

jest.mock("mapbox-gl", () => ({ __esModule: true, default: { Map: jest.fn() } }));

const options = { container: "map" } as mapboxgl.MapOptions;

const constructorThrows = (error: Error) =>
  (mapboxgl.Map as unknown as jest.Mock).mockImplementationOnce(() => {
    throw error;
  });

describe("createMap", () => {
  it.each([
    ["no WebGL2 context", new Error("Failed to initialize WebGL.")],
    [
      "a context without WebGL2's methods",
      new TypeError("s.texStorage2D is not a function"),
    ],
  ])("returns null given %s", (_, error) => {
    constructorThrows(error);
    expect(createMap(options)).toBeNull();
  });

  it("rethrows any other error", () => {
    const error = new TypeError("s.somethingElse is not a function");
    constructorThrows(error);
    expect(() => createMap(options)).toThrow(error);
  });
});
