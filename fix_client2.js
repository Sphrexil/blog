const { readFileSync, writeFileSync } = require('fs')
const p = 'D:/ai/Rainy_blog/blog-frontend-admin/src/api/client.test.ts'
const content = readFileSync(p, 'utf8')
// Find all line numbers with triple-close-paren before .toBe(true)
const re = /\)\)\)\.toBe\(true\)/g
let m
let pos = 0
const occurrences = []
while ((m = re.exec(content)) !== null) {
  occurrences.push({ index: m.index, before: content.substring(0, m.index), text: m[0] })
}
console.log('Found', occurrences.length, 'triple-paren occurrences at indices:', occurrences.map(o => o.index))

if (occurrences.length > 0) {
  console.log('BEFORE fix:')
  console.log(content.substring(occurrences[0].index - 20, occurrences[0].index + 25))
  const fixed = content.replace(/\)\)\)\.toBe\(true\)/g, ')).toBe(true)')
  console.log('AFTER fix:')
  console.log(fixed.substring(occurrences[0].index - 20, occurrences[0].index + 23))
  writeFileSync(p, fixed)
  console.log('Written fixes')
} else {
  console.log('No triple-parens found')
  // Let's look around line 56 manually
  const lines = content.split('\n')
  for (let i = 51; i <= 58; i++) {
    console.log((i+1) + ': ' + JSON.stringify(lines[i]))
  }
}
