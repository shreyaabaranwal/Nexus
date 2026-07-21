// Decodes (does NOT verify — verification happens server-side) the JWT
// payload client-side to read organization_id, which the login response
// doesn't expose directly but the token itself carries.
export function decodeToken(token: string): { user_id: string; organization_id: string; role: string } | null {
  try {
    const payload = token.split(".")[1];
    const decoded = JSON.parse(atob(payload.replace(/-/g, "+").replace(/_/g, "/")));
    return decoded;
  } catch {
    return null;
  }
}