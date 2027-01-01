import { useState } from 'react'
import { uploadAsset } from '../../api/client'

export interface ProductLaunchFormValues {
  assetMode: 'single_image' | 'layered_hardware'
  aspectRatio: '16:9' | '9:16'
  productName: string
  launchHeadline: string
  subtitle: string
  featuresText: string
  ctaText: string
  productImageUrl: string
  productImageName: string
  brandLogoUrl: string
  brandLogoName: string
}

interface ProductLaunchTemplatePanelProps {
  locale: 'zh' | 'en'
  busy: boolean
  initialAspectRatio: '16:9' | '9:16'
  onApply: (values: ProductLaunchFormValues) => Promise<void>
}

export function ProductLaunchTemplatePanel({
  locale,
  busy,
  initialAspectRatio,
  onApply,
}: ProductLaunchTemplatePanelProps) {
  const isZh = locale === 'zh'
  const [assetMode, setAssetMode] = useState<'single_image' | 'layered_hardware'>('single_image')
  const [aspectRatio, setAspectRatio] = useState<'16:9' | '9:16'>(initialAspectRatio)
  const [productName, setProductName] = useState('SOLIS A1')
  const [launchHeadline, setLaunchHeadline] = useState(isZh ? '声学雕塑 · 随行而至' : 'Sculptural Audio, Everywhere')
  const [subtitle, setSubtitle] = useState('STUDIO EDITION')
  const [featuresText, setFeaturesText] = useState(
    isZh ? '118 dB 无损声场, 48 小时随行续航, 12ms 低延迟直连' : '118 dB Lossless, 48h Battery, 12ms Low-Latency',
  )
  const [ctaText, setCtaText] = useState('DISCOVER MORE')
  const [productImageUrl, setProductImageUrl] = useState('')
  const [productImageName, setProductImageName] = useState('')
  const [brandLogoUrl, setBrandLogoUrl] = useState('')
  const [brandLogoName, setBrandLogoName] = useState('')
  const [uploadingKind, setUploadingKind] = useState<'product' | 'logo' | null>(null)
  const [localErr, setLocalErr] = useState<string | null>(null)

  const handleUpload = async (file: File, kind: 'product' | 'logo') => {
    setLocalErr(null)
    setUploadingKind(kind)
    try {
      const uploaded = await uploadAsset(file)
      const url = `/api/v1/assets/${uploaded.id}/content`
      if (kind === 'product') {
        setProductImageUrl(url)
        setProductImageName(file.name)
      } else {
        setBrandLogoUrl(url)
        setBrandLogoName(file.name)
      }
    } catch (err) {
      setLocalErr(err instanceof Error ? err.message : String(err))
    } finally {
      setUploadingKind(null)
    }
  }

  return (
    <div
      data-testid="motion-product-launch-panel"
      className="space-y-2.5 rounded-xl border border-[var(--cv-border)] bg-[var(--cv-card)] p-3 text-[12px] text-[var(--cv-text)]"
    >
      <div className="flex items-center justify-between">
        <span className="font-semibold text-[var(--cv-text)]">
          {isZh ? '产品发布展示配置' : 'Product Launch Settings'}
        </span>
        <span className="rounded-md bg-[var(--cv-well)] px-2 py-0.5 text-[12px] text-[var(--cv-text-secondary)]">
          13s · 30fps
        </span>
      </div>

      <div className="grid grid-cols-2 gap-1.5">
        <button
          type="button"
          data-testid="pl-mode-single"
          onClick={() => setAssetMode('single_image')}
          className={`rounded-lg border px-2 py-1.5 text-[12px] font-medium transition ${
            assetMode === 'single_image'
              ? 'border-[var(--cv-accent)] bg-[var(--cv-accent-soft)] text-[var(--cv-accent-text)]'
              : 'border-[var(--cv-border)] bg-[var(--cv-well)] text-[var(--cv-text-secondary)]'
          }`}
        >
          {isZh ? '单图产品展示' : 'Single Product Image'}
        </button>
        <button
          type="button"
          data-testid="pl-mode-layered"
          onClick={() => setAssetMode('layered_hardware')}
          className={`rounded-lg border px-2 py-1.5 text-[12px] font-medium transition ${
            assetMode === 'layered_hardware'
              ? 'border-[var(--cv-accent)] bg-[var(--cv-accent-soft)] text-[var(--cv-accent-text)]'
              : 'border-[var(--cv-border)] bg-[var(--cv-well)] text-[var(--cv-text-secondary)]'
          }`}
        >
          {isZh ? '分层硬件演示' : 'Layered Hardware'}
        </button>
      </div>

      <div className="grid grid-cols-2 gap-1.5">
        <button
          type="button"
          data-testid="pl-ar-16-9"
          onClick={() => setAspectRatio('16:9')}
          className={`rounded-lg border px-2 py-1 text-[12px] font-medium ${
            aspectRatio === '16:9'
              ? 'border-[var(--cv-accent)] bg-[var(--cv-accent-soft)] text-[var(--cv-accent-text)]'
              : 'border-[var(--cv-border)] bg-[var(--cv-well)] text-[var(--cv-text-secondary)]'
          }`}
        >
          {isZh ? '横屏 16:9' : 'Landscape 16:9'}
        </button>
        <button
          type="button"
          data-testid="pl-ar-9-16"
          onClick={() => setAspectRatio('9:16')}
          className={`rounded-lg border px-2 py-1 text-[12px] font-medium ${
            aspectRatio === '9:16'
              ? 'border-[var(--cv-accent)] bg-[var(--cv-accent-soft)] text-[var(--cv-accent-text)]'
              : 'border-[var(--cv-border)] bg-[var(--cv-well)] text-[var(--cv-text-secondary)]'
          }`}
        >
          {isZh ? '竖屏 9:16' : 'Portrait 9:16'}
        </button>
      </div>

      <div className="space-y-1.5">
        <label className="block text-[12px] text-[var(--cv-text-secondary)]">
          {isZh ? '产品名称' : 'Product Name'}
          <input
            data-testid="pl-input-product-name"
            type="text"
            maxLength={24}
            value={productName}
            onChange={(e) => setProductName(e.target.value)}
            className="mt-1 w-full rounded-lg border border-[var(--cv-border)] bg-[var(--cv-well)] px-2.5 py-1.5 text-[12px] text-[var(--cv-text)]"
          />
        </label>
        <label className="block text-[12px] text-[var(--cv-text-secondary)]">
          {isZh ? '发布主标题' : 'Launch Headline'}
          <input
            data-testid="pl-input-headline"
            type="text"
            maxLength={28}
            value={launchHeadline}
            onChange={(e) => setLaunchHeadline(e.target.value)}
            className="mt-1 w-full rounded-lg border border-[var(--cv-border)] bg-[var(--cv-well)] px-2.5 py-1.5 text-[12px] text-[var(--cv-text)]"
          />
        </label>
        <label className="block text-[12px] text-[var(--cv-text-secondary)]">
          {isZh ? '副标题（可选）' : 'Subtitle (optional)'}
          <input
            data-testid="pl-input-subtitle"
            type="text"
            maxLength={48}
            value={subtitle}
            onChange={(e) => setSubtitle(e.target.value)}
            className="mt-1 w-full rounded-lg border border-[var(--cv-border)] bg-[var(--cv-well)] px-2.5 py-1.5 text-[12px] text-[var(--cv-text)]"
          />
        </label>
        <label className="block text-[12px] text-[var(--cv-text-secondary)]">
          {isZh ? '核心卖点（最多 3 项，逗号分隔，留空隐藏）' : 'Highlights (up to 3, comma-separated)'}
          <input
            data-testid="pl-input-features"
            type="text"
            value={featuresText}
            onChange={(e) => setFeaturesText(e.target.value)}
            className="mt-1 w-full rounded-lg border border-[var(--cv-border)] bg-[var(--cv-well)] px-2.5 py-1.5 text-[12px] text-[var(--cv-text)]"
          />
        </label>
        <label className="block text-[12px] text-[var(--cv-text-secondary)]">
          {isZh ? '结尾行动文案（可选）' : 'CTA Text (optional)'}
          <input
            data-testid="pl-input-cta"
            type="text"
            maxLength={32}
            value={ctaText}
            onChange={(e) => setCtaText(e.target.value)}
            className="mt-1 w-full rounded-lg border border-[var(--cv-border)] bg-[var(--cv-well)] px-2.5 py-1.5 text-[12px] text-[var(--cv-text)]"
          />
        </label>
      </div>

      {assetMode === 'single_image' && (
        <div className="space-y-1.5 rounded-lg border border-[var(--cv-border)] bg-[var(--cv-well)] p-2">
          <div className="flex items-center justify-between">
            <span className="text-[12px] font-medium text-[var(--cv-text)]">
              {isZh ? '产品主图（推荐透明 PNG）' : 'Product Image (PNG/JPG)'}
            </span>
            {productImageUrl && (
              <button
                type="button"
                onClick={() => { setProductImageUrl(''); setProductImageName('') }}
                className="text-[12px] text-[var(--cv-text-secondary)] underline"
              >
                {isZh ? '清除' : 'Clear'}
              </button>
            )}
          </div>
          <input
            data-testid="pl-upload-product-image"
            type="file"
            accept="image/png,image/jpeg"
            disabled={uploadingKind !== null}
            onChange={(e) => {
              const f = e.target.files?.[0]
              if (f) void handleUpload(f, 'product')
              e.currentTarget.value = ''
            }}
            className="w-full text-[12px] text-[var(--cv-text-secondary)]"
          />
          {productImageName && (
            <div data-testid="pl-bound-product-name" className="truncate text-[12px] text-[var(--cv-accent-text)]">
              {isZh ? `已绑定：${productImageName}` : `Bound: ${productImageName}`}
            </div>
          )}
        </div>
      )}

      <div className="space-y-1.5 rounded-lg border border-[var(--cv-border)] bg-[var(--cv-well)] p-2">
        <div className="flex items-center justify-between">
          <span className="text-[12px] font-medium text-[var(--cv-text)]">
            {isZh ? '品牌 Logo（可选）' : 'Brand Logo (optional)'}
          </span>
          {brandLogoUrl && (
            <button
              type="button"
              onClick={() => { setBrandLogoUrl(''); setBrandLogoName('') }}
              className="text-[12px] text-[var(--cv-text-secondary)] underline"
            >
              {isZh ? '清除' : 'Clear'}
            </button>
          )}
        </div>
        <input
          data-testid="pl-upload-brand-logo"
          type="file"
          accept="image/png,image/jpeg"
          disabled={uploadingKind !== null}
          onChange={(e) => {
            const f = e.target.files?.[0]
            if (f) void handleUpload(f, 'logo')
            e.currentTarget.value = ''
          }}
          className="w-full text-[12px] text-[var(--cv-text-secondary)]"
        />
        {brandLogoName && (
          <div className="truncate text-[12px] text-[var(--cv-accent-text)]">
            {isZh ? `已绑定：${brandLogoName}` : `Bound: ${brandLogoName}`}
          </div>
        )}
      </div>

      {localErr && (
        <div className="rounded-lg border border-red-500/40 bg-red-500/10 px-2.5 py-1.5 text-[12px] text-red-500">
          {localErr}
        </div>
      )}

      <button
        type="button"
        disabled={busy || uploadingKind !== null}
        data-testid="pl-apply-instantiate"
        onClick={() =>
          void onApply({
            assetMode,
            aspectRatio,
            productName,
            launchHeadline,
            subtitle,
            featuresText,
            ctaText,
            productImageUrl,
            productImageName,
            brandLogoUrl,
            brandLogoName,
          })
        }
        className="w-full rounded-lg bg-[var(--cv-accent)] px-3 py-2 text-[12px] font-semibold text-white transition hover:opacity-95 disabled:opacity-50"
      >
        {busy ? (isZh ? '生成预览中…' : 'Generating…') : (isZh ? '生成产品发布预览' : 'Generate Launch Preview')}
      </button>
    </div>
  )
}
