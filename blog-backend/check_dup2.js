// patch-admin-test.js — 修复 admin_test.go 里中文字节损坏的问题
// 在 PowerShell 显示里看到的 "新分�?" 是 UTF-8 字节被误读的痕迹
// Node 会以 UTF-8 数据类型对齐所以可以直接替换

const { readFileSync, writeFileSync } = require('fs')
const p = require('path')
const f = p.join('D:', 'ai', 'Rainy_blog', 'blog-backend', 'tests', 'handler', 'admin_test.go')
const content = readFileSync(f, 'utf8')

// 第 187 行 TestCategoryCreate 的名义 body:
//  {"name":"新分类","slug":"new-cat","color":"#ff0000"}
// 当前内容里的坏串
const old  = `{"name":"新分类","slug":"new-cat","color":"#ff0000"}`
const good = `{"name":"新分类","slug":"new-cat","color":"#ff0000"}`

if (content.includes(old)) {
  const fixed = content.replace(old, good)
  console.log('Patched category-create body')
  writeFileSync(f, fixed)
} else {
  // 以 Buffer 方式找坏字节
  const buf = readFileSync(f)
  // E6 96 B0 = 新  E5 88 86 = 分  E7 B1 BB = 类
  // 如果 UTF-8 是对的，Node 里直接 readFileSync 读到 old 应该是正常中文字符
  // 如果因为某些原因写文件时丢了最后一字节，Node 里义更低 uint8 编码补齐
  const b0 = Buffer.from(old).toString('utf8')
  const b1 = Buffer.from(good).toString('utf8')
  console.log('bytes old =', buf.indexOf(Buffer.from(old)))
  console.log('bytes good=', buf.indexOf(Buffer.from(good)))
  console.log('content has old?', content.includes(old))
  console.log('UTF-8 索引 老=', JSON.stringify(old).length, ' 新=', JSON.stringify(good).length)
  // Final: if no patch needed, exit
  console.log('No patch applied (content already ok or pattern changed)')
}
