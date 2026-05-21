const http = require('http');

function req(opts, body) {
  return new Promise((ok) => {
    const r = http.request(opts, res => {
      let b = '';
      res.on('data', c => b += c);
      res.on('end', () => ok({ code: res.statusCode, body: b }));
    });
    if (body) r.write(body);
    r.end();
  });
}

(async () => {
  // Step 1: Login via proxy
  const r1 = await req({
    hostname: 'localhost', port: 3001,
    path: '/api/v1/auth/login',
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
  }, JSON.stringify({ username: 'admin', password: 'admin123' }));
  console.log('login:', r1.code, r1.body.slice(0, 100));

  const token = JSON.parse(r1.body).data.token;

  // Step 2: POST article via proxy
  const r2 = await req({
    hostname: 'localhost', port: 3001,
    path: '/api/admin/v1/articles',
    method: 'POST',
    headers: { 'Content-Type': 'application/json', Authorization: 'Bearer ' + token },
  }, JSON.stringify({
    title: '二次元壁纸收藏指南',
    slug: 'anime-wallpaper-guide',
    excerpt: '如何收集和整理高清二次元壁纸',
    content: '# 壁纸收藏\n\n## 网站推荐\n- Safebooru\n- Wallhaven\n- Pixiv',
    category: 'anime',
    status: 'published',
    cover: '',
  }));
  console.log('post article:', r2.code, r2.body.slice(0, 300));

  // Step 3: GET articles via proxy
  const r3 = await req({
    hostname: 'localhost', port: 3001,
    path: '/api/admin/v1/articles?page=1&limit=5',
    method: 'GET',
    headers: { Authorization: 'Bearer ' + token },
  });
  console.log('get articles:', r3.code, r3.body.slice(0, 300));

  // Step 4: POST comment approve via proxy
  const r4 = await req({
    hostname: 'localhost', port: 3001,
    path: '/api/admin/v1/comments/3/approve',
    method: 'POST',
    headers: { Authorization: 'Bearer ' + token },
  });
  console.log('approve comment:', r4.code, r4.body.slice(0, 200));

  // Step 5: GET comments via proxy
  const r5 = await req({
    hostname: 'localhost', port: 3001,
    path: '/api/admin/v1/comments?page=1&limit=5',
    method: 'GET',
    headers: { Authorization: 'Bearer ' + token },
  });
  console.log('get comments:', r5.code, r5.body.slice(0, 300));

  // Step 6: GET categories via proxy
  const r6 = await req({
    hostname: 'localhost', port: 3001,
    path: '/api/admin/v1/categories',
    method: 'GET',
    headers: { Authorization: 'Bearer ' + token },
  });
  console.log('get categories:', r6.code, r6.body.slice(0, 300));

  // Step 7: GET media via proxy
  const r7 = await req({
    hostname: 'localhost', port: 3001,
    path: '/api/admin/v1/media?page=1&limit=5',
    method: 'GET',
    headers: { Authorization: 'Bearer ' + token },
  });
  console.log('get media:', r7.code, r7.body.slice(0, 300));

  // Step 8: GET settings via proxy
  const r8 = await req({
    hostname: 'localhost', port: 3001,
    path: '/api/admin/v1/settings',
    method: 'GET',
    headers: { Authorization: 'Bearer ' + token },
  });
  console.log('get settings:', r8.code, r8.body.slice(0, 300));
})();
