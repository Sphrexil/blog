// src/lib/index-data.ts
// index.html § data layer — 所有原本硬编码在 index.html <script> 里的纯数据
// 拆分自 hoshizora-arch-doc §6: CoreData.ts

// 文章数据（原 index.html 内联 articles 数组）
export const ARTICLES = [
  {
    id: 1,
    title: "「用 Vue 3 + Canvas 编织一片会呼吸的星空」",
    category: "tech", tag: "💻 技术", tagClass: "tag-tech",
    cover: "linear-gradient(135deg,#0a0e27,#1a1a4e,#2d1b69)",
    date: "2026.05.10", readTime: "約8分鐘",
    likes: 256, comments: 42, views: 1280,
    excerpt: "推し活の精神で作った交互式星空Canvas！鼠标で星を掴んで、银河を描ける魔法のアプリ✨",
    author: "星梦旅人",
  },
  {
    id: 2,
    title: "「秋叶原聖地巡礼——48時間で巡るアニメの殿堂」",
    category: "anime", tag: "🌸 动漫", tagClass: "tag-anime",
    cover: "linear-gradient(135deg,#2d1b4e,#6b21a8,#ec4899)",
    date: "2026.05.05", readTime: "約5分鐘",
    likes: 189, comments: 33, views: 940,
    excerpt: "推し活の聖地・秋葉原へ！メイド喫茶からフィギュア専門店まで、二日間のオタク巡礼記録✨",
    author: "星梦旅人",
  },
  {
    id: 3,
    title: "「カフェと猫と手帳の、完璧な週末の過ごし方」",
    category: "life", tag: "✨ 生活", tagClass: "tag-life",
    cover: "linear-gradient(135deg,#ffecd2,#fcb69f,#ff9a9e)",
    date: "2026.05.02", readTime: "約3分鐘",
    likes: 342, comments: 56, views: 1520,
    excerpt: "お気に入りのカフェで、手帳を広げて、猫と一緒にのんびり過ごす——最高の癒し♡",
    author: "星梦旅人",
  },
  {
    id: 4,
    title: "「卒業——さよならの、その先へ」",
    category: "thought", tag: "💭 随想", tagClass: "tag-thought",
    cover: "linear-gradient(135deg,#1e3a5f,#3b82f6,#8b5cf6)",
    date: "2026.04.28", readTime: "約6分鐘",
    likes: 520, comments: 89, views: 2340,
    excerpt: "四年間の思い出が、卒業式の鐘の音と一緒に胸に刻まれる——青春の最後のページに寄せて。",
    author: "星梦旅人",
  },
  {
    id: 5,
    title: "「ゼロから始める30日絵描きチャレンジ——毎日一絵✏️」",
    category: "draw", tag: "🎨 绘画", tagClass: "tag-draw",
    cover: "linear-gradient(135deg,#fce7f3,#fbcfe8,#c084fc)",
    date: "2026.04.20", readTime: "約4分鐘",
    likes: 413, comments: 67, views: 1870,
    excerpt: "全くの未経験から、30日間毎日描き続けて——描けない私が描けるようになるまでの物語♪",
    author: "星梦旅人",
  },
  {
    id: 6,
    title: "「GitHubで見つけた、開発者魂が震える10のオープンソースプロジェクト」",
    category: "tech", tag: "💻 技术", tagClass: "tag-tech",
    cover: "linear-gradient(135deg,#0f172a,#1e293b,#334155)",
    date: "2026.04.15", readTime: "約10分鐘",
    likes: 312, comments: 28, views: 2100,
    excerpt: "スターする価値がある！フロントエンドから開発ツールまで、コレを知らなきゃ損です⭐",
    author: "星梦旅人",
  },
  {
    id: 7,
    title: "「京都・奈良・大阪——関西桜花紀行、七日間の物語」",
    category: "travel", tag: "✈️ 旅行", tagClass: "tag-travel",
    cover: "linear-gradient(135deg,#fef3c7,#fde68a,#fbbf24)",
    date: "2026.04.10", readTime: "約7分鐘",
    likes: 278, comments: 45, views: 1680,
    excerpt: "桜吹雪の中を歩く——日本の美しさを体いっぱい感じた、七日間の記録🌸",
    author: "星梦旅人",
  },
];

