# 修复 naive-ui message provider 错误

## 问题
在 Categories.vue 中使用 `useMessage()` 时，报错：
```
[naive/use-message]: No outer <n-message-provider /> founded.
```
这是因为 naive-ui 的离散 API（如 message、notification 等）需要在应用根级别提供提供者。

## 解决方案
已更新 `src/main.ts`，使用 `createDiscreteApi` 创建 message、notification、dialog、loadingBar 提供者，并通过 `app.provide` 注入到应用中。

## 修改后的 main.ts 内容：
```ts
import { createApp } from 'vue'
import { createPinia } from 'pinia'
import { createDiscreteApi } from 'naive-ui'
import './styles/global.css'
import App from './App.vue'
import router from './router'

const app = createApp(App)
app.use(createPinia())
app.use(router)
const { message, notification, dialog, loadingBar } = createDiscreteApi(['message', 'notification', 'dialog', 'loadingBar'], app)
app.provide('message', message)
app.provide('notification', notification)
app.provide('dialog', dialog)
app.provide('loadingBar', loadingBar)
app.mount('#app')
```

## 后续步骤
1. 保存更改后，开发服务器将自动重新加载（如果正在运行）。
2. 重新访问分类管理页面：`http://localhost:3001/admin/#/categories`
3. 应该不再看到该错误，并且可以正常使用分类创建、编辑、删除功能。
4. 同理，其他使用 naive-ui 离散 API 的组件（如媒体库、用户管理等）也将因此修复而正常工作。

## 额外检查
如果其他页面仍有类似错误（如“No outer <n-notification-provider /> founded”等），则同样是因为没有提供对应的提供者。我们已经在 main.ts 中一次性提供了 message、notification、dialog、loadingBar 四个提供者，应可覆盖所有离散 API 的使用。

如仍有问题，请检查是否有其他地方直接使用了 `useNotification()` 等而未在 provider 中提供，但基于当前代码，这样做应能解决所有离散 API 的提供者缺失问题。

现在，请尝试访问分类管理、媒体库和用户管理页面，确认功能可见且可用。