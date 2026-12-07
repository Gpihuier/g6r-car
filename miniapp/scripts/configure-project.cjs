const fs = require('node:fs')
const path = 'dist/build/mp-weixin/project.config.json'
const config = JSON.parse(fs.readFileSync(path, 'utf8'))
const appId = process.env.WX_APP_ID
if (appId) {
  if (!/^wx[0-9a-f]{16}$/i.test(appId)) throw Error('WX_APP_ID 格式不正确')
  if (!/^https:\/\//.test(process.env.VITE_API_ORIGIN || '')) throw Error('真机体验构建需要 HTTPS 的 VITE_API_ORIGIN')
  config.appid = appId
  config.setting.urlCheck = true
  fs.writeFileSync(path, JSON.stringify(config, null, 2) + '\n')
}
