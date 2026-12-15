/**
 * 版本号单一来源：package.json 的 version
 *
 * 每次构建前自动同步到：
 *   1) .env                  → VITE_APP_VERSION（前端构建变量）
 *   2) assets/version        → "版本码|版本名"，编译进 Go 二进制，供「关于」页读取
 *
 * 不再手写版本号，避免 package.json 改了、别处没跟上导致页面显示旧号。
 */
const fs = require('fs')
const path = require('path')

const root = __dirname
const pkg = JSON.parse(fs.readFileSync(path.join(root, 'package.json'), 'utf-8'))
const version = String(pkg.version || '').trim()

if (!/^\d+\.\d+\.\d+/.test(version))
  throw new Error(`package.json 的 version 不合法: "${version}"`)

// 版本码：主*100 + 次*10 + 修订（1.2.5 -> 125）
const [major, minor, patch] = version.split(/[.-]/).map(n => Number.parseInt(n, 10) || 0)
const versionCode = major * 100 + minor * 10 + patch

// 1) .env
const envPath = path.join(root, '.env')
let envContent = fs.existsSync(envPath) ? fs.readFileSync(envPath, 'utf-8') : ''
const line = `VITE_APP_VERSION=${version}`
const versionRegex = /^VITE_APP_VERSION=.*$/m
if (versionRegex.test(envContent))
  envContent = envContent.replace(versionRegex, line)
else
  envContent = `${envContent.replace(/\s*$/, '\n')}${line}\n`
fs.writeFileSync(envPath, envContent)

// 2) assets/version（Go embed）
const assetsVersionPath = path.join(root, 'assets', 'version')
if (!fs.existsSync(path.dirname(assetsVersionPath)))
  fs.mkdirSync(path.dirname(assetsVersionPath), { recursive: true })
fs.writeFileSync(assetsVersionPath, `${versionCode}|${version}`)

console.log(`[version] ${version}  → .env / assets/version (code ${versionCode})`)
