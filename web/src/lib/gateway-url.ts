/** Same-origin BFF path; forwards to platform/auth (see /api/gateway). */
export function gatewayUrl(apiPath: string): string {
  const p = apiPath.replace(/^\/+/, "");
  return `/api/gateway/${p}`;
}
