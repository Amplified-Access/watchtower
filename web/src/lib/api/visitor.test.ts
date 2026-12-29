import { visitorHeaders } from "./visitor";

const incoming = (headers: Record<string, string>) =>
  ({ get: (name: string) => headers[name] ?? null }) as Headers;

describe("visitorHeaders", () => {
  afterEach(() => {
    delete process.env.VISITOR_IP_SECRET;
  });

  it("passes on the visitor's address with the secret", () => {
    process.env.VISITOR_IP_SECRET = "s3cret";
    expect(visitorHeaders(incoming({ "x-real-ip": "203.0.113.7" }))).toEqual({
      "X-Visitor-IP": "203.0.113.7",
      "X-Visitor-Secret": "s3cret",
    });
  });

  it("sends nothing without a secret", () => {
    expect(visitorHeaders(incoming({ "x-real-ip": "203.0.113.7" }))).toEqual({});
  });

  it("sends nothing without an address, and doesn't trust x-forwarded-for", () => {
    process.env.VISITOR_IP_SECRET = "s3cret";
    expect(visitorHeaders(incoming({ "x-forwarded-for": "203.0.113.7" }))).toEqual({});
  });
});
