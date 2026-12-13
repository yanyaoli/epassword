import fs from 'node:fs';
import path from 'node:path';
import express, { Request, Response } from 'express';
import { CharSetVersion } from '../shared/crypto-core';
import { encryptPassword, generateRandomPassword } from './crypto';

function resolveRootDir(): string {
  const candidates = [
    path.resolve(__dirname, '../..'),
    path.resolve(__dirname, '..'),
    process.cwd(),
  ];
  for (const dir of candidates) {
    if (fs.existsSync(path.join(dir, 'index.html'))) {
      return dir;
    }
  }
  return process.cwd();
}

const ROOT_DIR = resolveRootDir();
const STATIC_DIR = path.join(ROOT_DIR, 'static');
const CLIENT_DIST_DIR = path.join(ROOT_DIR, 'dist', 'client');
const INDEX_HTML_PATH = path.join(ROOT_DIR, 'index.html');

const app = express();

// 静态资源：优先提供编译后的前端脚本 dist/client，再提供 static/
app.use('/static', express.static(CLIENT_DIST_DIR));
app.use('/static', express.static(STATIC_DIR));
app.use(express.json());

function parseVersion(raw: unknown): CharSetVersion {
  return raw === 'new' ? 'new' : 'old';
}

function getHeaderSalt(req: Request): string | undefined {
  const header = req.header('x-epassword-salt');
  return typeof header === 'string' && header.trim().length > 0 ? header : undefined;
}

// POST /api/encrypt - 推荐使用（避免敏感口令或暗盐进入 URL 日志）
app.post('/api/encrypt', async (req: Request, res: Response) => {
  try {
    const body = (req.body ?? {}) as {
      input?: unknown;
      version?: unknown;
      salt?: unknown;
    };

    if (typeof body.input !== 'string' || body.input.trim().length === 0) {
      res.status(400).json({ error: 'input is required' });
      return;
    }

    const version = parseVersion(body.version);
    const personalSalt =
      typeof body.salt === 'string' ? body.salt : getHeaderSalt(req);
    const result = await encryptPassword(body.input.trim(), {
      version,
      personalSalt,
    });

    res.json(result);
  } catch (error) {
    console.error('Encryption error:', error);
    res.status(500).json({ error: 'Error encrypting input' });
  }
});

// GET /api/random - 返回随机密码字符串（使用 CSPRNG）
app.get('/api/random', async (req: Request, res: Response) => {
  try {
    const version = parseVersion(req.query.version);
    const randomPassword = generateRandomPassword(12, version);
    const { password } = await encryptPassword(randomPassword, {
      version,
      personalSalt: getHeaderSalt(req),
    });

    res.type('text/plain').send(password);
  } catch (error) {
    console.error('Random generation error:', error);
    res.status(500).type('text/plain').send('Error generating password');
  }
});

// 明确处理根目录下的静态文件
app.get('/index.html', (_req: Request, res: Response) => {
  res.sendFile(INDEX_HTML_PATH);
});

app.get('/favicon.ico', (_req: Request, res: Response) => {
  res.status(404).send('Not Found');
});

app.get('/robots.txt', (_req: Request, res: Response) => {
  res.status(404).send('Not Found');
});

// GET /api/:input - 兼容原有纯文本接口（可通过 X-Epassword-Salt 头启用 v2）
app.get('/api/:input', async (req: Request, res: Response) => {
  try {
    const input = decodeURIComponent(req.params.input);
    const version = parseVersion(req.query.version);

    if (input === 'info') {
      res.json({
        name: 'E-PASSWORD API',
        version: '2.0.0',
        modes: {
          v1: 'SHA-256 (default when no personal salt is set)',
          v2: 'PBKDF2-HMAC-SHA512 (enabled automatically when personal salt is provided)',
        },
        endpoints: {
          'POST /api/encrypt': 'Encrypt text with optional personal salt in JSON body',
          'GET /api/random': 'Generate random encrypted password',
          'GET /api/{text}': 'Encrypt specific text (optional X-Epassword-Salt header)',
          'GET /': 'Web interface',
          'GET /{text}': 'Web interface with text routing',
        },
        examples: {
          random: `${req.protocol}://${req.get('host')}/api/random`,
          encrypt: `${req.protocol}://${req.get('host')}/api/hello`,
        },
      });
      return;
    }

    const { password } = await encryptPassword(input, {
      version,
      personalSalt: getHeaderSalt(req),
    });

    res.type('text/plain').send(password);
  } catch (error) {
    console.error('Encryption error:', error);
    res.status(500).type('text/plain').send('Error encrypting input');
  }
});

// 前端页面路由
app.get('/', (_req: Request, res: Response) => {
  res.sendFile(INDEX_HTML_PATH);
});

app.get('/:path', (req: Request, res: Response) => {
  const requestPath = req.params.path;

  if (requestPath.startsWith('api')) {
    res.status(404).send('API endpoint not found');
    return;
  }

  if (
    requestPath.includes('.') ||
    requestPath === 'favicon.ico' ||
    requestPath === 'robots.txt' ||
    requestPath === 'static'
  ) {
    res.status(404).send('Not Found');
    return;
  }

  res.sendFile(INDEX_HTML_PATH);
});

const PORT = Number(process.env.PORT) || 3000;
if (require.main === module) {
  app.listen(PORT, () => {
    console.log(`E-PASSWORD Server running on http://localhost:${PORT}`);
  });
}

export default app;
module.exports = app;
