import { describe, expect, it } from 'vitest'

import { CC_SWITCH_USAGE_SCRIPT, buildCcSwitchImportDeeplink } from '../ccswitchImport'

// Keep the product brand in the generated CC Switch provider config. This is
// intentionally separate from the broader import test so an upstream template
// refresh cannot silently restore the upstream name.
describe('CC Switch provider branding', () => {
  it('always emits YUANXINAI as the provider name', () => {
    const url = buildCcSwitchImportDeeplink({
      platform: 'openai',
      clientType: 'codex-http',
      baseUrl: 'https://api.yuanxinai.xyz',
      apiKey: 'test-key',
      providerName: 'YUANXINAI',
      usageScript: CC_SWITCH_USAGE_SCRIPT,
    })
    const decoded = JSON.parse(atob(new URL(url).searchParams.get('config') || '')) as { config: string }

    expect(decoded.config).toContain('name = "YUANXINAI"')
    expect(decoded.config).not.toContain('name = "Sub2API"')
  })
})
