import express from 'express';
import { createServer as createViteServer } from 'vite';
import path from 'path';
import fs from 'fs';

// 在 ES 模块中获取 __dirname
const __dirname = path.dirname(new URL(import.meta.url).pathname);

async function createServer() {
  const app = express();

  // 创建 Vite 开发服务器
  const vite = await createViteServer({
    server: {
      middlewareMode: true
    }
  });

  // 应用 Vite 中间件
  app.use(vite.middlewares);

  // 处理 SPA 路由
  app.use(async (req, res, next) => {
    try {
      // 对于所有非 API 和非静态资源请求，返回 index.html
      if (!req.url.startsWith('/api/') && !req.url.startsWith('/auth/') && !/\.(js|css|png|jpg|jpeg|gif|svg|woff|woff2|ttf|eot|ico)$/.test(req.url) && !req.url.startsWith('/@vite/') && !req.url.startsWith('/src/') && !req.url.startsWith('/node_modules/')) {
        const indexHtml = path.resolve(__dirname, 'index.html');
        let template = await vite.transformIndexHtml(req.url, await fs.promises.readFile(indexHtml, 'utf-8'));
        res.status(200).set('Content-Type', 'text/html').end(template);
      } else {
        // 其他请求由 Vite 处理
        next();
      }
    } catch (e) {
      vite.ssrFixStacktrace(e);
      console.error(e);
      res.status(500).end(e.message);
    }
  });

  app.listen(3000, () => {
    console.log('Server listening on http://localhost:3000');
  });
}

createServer();
