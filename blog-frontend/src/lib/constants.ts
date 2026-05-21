// src/lib/constants.ts
// 全局常量：每日一句、弹幕预设、分类枚举、封面 SVG、卡片图标映射

export type DanmakuMessage = { text: string; color: string };
export type CategoryItem  = { key: string; icon: string; label: string };

// ── 分类枚举 ──────────────────────────────────────────────
export const PRESET_CATEGORIES: CategoryItem[] = [
  { key: 'all',    icon: '✦',  label: '全部'  },
  { key: 'life',   icon: '✨', label: '生活'  },
  { key: 'tech',   icon: '💻', label: '技术'  },
  { key: 'anime',  icon: '🌸', label: '动漫'  },
  { key: 'travel', icon: '✈️', label: '旅行'  },
  { key: 'thought',icon: '💭', label: '随想'  },
  { key: 'draw',   icon: '🎨', label: '绘画'  },
];

// ── 每日一句 ──────────────────────────────────────────────
export const DAILY_QUOTES = [
  { text: '「每一次写代码，都是一次创造世界的尝试。」', author: '星光' },
  { text: '在二次元的世界里，找到属于自己的一片天空。',   author: '夢見' },
  { text: '生活不止眼前的代码，还有诗和远方的动漫。',     author: '藍羽' },
  { text: '星光不问赶路人，时光不负有心人。',             author: '千夜' },
  { text: '愿你的代码永远没有 bug，动画永远不断更。',     author: '慧音' },
];

// ── 弹幕预设消息 ──────────────────────────────────────────
export const PRESET_DANMAKU: DanmakuMessage[] = [
  { text: '✨ 好きなものに嘘をつくな！', color: '#ff2d95' },
  { text: '🌸 樱花好美~',                  color: '#00d4ff' },
  { text: '💻 代码即艺术！',               color: '#00ffd1' },
  { text: '🏆 肝帝の更新を期待！',          color: '#ffe156' },
  { text: '🐱 猫耳赛高！',                  color: '#b44dff' },
  { text: '🔥 绝赞更新中！',                color: '#ff2d95' },
  { text: '📖 学到很多！',                  color: '#00d4ff' },
  { text: '⭐ 五星好评！',                  color: '#39ff14' },
  { text: '🎮 二次元最高！',                color: '#ff6b9d' },
  { text: '☕ 手帳+咖啡=完美',              color: '#c084fc' },
];

