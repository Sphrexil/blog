const { readdirSync, mkdirSync, cpSync, existsSync, readFileSync } = require('fs')
const path = require('path')

const srcI18n = 'D:/ai/Rainy_blog/blog-frontend-admin/node_modules/vditor/dist/js/i18n'
const dst =    'D:/ai/Rainy_blog/blog-frontend-admin/public/i18n'

if (!existsSync(dst)) mkdirSync(dst, { recursive: true })

const files = readdirSync(srcI18n).filter(f => f.endsWith('.js'))
console.log('Copying', files.length, 'files to', dst)
for (const f of files) {
  cpSync(path.join(srcI18n, f), path.join(dst, f))
}
console.log('Done')
