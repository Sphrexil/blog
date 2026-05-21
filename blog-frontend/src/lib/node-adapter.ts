// src/lib/node-adapter.ts — shim: 包装 @astrojs/node 并补全 supportedAstroFeatures
import node from '@astrojs/node';

// Astro 4.13+ requires feature map via supportedAstroFeatures
// 参考: https://docs.astro.build/en/reference/adapter-reference/
const supportedAstroFeatures = {
  // 默认开启：SSR（所有页面默认服务端渲染）
  // endpoint: { mode: 'middleware' }    → SSR 可用（partial
  // server: { routePattern: '**' }       → SSR 全局
  server: { routePattern: '**' },
};

const adapterFeatures = {
  // 可配置项：与 node({ mode: '...' }) 完全对应
  mode: {
    type: 'string',
    default: 'standalone',
    enum: ['standalone', 'middleware'],
    description: 'Deployment mode: standalone binary or express middleware',
  },
};

const result = (node as any)?.({
  mode: 'middleware',
  // SSR: declare that SSG pages rendered by Astro, SSR pages by node
  // Astro 4.13+ added devSSROnly option, here we enable SSR
});

// Inject the feature map Astro 4.13+ expects
if (result && typeof result === 'object' && !result.supportedAstroFeatures) {
  (result as any).supportedAstroFeatures = supportedAstroFeatures;
  (result as any).adapterFeatures = adapterFeatures;
}

export default result;
