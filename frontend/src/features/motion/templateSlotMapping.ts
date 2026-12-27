export interface TemplateAssetSlotResult {
  assetSlots?: Record<string, string>
  usesFallbackIllustration: boolean
  fallbackNoticeKey?: 'motion.t2PhotoFallbackNotice'
}

/**
 * Strictly maps user assets to template-specific slots without cross-contamination:
 * - `tpl-newyear-code-rain-fireworks` accepts ONLY `logoUrl` (never `photoUrl`).
 * - `tpl-seaside-birthday-postcard` accepts ONLY dedicated `photoUrl` (never repurposes brand `logoUrl`).
 * - When no matching asset is provided, omits `assetSlots` so the template renders its built-in fallback graphic.
 */
export function buildTemplateAssetSlots(
  templateId: string,
  opts: { logoUrl?: string | null; photoUrl?: string | null },
): TemplateAssetSlotResult {
  const logo = (opts.logoUrl ?? '').trim()
  const photo = (opts.photoUrl ?? '').trim()

  if (templateId === 'tpl-newyear-code-rain-fireworks') {
    if (logo) {
      return {
        assetSlots: { logoUrl: logo },
        usesFallbackIllustration: false,
      }
    }
    return {
      assetSlots: undefined,
      usesFallbackIllustration: true,
    }
  }

  if (templateId === 'tpl-seaside-birthday-postcard') {
    if (photo) {
      return {
        assetSlots: { photoUrl: photo },
        usesFallbackIllustration: false,
      }
    }
    return {
      assetSlots: undefined,
      usesFallbackIllustration: true,
      fallbackNoticeKey: 'motion.t2PhotoFallbackNotice',
    }
  }

  return {
    assetSlots: undefined,
    usesFallbackIllustration: true,
  }
}
