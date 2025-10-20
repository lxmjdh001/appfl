/**
 * @name 代理的配置
 * @see 在生产环境 代理是无法生效的，所以这里没有生产环境的配置
 * -------------------------------
 * The agent cannot take effect in the production environment
 * so there is no configuration of the production environment
 * For details, please see
 * https://pro.ant.design/docs/deploy
 *
 * @doc https://umijs.org/docs/guides/proxy
 */
export default {
  // 如果需要自定义本地开发服务器  请取消注释按需调整
  dev: {
    // 后端API代理
    '/api/': {
      target: 'http://localhost:9000',
      changeOrigin: true,
      ws: true,
      xfwd: true, // 传递真实IP
    },
    // 短链代理：/s/路径直接转发到后端
    '/s/': {
      target: 'http://localhost:9000',
      changeOrigin: true,
      ws: true,
      xfwd: true, // 🚀 传递真实客户端IP（用于UV统计和IP锁定）
    },
    // Line 短链代理：/l/路径直接转发到后端
    '/l/': {
      target: 'http://localhost:9000',
      changeOrigin: true,
      ws: true,
      xfwd: true, // 🚀 传递真实客户端IP（用于UV统计和IP锁定）
    },
    // WhatsApp 短链代理：/w/路径直接转发到后端
    '/w/': {
      target: 'http://localhost:9000',
      changeOrigin: true,
      ws: true,
      xfwd: true, // 🚀 传递真实客户端IP（用于UV统计和IP锁定）
    },
    // TG 短链代理：/t/路径直接转发到后端
    '/t/': {
      target: 'http://localhost:9000',
      changeOrigin: true,
    },
  },
  /**
   * @name 详细的代理配置
   * @doc https://github.com/chimurai/http-proxy-middleware
   */
  test: {
    // localhost:8000/api/** -> https://preview.pro.ant.design/api/**
    '/api/': {
      target: 'https://proapi.azurewebsites.net',
      changeOrigin: true,
      pathRewrite: { '^': '' },
    },
  },
  pre: {
    '/api/': {
      target: 'your pre url',
      changeOrigin: true,
      pathRewrite: { '^': '' },
    },
  },
};
