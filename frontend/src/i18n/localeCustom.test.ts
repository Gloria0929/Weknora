import assert from 'node:assert/strict'
import { mkdtempSync, mkdirSync, readFileSync, writeFileSync, rmSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { pathToFileURL } from 'node:url'
import test from 'node:test'
import { loadFullLocaleBundlesFromGit, loadLocaleBundlesFromDisk, writePrunedLocaleFiles, type LocaleName } from './localeKeyAudit.ts'

type LocaleTree = Parameters<typeof writePrunedLocaleFiles>[0][LocaleName]

const locales = ['en-US', 'ja-JP', 'ko-KR', 'ru-RU', 'zh-CN', 'zh-TW'] as const

test('regenerating locale modules keeps local overrides and shared workspace messages', async () => {
  const root = mkdtempSync(join(tmpdir(), 'weknora-custom-locales-'))
  const dir = join(root, 'locales')
  try {
    writeFileSync(join(root, 'package.json'), '{"type":"module"}')
    writeFileSync(join(root, 'mergeLocale.ts'), readFileSync(new URL('./mergeLocale.ts', import.meta.url)))
    writeFileSync(join(root, 'workspace.ts'), 'export const workspace = { project: "My project" }')
    for (const locale of locales) {
      mkdirSync(join(dir, locale), { recursive: true })
      writeFileSync(join(dir, locale, 'custom.ts'), `import {workspace} from '../../workspace.ts'; export default { workspace, common: { local: '${locale}' } }`)
    }
    const bundles: Record<LocaleName, LocaleTree> = {
      'en-US': { common: { hello: 'en-US' } },
      'ja-JP': { common: { hello: 'ja-JP' } },
      'ko-KR': { common: { hello: 'ko-KR' } },
      'ru-RU': { common: { hello: 'ru-RU' } },
      'zh-CN': { common: { hello: 'zh-CN' } },
      'zh-TW': { common: { hello: 'zh-TW' } },
    }
    writePrunedLocaleFiles(bundles, dir)
    const loaded = await loadLocaleBundlesFromDisk(dir)
    for (const locale of locales) {
      assert.equal((loaded[locale].common as LocaleTree).local, locale)
      assert.equal((loaded[locale].workspace as LocaleTree).project, 'My project')
    }
    const entry = (await import(pathToFileURL(join(dir, 'en-US.ts')).href)).default
    assert.equal(entry.workspace.project, 'My project')
    assert.equal(entry.common.local, 'en-US')
  } finally { rmSync(root, { recursive: true, force: true }) }
})

test('loading committed locales preserves workspace imports and does not reuse another language cache', async () => {
  const bundles = await loadFullLocaleBundlesFromGit('HEAD')
  assert.ok(bundles['en-US'].workspace)
  assert.notEqual((bundles['en-US'].common as LocaleTree).confirm, (bundles['zh-CN'].common as LocaleTree).confirm)
})
