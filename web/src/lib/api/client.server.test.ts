/** @jest-environment node */
import { api } from "./client";

const mockHeaders = jest.fn();
jest.mock("next/headers", () => ({
  cookies: async () => ({ get: () => undefined }),
  headers: () => mockHeaders(),
}));

const sentHeaders = () => (global.fetch as jest.Mock).mock.calls[0][1].headers;

describe("api on the server", () => {
  beforeEach(() => {
    process.env.VISITOR_IP_SECRET = "s3cret";
    global.fetch = jest.fn().mockResolvedValue(Response.json({ success: true }));
  });
  afterEach(() => {
    delete process.env.VISITOR_IP_SECRET;
  });

  it("says which visitor the call is for", async () => {
    mockHeaders.mockResolvedValue(new Headers({ "x-real-ip": "203.0.113.7" }));
    await api.get("/organizations");
    expect(sentHeaders()).toMatchObject({
      "X-Visitor-IP": "203.0.113.7",
      "X-Visitor-Secret": "s3cret",
    });
  });

  it("refuses redirects, so the secret stays with the API", async () => {
    mockHeaders.mockResolvedValue(new Headers({ "x-real-ip": "203.0.113.7" }));
    await api.get("/organizations");
    expect((global.fetch as jest.Mock).mock.calls[0][1].redirect).toBe("error");
  });

  it("still makes the call outside a request", async () => {
    mockHeaders.mockRejectedValue(new Error("outside a request scope"));
    const res = await api.get("/organizations");
    expect(res.success).toBe(true);
    expect(sentHeaders()).not.toHaveProperty("X-Visitor-Secret");
  });
});
