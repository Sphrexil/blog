// fetch 封装：统一处理 API_BASE_URL 前缀，抛出非 200
import type { DanmakuMessage } from './constants.ts';

const BASE = '/api/v1';

export async function apiGet<T>(path: string): Promise<T> {
  const res = await fetch(`${BASE}${path}`);
  if (!res.ok) throw new Error(`HTTP ${res.status}`);
  return res.json();
}

export async function apiPost<T>(path: string, body?: unknown): Promise<T> {
  const res = await fetch(`${BASE}${path}`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: body ? JSON.stringify(body) : undefined,
  });
  if (!res.ok) throw new Error(`HTTP ${res.status}`);
  return res.json();
}

// ── 弹幕（供 Danmaku.vue / KanbanNya.vue 实时拉取）───
// 后端 contract: GET /api/v1/articles/:id/comments?limit=N
// 返回 { code, data: { list: DanmakuMessage[] } }
export async function fetchDanmaku(
  articleId: number, limit = 5
): Promise<DanmakuMessage[]> {
  const res = await fetch(`${BASE}/articles/${articleId}/comments?limit=${limit}`);
  if (!res.ok) throw new Error(`HTTP ${res.status}`);
  const data = await res.json<{ code: number; data: { list: DanmakuMessage[] } }>();
  if (data.code !== 200) throw new Error(`code ${data.code}`);
  return data.data.list;
}
