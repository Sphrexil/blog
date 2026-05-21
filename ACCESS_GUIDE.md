# 管理前端访问指南

您的管理前端已经成功启动！当前运行在 **http://localhost:3001** 

## 🔑 正确访问方式（关键！）：

由于路由配置使用了 **hash history** 且基础路径为 `/admin`，所有页面都需要通过以下格式访问：

### ✅ 正确访问路径：
- **首页/数据看板**：http://localhost:3001/admin/#/
- **文章管理**：http://localhost:3001/admin/#/articles
- **分类管理**：http://localhost:3001/admin/#/categories  ← 您需要的
- **媒体库**：http://localhost:3001/admin/#/media     ← 您需要的
- **用户管理**：http://localhost:3001/admin/#/users    ← 您需要的
- **评论管理**：http://localhost:3001/admin/#/comments
- **站点设置**：http://localhost:3001/admin/#/settings

### ❌ 常见错误访问方式（会导致看不到内容）：
- http://localhost:3001/categories （缺少 /admin/#/ 前缀）
- http://localhost:3001/admin/categories （缺少 # 符号）
- http://localhost:3001/#/categories （缺少 /admin/ 前缀）

## 📋 如何验证功能是否工作：

1. **打开浏览器** 访问：`http://localhost:3001/admin/#/categories`
2. 您应该能看到：
   - 页面标题："分类标签"
   - "+ 新建分类" 按钮
   - 加载中的提示（如果有数据）或"暂无分类"提示
   - 如果有mock数据，会显示示例分类（技术、生活、随笔）

3. **测试媒体库**：访问 `http://localhost:3001/admin/#/media`
   - 应看到媒体库界面和"+ 上传媒体"按钮

4. **测试用户管理**：访问 `http://localhost:3001/admin/#/users`
   - 应看到用户列表（admin、CodeRunner、星屑旅人）

## 🧪 测试登录（如果需要）：
- 访问 `http://localhost:3001/admin/#/login`
- 用户名：`admin`
- 密码：`admin123`
- 登录后会自动跳转回首页

## 💡 小贴士：
1. **书签收藏**：正确的URL格式一旦找到，建议收藏为书签
2. **控制台检查**：如果仍有问题，请打开浏览器开发者工具(F12)查看Console选项卡是否有错误
3. **网络请求**：在Network选项卡中可以看到对`/api/admin/v1/*`的请求，确认是否返回200状态和mock数据

## ✅ 已确认可用功能：
- ✅ ArticleEdit.vue (文章创建/编辑) - 完全实现
- ✅ Categories.vue (分类管理) - 完全实现
- ✅ MediaLibrary.vue (媒体库) - 存在基本结构
- ✅ Users.vue (用户管理) - 存在基本结构
- ✅ API客户端 - 真实HTTP+Mock双模式已就绪
- ✅ 路由配置 - 所有功能路径正确映射

**现在请尝试使用上述正确格式访问分类、媒体库和用户管理页面，它们应该都能正常显示！**