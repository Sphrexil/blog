const { readFileSync, writeFileSync } = require('fs')
const p = require('path')
const f = p.join('D:', 'ai', 'Rainy_blog', 'blog-backend', 'tests', 'handler', 'admin_test.go')
const buf = readFileSync(f)                  // raw bytes
const content = buf.toString('utf8')

// 找 TestCategoryCreate 附近的 body 行
const lines = content.split('\n')
const target = lines.filter(l => l.includes('name') && l.includes('slug') && l.includes('new-cat'))
console.log('Lines with name+slug+new-cat:')
target.forEach(l => console.log(' ', JSON.stringify(l)))

// 直接替换——因为 Node 把 UTF-8 解码为字符串，正常
const patched = content.replace(
  /"name":"[^"]*","slug":"new-cat"/,
  '"name":"\u65b0\u5206\u7c7b","slug":"new-cat"'
)
if (patched !== content) {
  writeFileSync(f, patched)
  console.log('Patched! Unicode escapes:\\u65b0\\u5206\\u7c7b = 新分类')
} else {
  console.log('Pattern not matched — try raw bytes')
  // hex dump around 新分类
  const idx = buf.indexOf(Buffer.from('\xe6\x96\xb0\xe5\x88\x86\xe7\xb1\xbb', 'utf8'))
  if (idx >= 0) {
    const slice10 = buf.slice(idx, idx + 30)
    console.log('Found 新分类 at byte', idx, 'raw hex:', slice10.toString('hex'))
  } else {
    console.log('新分类 UTF-8 bytes not found in file')
  }
}