// ── 文章卡片封面 SVG（每分类一个，纯数据，供页面 inline script & 组件渲染用）
// 原始来源：index.html § article-card / index.astro 内联 getAnimeCoverSVG
export const COVER_SVGS: Record<string, string> = {
  tech:   `<svg class="card-bg-svg" viewBox="0 0 200 200" style="position:absolute;inset:0;width:100%;height:100%;pointer-events:none;z-index:0"><defs><linearGradient id="tg" x1="0" y1="0" x2="1" y2="1"><stop offset="0%" stop-color="#00d4ff" stop-opacity="0.3"/><stop offset="100%" stop-color="#8b5cf6" stop-opacity="0.15"/></linearGradient></defs><rect width="200" height="200" fill="url(#tg)"/><g stroke="#00ffd1" stroke-width="1.5" fill="none" opacity="0.3"><path d="M20 40 L50 40 L60 70 L90 30 L120 60 L150 20"/><path d="M30 120 L70 100 L85 140 L110 90 L140 130 L170 100"/></g><g fill="#00d4ff" opacity="0.5"><circle cx="50" cy="40" r="4"/><circle cx="120" cy="60" r="5"/><circle cx="70" cy="100" r="3"/><circle cx="140" cy="100" r="4"/><circle cx="90" cy="140" r="3"/><circle cx="160" cy="130" r="5"/></g><circle cx="100" cy="100" r="25" fill="none" stroke="#b44dff" stroke-width="1" opacity="0.3"/><circle cx="100" cy="100" r="6" fill="#00d4ff" opacity="0.4"/></svg>`,
  anime:  `<svg class="card-bg-svg" viewBox="0 0 200 200" style="position:absolute;inset:0;width:100%;height:100%;pointer-events:none;z-index:0"><defs><linearGradient id="ag" x1="0" y1="1" x2="1" y2="0"><stop offset="0%" stop-color="#8b5cf6" stop-opacity="0.25"/><stop offset="100%" stop-color="#ff2d95" stop-opacity="0.2"/></linearGradient></defs><rect width="200" height="200" fill="url(#ag)"/><g fill="#ffb7c5" opacity="0.4"><ellipse cx="40" cy="30" rx="8" ry="5" transform="rotate(-20 40 30)"/><ellipse cx="80" cy="15" rx="6" ry="4" transform="rotate(15 80 15)"/><ellipse cx="150" cy="40" rx="7" ry="4.5" transform="rotate(-10 150 40)"/></g><path d="M20 180 Q50 100 100 80 Q150 55 180 120" stroke="#c8956c" stroke-width="2" fill="none" opacity="0.35"/><g opacity="0.12"><circle cx="100" cy="60" r="12" fill="#f0e6ff"/><ellipse cx="100" cy="95" rx="14" ry="16" fill="#f0e6ff"/></g></svg>`,
  life:   `<svg class="card-bg-svg" viewBox="0 0 200 200" style="position:absolute;inset:0;width:100%;height:100%;pointer-events:none;z-index:0"><defs><linearGradient id="lg" x1="0" y1="0" x2="1" y2="1"><stop offset="0%" stop-color="#ff6b9d" stop-opacity="0.2"/><stop offset="100%" stop-color="#39ff14" stop-opacity="0.15"/></linearGradient></defs><rect width="200" height="200" fill="url(#lg)"/><g opacity="0.35"><rect x="75" y="60" width="50" height="55" rx="5" fill="none" stroke="#ffe156" stroke-width="2"/><path d="M125 75 Q140 75 140 90" stroke="#ffe156" stroke-width="2" fill="none"/></g><g fill="#ffb7c5" opacity="0.3"><circle cx="165" cy="50" r="6"/><circle cx="175" cy="55" r="5"/><circle cx="160" cy="60" r="5"/><circle cx="165" cy="55" r="2.5" fill="#ff2d95"/></g></svg>`,
  travel: `<svg class="card-bg-svg" viewBox="0 0 200 200" style="position:absolute;inset:0;width:100%;height:100%;pointer-events:none;z-index:0"><defs><linearGradient id="tr" x1="0" y1="1" x2="1" y2="0"><stop offset="0%" stop-color="#fbbf24" stop-opacity="0.2"/><stop offset="100%" stop-color="#fb923c" stop-opacity="0.15"/></linearGradient></defs><rect width="200" height="200" fill="url(#tr)"/><polygon points="100,40 70,120 85,120 60,185 140,185 115,120 130,120" fill="none" stroke="#fbbf24" stroke-width="1.5" opacity="0.4"/><circle cx="170" cy="50" r="20" fill="#ff8a3d" opacity="0.3"/><g opacity="0.25"><ellipse cx="130" cy="80" rx="18" ry="22" fill="#ff6b9d" stroke="#ff2d95" stroke-width="1"/></g></svg>`,
  thought:`<svg class="card-bg-svg" viewBox="0 0 200 200" style="position:absolute;inset:0;width:100%;height:100%;pointer-events:none;z-index:0"><defs><linearGradient id="th" x1="0" y1="0" x2="1" y2="1"><stop offset="0%" stop-color="#60a5fa" stop-opacity="0.2"/><stop offset="100%" stop-color="#3b82f6" stop-opacity="0.15"/></linearGradient></defs><rect width="200" height="200" fill="url(#th)"/><ellipse cx="100" cy="80" rx="55" ry="38" fill="none" stroke="#00d4ff" stroke-width="1.5" opacity="0.3"/><g opacity="0.2"><circle cx="30" cy="50" r="1.5"/><circle cx="175" cy="100" r="2"/><circle cx="50" cy="170" r="1"><animate attributeName="opacity" values="0.25;1;0.25" dur="3s" repeatCount="indefinite"/></circle></g></svg>`,
  draw:   `<svg class="card-bg-svg" viewBox="0 0 200 200" style="position:absolute;inset:0;width:100%;height:100%;pointer-events:none;z-index:0"><defs><linearGradient id="dg" x1="0" y1="0" x2="1" y2="1"><stop offset="0%" stop-color="#39ff14" stop-opacity="0.2"/><stop offset="100%" stop-color="#fb923c" stop-opacity="0.12"/></linearGradient></defs><rect width="200" height="200" fill="url(#dg)"/><g transform="translate(30,60) rotate(-30)" opacity="0.35"><path d="M0 0 L80 0" stroke="#ffe156" stroke-width="4" stroke-linecap="round"/><rect x="-5" y="-3" width="15" height="6" rx="2" fill="#fb923c"/></g><g fill="#ffe156" opacity="0.25"><polygon points="170,150 173,158 182,158 175,163 177,171 170,166 163,171 165,163 158,158 167,158"/></g></svg>`,
};

// ── 文章卡片图标映射（用 emoji 替代封面图，零加载时间）───
export const ILLUST_MAP: Record<string, string> = {
  tech:    '💻',
  anime:   '🌸',
  life:    '✨',
  travel:  '✈️',
  thought: '💭',
  draw:    '🎨',
};
