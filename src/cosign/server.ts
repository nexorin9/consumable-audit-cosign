/**
 * Web 服务主入口
 * 整合静态文件服务与 API 路由
 */

import express from 'express';
import cors from 'cors';
import path from 'path';
import fs from 'fs';
import { router as cosignRouter } from './api';

const app = express();
const PORT = parseInt(process.env.PORT || '8080', 10);

// CORS 配置
app.use(cors());

// JSON body parser
app.use(express.json());

// 动态计算项目根目录（向上找到包含 src/ 和 dist/ 的目录）
function findProjectRoot(startDir: string): string {
  let current = startDir;
  for (let i = 0; i < 10; i++) {
    const srcPath = path.join(current, 'src');
    const distPath = path.join(current, 'dist');
    if (fs.existsSync(srcPath) && fs.existsSync(distPath)) {
      return current;
    }
    const parent = path.dirname(current);
    if (parent === current) break;
    current = parent;
  }
  return startDir;
}

const projectRoot = findProjectRoot(__dirname);

// 静态文件服务（HTML pages）- 源文件在 src/cosign/pages
const pagesPath = path.join(projectRoot, 'src', 'cosign', 'pages');
app.use(express.static(pagesPath));

// 静态文件服务（Go 输出目录）- output/ 在项目根目录
app.use('/output', express.static(path.join(projectRoot, 'output')));

// API 路由
app.use('/cosign', cosignRouter);

// 健康检查
app.get('/health', (_req, res) => {
  res.json({ status: 'ok', timestamp: Date.now() });
});

// 捕获所有路径，返回 index.html（SPA fallback）
app.get('*', (_req, res) => {
  res.sendFile(path.join(pagesPath, 'index.html'));
});

// 优雅关闭
function gracefulShutdown(signal: string) {
  console.log(`\n[${signal}] Received shutdown signal, closing server...`);
  process.exit(0);
}

process.on('SIGTERM', () => gracefulShutdown('SIGTERM'));
process.on('SIGINT', () => gracefulShutdown('SIGINT'));

// 启动服务
const server = app.listen(PORT, () => {
  console.log(`[Consumable Audit Cosign Server]`);
  console.log(`  Local:   http://127.0.0.1:${PORT}`);
  console.log(`  API:     http://127.0.0.1:${PORT}/cosign`);
  console.log(`  Pages:   http://127.0.0.1:${PORT}/index.html`);
  console.log(`  Press Ctrl+C to stop`);
});

export { app, server };