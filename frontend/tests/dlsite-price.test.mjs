import test from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'

const view = readFileSync(resolve(process.cwd(), 'src/components/DlsiteView.vue'), 'utf8')

test('DLsite 列表和详情价格按 RMB 显示', () => {
  assert.match(view, /function dlsitePriceProps/)
  assert.match(view, /RMB\|CNY/)
  assert.match(view, /dlsitePriceProps\(it\.price\)/)
  assert.match(view, /dlsitePriceProps\(detail\.price\)/)
})
