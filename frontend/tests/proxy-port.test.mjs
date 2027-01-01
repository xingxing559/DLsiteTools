import test from 'node:test'
import assert from 'node:assert/strict'
import { validateProxyUrl } from '../src/utils/networkValidate.js'

test('显式默认端口、IPv6 和带认证信息的代理地址可用', () => {
  for (const url of ['http://localhost:80', 'https://[::1]:443', 'http://user:pass@localhost:80/', 'socks5://localhost:65535']) {
    assert.equal(validateProxyUrl(url), '', url)
  }
})

test('端口必须在主机后显式指定，范围为 1–65535', () => {
  for (const url of ['http://[::1]', 'http://host/path:80', 'http://host?x=:80', 'http://:80', 'socks5://localhost:0', 'http://localhost:65536', 'https://localhost:']) {
    assert.notEqual(validateProxyUrl(url), '', url)
  }
})
