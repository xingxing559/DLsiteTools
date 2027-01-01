import test from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'
import { clampTimeoutSec, validateProxyUrl } from '../src/utils/networkValidate.js'

const view = readFileSync(resolve(process.cwd(), 'src/components/NetworkSettings.vue'), 'utf8')

test('NetworkSettings 接入网络接口并覆盖代理模式与超时', () => {
  assert.match(view, /GetNetworkSettings|api\/network/)
  assert.match(view, /TestProxyConnection/)
  assert.match(view, /socks5/)
  assert.match(view, /timeout/)
  assert.doesNotMatch(view, /Steam/)
})

test('自定义代理地址必须包含协议、主机和端口', () => {
  assert.equal(validateProxyUrl(''), '请填写代理地址')
  assert.equal(validateProxyUrl('ftp://127.0.0.1:7890'), '仅支持 http / https / socks5 代理')
  assert.equal(validateProxyUrl('socks5://127.0.0.1'), '代理地址请包含端口，示例 socks5://127.0.0.1:7890')
  assert.equal(validateProxyUrl('not a url'), '代理地址格式无效，示例 http://127.0.0.1:7890')
  assert.equal(validateProxyUrl('socks5://127.0.0.1:7890'), '')
  assert.equal(validateProxyUrl('http://127.0.0.1:7890'), '')
  assert.equal(validateProxyUrl('socks5h://127.0.0.1:1080'), '')
  assert.equal(validateProxyUrl('socks://127.0.0.1:1080'), '')
})

test('超时限制在 10 到 60 秒，默认 20', () => {
  assert.equal(clampTimeoutSec(undefined), 20)
  assert.equal(clampTimeoutSec(5), 10)
  assert.equal(clampTimeoutSec(90), 60)
  assert.equal(clampTimeoutSec(25), 25)
  assert.equal(clampTimeoutSec(10.4), 10)
  assert.equal(clampTimeoutSec(10.5), 11)
  assert.equal(clampTimeoutSec(59.99), 60)
})
