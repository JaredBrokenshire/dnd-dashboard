const path = require('path')

module.exports = {
  publicPath: "/",
  devServer: {
    host: 'dnd-dashboard.com',
    liveReload: true,
  },
  configureWebpack: {
    resolve: {
      alias: {
        '@core': path.resolve(__dirname, 'src/@core'),
      }
    },
  },
  transpileDependencies: true,
}