// 预设评论数据（含头像渐变，供 Card 默认场景用）
export const PRESET_COMMENTS = [
  { id: 1, author: "小梦酱", avatar: "#ff6b9d", bg: "linear-gradient(135deg,#ff6b9d,#ff00ff)", time: "2026.05.14", text: "すごーい！Canvas星空めちゃくちゃ綺麗✨やりたいです！(>ω<)", likes: 8 },
  { id: 2, author: "樱花少年", avatar: "#60a5fa", bg: "linear-gradient(135deg,#60a5fa,#8b5cf6)", time: "2026.05.13", text: "技術解説がめちゃくちゃ分かりやすい！いつも参考にしてます👍", likes: 14 },
  { id: 3, author: "喵星人",   avatar: "#39ff14", bg: "linear-gradient(135deg,#39ff14,#00ffd1)", time: "2026.05.12", text: "ミカンとの生活エピソード最高😭うちの猫も同じ…(>ω<)", likes: 23 },
  { id: 4, author: "代码小王子", avatar: "#ffe156", bg: "linear-gradient(135deg,#ffe156,#f59e0b)", time: "2026.05.11", text: "GitHub まとめめっちゃ参考になる！！全部 Star した✨", likes: 19 },
  { id: 5, author: "旅行者A",  avatar: "#c084fc", bg: "linear-gradient(135deg,#c084fc,#7c3aed)", time: "2026.05.10", text: "関西旅行めっちゃ楽しみ！攻略参考にさせてもらいます🗾", likes: 31 },
  { id: 6, author: "小画家琳", avatar: "#fb923c", bg: "linear-gradient(135deg,#fb923c,#f97316)", time: "2026.05.09", text: "絵描き30日チャレンジすごい…！Day1とDay30の差に号泣😭", likes: 42 },
];

// 弹幕预设消息
export const DANMAKU_PRESET = [
  { text: "✨ 好きなものに嘘をつくな！", color: "#ff2d95" },
  { text: "🌸 樱花好美~",                  color: "#00d4ff" },
  { text: "💻 代码即艺术！",               color: "#00ffd1" },
  { text: "🏆 肝帝の更新を期待！",          color: "#ffe156" },
  { text: "🐱 猫耳赛高！",                  color: "#b44dff" },
  { text: "🔥 绝赞更新中！",                color: "#ff2d95" },
  { text: "📖 学到很多！",                  color: "#00d4ff" },
  { text: "⭐ 五星好评！",                  color: "#39ff14" },
  { text: "🎮 二次元最高！",                color: "#ff6b9d" },
  { text: "☕ 手帳+咖啡=完美",              color: "#c084fc" },
];

// 每篇对应的 coverGradient（取 article.cover）
export const ARTICLE_COVER = Object.fromEntries(
  ARTICLES.map(function (a: any) { return [a.id, a.cover]; })
) as Record<number, string>;

// ── 共享 fallback 数据 ──────────────────────────────────────────
// 评论组件（CommentSection.vue / CommentSection.astro）初始展示用
// 字段：{ id, author, text, time, likes } — 与后端 nickname/content 字段
// 的映射在组件 fetch 层做，mock 阶段保持一致
export const INITIAL_COMMENTS = [
  { id: 1, author: '小梦酱',   text: '✨ awesome!',          time: '2026.05.14', likes: 8  },
  { id: 2, author: '代码小王子', text: 'mark 一下~',          time: '2026.05.13', likes: 14 },
  { id: 3, author: '喵星人',   text: '最高です！毎回更新を楽しみにしています', time: '2026.05.12', likes: 23 },
];
