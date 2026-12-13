export type CharSetVersion = 'old' | 'new';
export type CryptoMode = 'v1' | 'v2';

export interface EncryptOptions {
  version?: CharSetVersion;
  personalSalt?: string | null;
}

export interface EncryptResult {
  password: string;
  mode: CryptoMode;
  version: CharSetVersion;
}

export const OLD_CHARS =
  'ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789!@#$%^&*()_+-=';
export const NEW_CHARS =
  'ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789_';

// OWASP recommended iteration count for PBKDF2-HMAC-SHA512
export const V2_PBKDF2_ITERATIONS = 210_000;
export const V2_DERIVED_BYTES = 64;
export const V2_SALT_PREFIX = 'epassword:v2:';

export function getChars(version: CharSetVersion = 'old'): string {
  return version === 'new' ? NEW_CHARS : OLD_CHARS;
}

export function normalizePersonalSalt(personalSalt?: string | null): string {
  return (personalSalt ?? '').trim();
}

export function resolveCryptoMode(personalSalt?: string | null): CryptoMode {
  return normalizePersonalSalt(personalSalt).length > 0 ? 'v2' : 'v1';
}

export function buildV2Salt(platformInput: string): string {
  return `${V2_SALT_PREFIX}${platformInput}`;
}

/**
 * v1 mapping: 100% backward-compatible with original SHA-256 hashToPassword.
 */
export function hashToPasswordV1(
  hashHex: string,
  version: CharSetVersion = 'old'
): string {
  const chars = getChars(version);
  let password = '';

  password += chars[parseInt(hashHex.slice(0, 2), 16) % 26]; // Uppercase
  password += chars[26 + (parseInt(hashHex.slice(2, 4), 16) % 26)]; // Lowercase
  password += chars[52 + (parseInt(hashHex.slice(4, 6), 16) % 10)]; // Numbers
  if (version === 'new') {
    password += chars[62]; // _
  } else {
    password += chars[62 + (parseInt(hashHex.slice(6, 8), 16) % 14)]; // Symbols
  }

  for (let i = 4; i < 16; i++) {
    const index = parseInt(hashHex.slice(i * 2, i * 2 + 2), 16) % chars.length;
    password += chars[index];
  }

  return password;
}

function readUint16BE(bytes: Uint8Array, offset: number): number {
  return ((bytes[offset] ?? 0) << 8) | (bytes[offset + 1] ?? 0);
}

/**
 * v2 mapping: derives a 16-char password from 64 bytes of PBKDF2-HMAC-SHA512 output,
 * guaranteeing all character classes and deterministically shuffling character positions.
 */
export function bytesToPasswordV2(
  bytes: Uint8Array,
  version: CharSetVersion = 'old'
): string {
  if (bytes.length < V2_DERIVED_BYTES) {
    throw new Error(`Expected at least ${V2_DERIVED_BYTES} derived bytes`);
  }

  const chars = getChars(version);
  const result: string[] = [];

  // Guarantee at least one character from each category
  result.push(chars[readUint16BE(bytes, 0) % 26]); // Uppercase
  result.push(chars[26 + (readUint16BE(bytes, 2) % 26)]); // Lowercase
  result.push(chars[52 + (readUint16BE(bytes, 4) % 10)]); // Numbers
  if (version === 'new') {
    result.push(chars[62]); // _
  } else {
    result.push(chars[62 + (readUint16BE(bytes, 6) % 14)]); // Symbols
  }

  // Fill remaining 12 characters using bytes 8..31
  for (let i = 4; i < 16; i++) {
    const index = readUint16BE(bytes, i * 2) % chars.length;
    result.push(chars[index]);
  }

  // Deterministic Fisher-Yates shuffle using bytes 32..61
  let offset = 32;
  for (let i = result.length - 1; i > 0; i--) {
    const j = readUint16BE(bytes, offset) % (i + 1);
    offset += 2;
    const temp = result[i];
    result[i] = result[j];
    result[j] = temp;
  }

  return result.join('');
}
