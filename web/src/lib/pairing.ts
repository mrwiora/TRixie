export interface Access {
  /** Origin of the TRixie server that holds the data. */
  server: string;
  secret: string;
}

/** Read an access QR code: https://<server>/app/#pair=<secret>. Null if it is something else. */
export function parsePairingLink(text: string): Access | null {
  let url: URL;
  try {
    url = new URL(text.trim());
  } catch {
    return null;
  }
  const secret = /^#pair=([\w-]{43})$/.exec(url.hash)?.[1];
  if (!secret || !["https:", "http:"].includes(url.protocol)) return null;
  return { server: url.origin, secret };
}
