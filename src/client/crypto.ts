import {
  buildV2Salt,
  bytesToPasswordV2,
  CharSetVersion,
  EncryptOptions,
  EncryptResult,
  getChars,
  hashToPasswordV1,
  normalizePersonalSalt,
  V2_DERIVED_BYTES,
  V2_PBKDF2_ITERATIONS,
} from '../shared/crypto-core';

const encoder = new TextEncoder();

export async function sha256Hex(message: string): Promise<string> {
  const buffer = await crypto.subtle.digest('SHA-256', encoder.encode(message));
  return Array.from(new Uint8Array(buffer))
    .map((b) => b.toString(16).padStart(2, '0'))
    .join('');
}

export async function deriveV2Bytes(
  platformInput: string,
  personalSalt: string
): Promise<Uint8Array> {
  const keyMaterial = await crypto.subtle.importKey(
    'raw',
    encoder.encode(personalSalt),
    { name: 'PBKDF2' },
    false,
    ['deriveBits']
  );

  const derivedBits = await crypto.subtle.deriveBits(
    {
      name: 'PBKDF2',
      hash: 'SHA-512',
      salt: encoder.encode(buildV2Salt(platformInput)),
      iterations: V2_PBKDF2_ITERATIONS,
    },
    keyMaterial,
    V2_DERIVED_BYTES * 8
  );

  return new Uint8Array(derivedBits);
}

export async function encryptPassword(
  input: string,
  options: EncryptOptions = {}
): Promise<EncryptResult> {
  const version: CharSetVersion = options.version === 'new' ? 'new' : 'old';
  const normalizedSalt = normalizePersonalSalt(options.personalSalt);

  if (normalizedSalt.length > 0) {
    const derived = await deriveV2Bytes(input, normalizedSalt);
    return {
      password: bytesToPasswordV2(derived, version),
      mode: 'v2',
      version,
    };
  }

  return {
    password: hashToPasswordV1(await sha256Hex(input), version),
    mode: 'v1',
    version,
  };
}

/**
 * Cryptographically secure random password generator using rejection sampling.
 */
export function generateRandomPassword(
  length = 12,
  version: CharSetVersion = 'old'
): string {
  const chars = getChars(version);
  const maxValid = Math.floor(256 / chars.length) * chars.length;
  const result: string[] = [];
  const buffer = new Uint8Array(Math.max(length * 2, 16));

  while (result.length < length) {
    crypto.getRandomValues(buffer);
    for (let i = 0; i < buffer.length && result.length < length; i++) {
      const value = buffer[i];
      if (value < maxValid) {
        result.push(chars[value % chars.length]);
      }
    }
  }

  return result.join('');
}
