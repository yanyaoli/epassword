import test from 'node:test';
import assert from 'node:assert/strict';
import { createHash } from 'node:crypto';
import {
  encryptPassword as serverEncrypt,
  generateRandomPassword as serverRandom,
} from '../server/crypto';
import {
  encryptPassword as clientEncrypt,
  generateRandomPassword as clientRandom,
} from '../client/crypto';
import { NEW_CHARS, OLD_CHARS } from './crypto-core';

// Exact legacy v1 algorithm snapshot to guarantee 100% backward compatibility
function legacyV1(input: string, version: 'old' | 'new' = 'old'): string {
  const chars = version === 'new' ? NEW_CHARS : OLD_CHARS;
  const hash = createHash('sha256').update(input, 'utf8').digest('hex');
  let password = '';
  password += chars[parseInt(hash.substr(0, 2), 16) % 26];
  password += chars[26 + (parseInt(hash.substr(2, 2), 16) % 26)];
  password += chars[52 + (parseInt(hash.substr(4, 2), 16) % 10)];
  if (version === 'new') {
    password += chars[62];
  } else {
    password += chars[62 + (parseInt(hash.substr(6, 2), 16) % 14)];
  }
  for (let i = 4; i < 16; i++) {
    password += chars[parseInt(hash.substr(i * 2, 2), 16) % chars.length];
  }
  return password;
}

test('v1 without personal salt matches legacy output 100% on both server and client', async () => {
  const samples = ['123', 'hello', 'github', '微信', 'alipay-prod'];
  for (const input of samples) {
    for (const version of ['old', 'new'] as const) {
      const expected = legacyV1(input, version);
      const srv = await serverEncrypt(input, { version });
      const cli = await clientEncrypt(input, { version });

      assert.equal(srv.mode, 'v1');
      assert.equal(cli.mode, 'v1');
      assert.equal(srv.password, expected);
      assert.equal(cli.password, expected);
    }
  }
});

test('v2 with personal salt is deterministic and identical between server and client', async () => {
  const salt = 'my-secret-pepper-phrase';
  const srv1 = await serverEncrypt('github', { personalSalt: salt });
  const srv2 = await serverEncrypt('github', { personalSalt: salt });
  const cli = await clientEncrypt('github', { personalSalt: salt });

  assert.equal(srv1.mode, 'v2');
  assert.equal(cli.mode, 'v2');
  assert.equal(srv1.password.length, 16);
  assert.equal(srv1.password, srv2.password);
  assert.equal(srv1.password, cli.password);

  // Must contain uppercase, lowercase, digit, and symbol
  assert.match(srv1.password, /[A-Z]/);
  assert.match(srv1.password, /[a-z]/);
  assert.match(srv1.password, /[0-9]/);
  assert.match(srv1.password, /[!@#$%^&*()_+\-=]/);

  // Different from v1
  const v1 = await serverEncrypt('github');
  assert.notEqual(srv1.password, v1.password);

  // Different salt or different platform yields different password
  const otherSalt = await serverEncrypt('github', { personalSalt: 'another-salt' });
  const otherPlatform = await serverEncrypt('gitlab', { personalSalt: salt });
  assert.notEqual(srv1.password, otherSalt.password);
  assert.notEqual(srv1.password, otherPlatform.password);
});

test('v2 with version=new only uses alphanumeric and underscore', async () => {
  const res = await serverEncrypt('github', {
    version: 'new',
    personalSalt: 'my-secret',
  });
  const cli = await clientEncrypt('github', {
    version: 'new',
    personalSalt: 'my-secret',
  });
  assert.equal(res.password, cli.password);
  assert.equal(res.password.length, 16);
  assert.match(res.password, /^[A-Za-z0-9_]{16}$/);
  assert.ok(res.password.includes('_'));
});

test('CSPRNG random password generators produce valid lengths and characters', () => {
  const sOld = serverRandom(16, 'old');
  const sNew = serverRandom(12, 'new');
  const cOld = clientRandom(16, 'old');
  const cNew = clientRandom(12, 'new');

  assert.equal(sOld.length, 16);
  assert.equal(sNew.length, 12);
  assert.equal(cOld.length, 16);
  assert.equal(cNew.length, 12);

  for (const ch of sOld + cOld) {
    assert.ok(OLD_CHARS.includes(ch));
  }
  for (const ch of sNew + cNew) {
    assert.ok(NEW_CHARS.includes(ch));
  }
});
