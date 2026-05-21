const { readFileSync } = require('fs')
const f = 'D:/ai/Rainy_blog/blog-backend/go.mod'
try {
  const c = readFileSync(f, 'utf8')
  console.log('length:', c.length)
  console.log('first 300:', c.substring(0, 300))
} catch(e) {
  console.log('Error:', e.message)
}
