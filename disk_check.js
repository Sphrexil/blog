const { readFileSync, existsSync, readdirSync } = require('fs')
const p = require('path')

// Check actual disk state
console.log('=== blog-backend root ===')
readdirSync('D:/ai_Rainy_blog/blog-backend').forEach(f => console.log(' ', f))

console.log('\n=== middleware dir ===')
readdirSync('D:/ai_Rainy_blog/blog-backend/internal/middleware').forEach(f => console.log(' ', f))

console.log('\n=== migrations dir ===')
readdirSync('D:/ai_Rainy_blog/blog-backend/migrations').forEach(f => console.log(' ', f))

console.log('\n=== go.mod exists? ===', existsSync('D:/ai_Rainy_blog/blog-backend/go.mod'))
console.log('=== .env exists? ===', existsSync('D:/ai_Rainy_blog/blog-backend/.env'))
console.log('=== .env.example exists? ===', existsSync('D:/ai_Rainy_blog/blog-backend/.env.example'))
