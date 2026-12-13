import { createHash, pbkdf2, randomInt } from 'node:crypto';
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

export function sha256Hex(message: string): string {
  return createHash('sha256').update(message, 'utf8').digest('hex');
}

export function deriveV2Bytes(
  platformInput: string,
  personalSalt: string
): Promise<Uint8Array> {
  return new Promise((resolve, reject) => {
    pbkdf2(
      Buffer.from(personalSalt, 'utf8'),
      Buffer.from(buildV2Salt(platformInput), 'utf8'),
      V2_PBKDF2_ITERATIONS,
      V2_DERIVED_BYTES,
      'sha512',
      (err, derivedKey) => {
        if (err) {
          reject(err);
          return;
        }
        resolve(new Uint8Array(derivedKey.buffer, derivedKey.byteOffset, derivedKey.byteLength));
      }
    );
  });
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
    password: hashToPasswordV1(sha256Hex(input), version),
    mode: 'v1',
    version,
  };
}

export function generateRandomPassword(
  length = 12,
  version: CharSetVersion = 'old'
): string {
  const chars = getChars(version);
  let out = '';
  for (let i = 0; i < length; i++) {
    out += chars[randomInt(0, chars.length)];
  }
  return out;
}
