/**
 * Headers telling the Go API which visitor a server-side call is for, so its
 * rate limits count that visitor rather than this server, whose few addresses
 * every visitor shares. The API ignores them unless the secret matches.
 *
 * `requestHeaders` are the incoming request's: Vercel sets x-real-ip itself,
 * so a visitor can't choose it.
 */
export function visitorHeaders(requestHeaders: Headers): Record<string, string> {
  const secret = process.env.VISITOR_IP_SECRET;
  const ip = requestHeaders.get("x-real-ip");
  if (!secret || !ip) return {};
  return { "X-Visitor-IP": ip, "X-Visitor-Secret": secret };
}
