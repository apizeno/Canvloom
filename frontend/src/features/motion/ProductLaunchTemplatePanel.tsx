import { useEffect, useRef, useState } from 'react'
import {
  parameterizeMotionTemplateApi,
  uploadAsset,
  type MotionTemplateAIFieldState,
  type MotionTemplateAIParamResponse,
} from '../../api/client'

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

export interface ProductLaunchAIModelOption {
  key: string
  label: string
  providerId: string
  channelId?: string
  model: string
}

interface ProductLaunchTemplatePanelProps {
  locale: 'zh' | 'en'
  busy: boolean
  initialAspectRatio: '16:9' | '9:16'
  availableTextModels?: ProductLaunchAIModelOption[]
  onApply: (values: ProductLaunchFormValues) => Promise<void>
}

interface FormSnapshot {
  aspectRatio: '16:9' | '9:16'
  productName: string
  launchHeadline: string
  subtitle: string
  featuresText: string
  ctaText: string
}

const SOLIS_DEMO_DEFAULTS = {
  productName: 'SOLIS A1',
  headlines: ['四层精密声学解构', 'Precision Acoustic Architecture'],
  subtitle: 'STUDIO ACOUSTIC EDITION',
  features: [
    '118 dB · 无损母带声场, 48 HRS · 9.4mm 超薄续航, 超低延迟直连 · 全场景声学协同',
    '118 dB Lossless, 48 HRS Battery, Ultra-Low Latency',
  ],
  ctaText: 'DISCOVER SOLIS A1',
}

export function ProductLaunchTemplatePanel({
  locale,
  busy,
  initialAspectRatio,
  availableTextModels = [],
  onApply,
}: ProductLaunchTemplatePanelProps) {
  const isZh = locale === 'zh'
  const [assetMode, setAssetMode] = useState<'single_image' | 'layered_hardware'>('single_image')
  const [aspectRatio, setAspectRatio] = useState<'16:9' | '9:16'>(initialAspectRatio)
  const [aspectRatioLocked, setAspectRatioLocked] = useState(false)
  const [productName, setProductName] = useState('')
  const [launchHeadline, setLaunchHeadline] = useState('')
  const [subtitle, setSubtitle] = useState('')
  const [featuresText, setFeaturesText] = useState('')
  const [ctaText, setCtaText] = useState('')
  const [clearedFields, setClearedFields] = useState<Record<string, boolean>>({})
  const [productImageUrl, setProductImageUrl] = useState('')
  const [productImageName, setProductImageName] = useState('')
  const [brandLogoUrl, setBrandLogoUrl] = useState('')
  const [brandLogoName, setBrandLogoName] = useState('')
  const [uploadingKind, setUploadingKind] = useState<'product' | 'logo' | null>(null)
  const [localErr, setLocalErr] = useState<string | null>(null)

  // Opt-in AI parameterization state (strictly OFF by default)
  const [aiParamEnabled, setAiParamEnabled] = useState(false)
  const [aiPrompt, setAiPrompt] = useState('')
  const [selectedModelKey, setSelectedModelKey] = useState('')
  const [aiLoading, setAiLoading] = useState(false)
  const [aiError, setAiError] = useState<string | null>(null)
  const [aiSuggestion, setAiSuggestion] = useState<MotionTemplateAIParamResponse | null>(null)
  const [preAiSnapshot, setPreAiSnapshot] = useState<FormSnapshot | null>(null)

  const formRevisionRef = useRef(0)
  const aiReqSeqRef = useRef(0)
  const aiAbortRef = useRef<AbortController | null>(null)

  const markManualEdit = () => {
    formRevisionRef.current += 1
  }

  useEffect(() => {
    if (availableTextModels.length === 0) {
      setSelectedModelKey('')
      return
    }
    if (!availableTextModels.some((m) => m.key === selectedModelKey)) {
      setSelectedModelKey(availableTextModels[0].key)
    }
  }, [availableTextModels, selectedModelKey])

  useEffect(() => {
    return () => {
      aiAbortRef.current?.abort()
    }
  }, [])

  const invalidateInFlightAI = () => {
    aiReqSeqRef.current += 1
    if (aiAbortRef.current) {
      aiAbortRef.current.abort()
      aiAbortRef.current = null
    }
    setAiLoading(false)
  }

  const handleModeChange = (nextMode: 'single_image' | 'layered_hardware') => {
    if (nextMode === assetMode) return
    markManualEdit()
    invalidateInFlightAI()
    setAiSuggestion(null)
    setPreAiSnapshot(null)
    setAssetMode(nextMode)

    if (nextMode === 'layered_hardware') {
      // Stage 5-A2: Clear incompatible single-image binding when switching to layered hardware demo.
      setProductImageUrl('')
      setProductImageName('')
      if (!productName && !launchHeadline && !featuresText) {
        setProductName(SOLIS_DEMO_DEFAULTS.productName)
        setLaunchHeadline(isZh ? SOLIS_DEMO_DEFAULTS.headlines[0] : SOLIS_DEMO_DEFAULTS.headlines[1])
        setSubtitle(SOLIS_DEMO_DEFAULTS.subtitle)
        setFeaturesText(isZh ? SOLIS_DEMO_DEFAULTS.features[0] : SOLIS_DEMO_DEFAULTS.features[1])
        setCtaText(SOLIS_DEMO_DEFAULTS.ctaText)
      }
      return
    }

    // RAI-E3: Switching back from layered_hardware to single_image MUST NOT leak SOLIS A1 demo copy.
    if (productName === SOLIS_DEMO_DEFAULTS.productName) setProductName('')
    if (SOLIS_DEMO_DEFAULTS.headlines.includes(launchHeadline)) setLaunchHeadline('')
    if (subtitle === SOLIS_DEMO_DEFAULTS.subtitle) setSubtitle('')
    if (SOLIS_DEMO_DEFAULTS.features.includes(featuresText)) setFeaturesText('')
    if (ctaText === SOLIS_DEMO_DEFAULTS.ctaText) setCtaText('')
  }

  const handleUpload = async (file: File, kind: 'product' | 'logo') => {
    setLocalErr(null)
    setUploadingKind(kind)
    markManualEdit()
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

  const handleTextFieldChange = (
    field: 'productName' | 'launchHeadline' | 'subtitle' | 'features' | 'ctaText',
    nextVal: string,
    prevVal: string,
    setter: (v: string) => void,
  ) => {
    markManualEdit()
    setter(nextVal)
    setClearedFields((prev) => {
      if (nextVal.trim() === '' && prevVal.trim() !== '') {
        return { ...prev, [field]: true }
      }
      if (nextVal.trim() !== '' && prev[field]) {
        const copy = { ...prev }
        delete copy[field]
        return copy
      }
      return prev
    })
  }

  const selectedModelOption = availableTextModels.find((m) => m.key === selectedModelKey) ?? null

  const handleAIFill = async () => {
    setAiError(null)
    const trimmedPrompt = aiPrompt.trim()
    if (!trimmedPrompt) {
      setAiError(isZh ? '请先输入您的产品展示需求。' : 'Please enter your product launch brief first.')
      return
    }
    if (!selectedModelOption) {
      setAiError(
        isZh
          ? '尚未配置可用文本模型，请先在供应商设置中添加并启用文本模型。'
          : 'No enabled text model is configured. Please configure one in Provider Settings first.',
      )
      return
    }

    invalidateInFlightAI()
    const seq = aiReqSeqRef.current
    const startFormRev = formRevisionRef.current
    const snapshot: FormSnapshot = {
      aspectRatio,
      productName,
      launchHeadline,
      subtitle,
      featuresText,
      ctaText,
    }

    const controller = new AbortController()
    aiAbortRef.current = controller
    setAiLoading(true)

    const buildScalarState = (field: string, val: string): MotionTemplateAIFieldState => {
      const trimmed = val.trim()
      if (clearedFields[field] && trimmed === '') {
        return { mode: 'user_cleared' }
      }
      if (trimmed !== '') {
        return { mode: 'user_input', value: trimmed, locked: true }
      }
      return { mode: 'unset' }
    }

    const parsedFeatures = featuresText
      .split(/[,，]/)
      .map((s) => s.trim())
      .filter(Boolean)
    const featuresState: MotionTemplateAIFieldState =
      clearedFields.features && parsedFeatures.length === 0
        ? { mode: 'user_cleared' }
        : parsedFeatures.length > 0
          ? { mode: 'user_input', listValue: parsedFeatures, locked: true }
          : { mode: 'unset' }

    const authorizedAssetBindings: Record<string, string> = {}
    if (assetMode === 'single_image' && productImageUrl) {
      authorizedAssetBindings.productImageUrl = productImageUrl
    }
    if (brandLogoUrl) {
      authorizedAssetBindings.brandLogoUrl = brandLogoUrl
    }

    const requestId = `pl-ai-${Date.now()}-${seq}`

    try {
      const res = await parameterizeMotionTemplateApi(
        {
          requestId,
          enableAiParameterization: true,
          confirmModelCall: true,
          templateId: 'tpl-product-launch-showcase',
          prompt: trimmedPrompt,
          language: isZh ? 'zh' : 'en',
          aspectRatio,
          aspectRatioLocked,
          palette: 'daylight_studio',
          paletteLocked: true,
          fieldStates: {
            assetMode: { mode: 'user_input', value: assetMode, locked: true },
            productName: buildScalarState('productName', productName),
            launchHeadline: buildScalarState('launchHeadline', launchHeadline),
            subtitle: buildScalarState('subtitle', subtitle),
            ctaText: buildScalarState('ctaText', ctaText),
            features: featuresState,
          },
          authorizedAssetBindings:
            Object.keys(authorizedAssetBindings).length > 0 ? authorizedAssetBindings : undefined,
          routeMode: 'manual',
          providerId: selectedModelOption.providerId,
          channelId: selectedModelOption.channelId,
          model: selectedModelOption.model,
        },
        controller.signal,
      )

      // Guard against stale / out-of-order responses after user edited the form or canceled.
      if (seq !== aiReqSeqRef.current || formRevisionRef.current !== startFormRev) {
        return
      }

      setPreAiSnapshot(snapshot)
      setAiSuggestion(res)

      if (!aspectRatioLocked && (res.aspectRatio === '16:9' || res.aspectRatio === '9:16')) {
        setAspectRatio(res.aspectRatio)
      }
      if (res.fieldValues.productName !== undefined) {
        setProductName(res.fieldValues.productName)
      }
      if (res.fieldValues.launchHeadline !== undefined) {
        setLaunchHeadline(res.fieldValues.launchHeadline)
      }
      if (res.fieldValues.subtitle !== undefined) {
        setSubtitle(res.fieldValues.subtitle)
      }
      if (res.fieldValues.ctaText !== undefined) {
        setCtaText(res.fieldValues.ctaText)
      }
      if (Array.isArray(res.features)) {
        setFeaturesText(res.features.join(', '))
      }
    } catch (err) {
      if (controller.signal.aborted || seq !== aiReqSeqRef.current) {
        return
      }
      setAiError(err instanceof Error ? err.message : String(err))
    } finally {
      if (seq === aiReqSeqRef.current) {
        aiAbortRef.current = null
        setAiLoading(false)
      }
    }
  }

  const handleRevertAISuggestion = () => {
    if (!preAiSnapshot) return
    markManualEdit()
    setAspectRatio(preAiSnapshot.aspectRatio)
    setProductName(preAiSnapshot.productName)
    setLaunchHeadline(preAiSnapshot.launchHeadline)
    setSubtitle(preAiSnapshot.subtitle)
    setFeaturesText(preAiSnapshot.featuresText)
    setCtaText(preAiSnapshot.ctaText)
    setAiSuggestion(null)
    setPreAiSnapshot(null)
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
          onClick={() => handleModeChange('single_image')}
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
          onClick={() => handleModeChange('layered_hardware')}
          className={`rounded-lg border px-2 py-1.5 text-[12px] font-medium transition ${
            assetMode === 'layered_hardware'
              ? 'border-[var(--cv-accent)] bg-[var(--cv-accent-soft)] text-[var(--cv-accent-text)]'
              : 'border-[var(--cv-border)] bg-[var(--cv-well)] text-[var(--cv-text-secondary)]'
          }`}
        >
          {isZh ? '分层硬件演示' : 'Layered Hardware'}
        </button>
      </div>

      <div
        data-testid="pl-mode-capability-note"
        className="rounded-lg border border-[var(--cv-border)] bg-[var(--cv-well)] px-2.5 py-1.5 text-[12px] text-[var(--cv-text-secondary)]"
      >
        {assetMode === 'single_image'
          ? (isZh
            ? '适用任意产品主图：透明 PNG 支持轮廓光扫，实底图自动画框承载；未填卖点自动隐藏，不编造参数。'
            : 'Works with your product photo: transparent PNG uses silhouette glint; opaque images use a framed card. Empty highlights stay hidden.')
          : (isZh
            ? '内置原创 SOLIS A1 四层硬件拆解演示（不自动拆解外部单图）。'
            : 'Built-in original SOLIS A1 4-layer hardware demo (does not auto-disassemble external single images).')}
      </div>

      {/* Opt-in AI Parameterization Assistant (OFF by default, single_image only) */}
      {assetMode === 'single_image' && (
        <div
          data-testid="pl-ai-param-section"
          className="space-y-2 rounded-lg border border-[var(--cv-border)] bg-[var(--cv-well)] p-2.5"
        >
          <label className="flex cursor-pointer items-center justify-between gap-2">
            <span className="font-medium text-[var(--cv-text)]">
              {isZh ? 'AI 智能填参（可选）' : 'AI Parameter Assist (Optional)'}
            </span>
            <input
              data-testid="pl-ai-param-toggle"
              type="checkbox"
              checked={aiParamEnabled}
              onChange={(e) => {
                const next = e.target.checked
                setAiParamEnabled(next)
                setAiError(null)
                if (!next) {
                  invalidateInFlightAI()
                  setAiSuggestion(null)
                }
              }}
              className="h-3.5 w-3.5 accent-[var(--cv-accent)]"
            />
          </label>

          {aiParamEnabled && (
            <div className="space-y-2 pt-1">
              <textarea
                data-testid="pl-ai-prompt-input"
                rows={2}
                maxLength={1500}
                value={aiPrompt}
                onChange={(e) => setAiPrompt(e.target.value)}
                placeholder={
                  isZh
                    ? '例如：给 NOVA X 耳机制作一条 9:16 新品宣传动效，突出主动降噪、轻量化和长续航'
                    : 'e.g. Create a 9:16 launch motion for NOVA X headphones highlighting ANC, lightweight design, and long battery life'
                }
                className="w-full resize-none rounded-lg border border-[var(--cv-border)] bg-[var(--cv-card)] px-2.5 py-1.5 text-[12px] text-[var(--cv-text)]"
              />

              <div className="space-y-1">
                <label className="block text-[12px] text-[var(--cv-text-secondary)]">
                  {isZh ? '文本模型（单次调用，生成前需您确认）' : 'Text Model (1 call, review before preview)'}
                  {availableTextModels.length > 0 ? (
                    <select
                      data-testid="pl-ai-model-select"
                      value={selectedModelKey}
                      onChange={(e) => setSelectedModelKey(e.target.value)}
                      className="mt-1 w-full rounded-lg border border-[var(--cv-border)] bg-[var(--cv-card)] px-2 py-1.5 text-[12px] text-[var(--cv-text)]"
                    >
                      {availableTextModels.map((opt) => (
                        <option key={opt.key} value={opt.key}>
                          {opt.label}
                        </option>
                      ))}
                    </select>
                  ) : (
                    <div
                      data-testid="pl-ai-no-model-notice"
                      className="mt-1 rounded-md border border-amber-500/40 bg-amber-500/10 px-2 py-1 text-[12px] text-amber-600 dark:text-amber-300"
                    >
                      {isZh
                        ? '暂未配置可用文本模型，仍可直接使用下方手动填参。'
                        : 'No enabled text model found. You can still fill parameters manually below.'}
                    </div>
                  )}
                </label>
              </div>

              <div className="flex items-center gap-1.5">
                <button
                  type="button"
                  data-testid="pl-ai-fill-btn"
                  disabled={aiLoading || busy || !selectedModelOption}
                  onClick={() => void handleAIFill()}
                  className="flex-1 rounded-lg border border-[var(--cv-accent)] bg-[var(--cv-accent-soft)] px-2.5 py-1.5 text-[12px] font-semibold text-[var(--cv-accent-text)] transition hover:opacity-95 disabled:opacity-50"
                >
                  {aiLoading
                    ? (isZh ? '正在生成建议…' : 'Generating…')
                    : (isZh ? 'AI 填充参数' : 'Fill with AI')}
                </button>
                {aiLoading && (
                  <button
                    type="button"
                    data-testid="pl-ai-cancel-btn"
                    onClick={invalidateInFlightAI}
                    className="rounded-lg border border-[var(--cv-border)] bg-[var(--cv-card)] px-2.5 py-1.5 text-[12px] text-[var(--cv-text-secondary)]"
                  >
                    {isZh ? '取消' : 'Cancel'}
                  </button>
                )}
              </div>

              {aiError && (
                <div
                  data-testid="pl-ai-error"
                  className="rounded-lg border border-red-500/40 bg-red-500/10 px-2.5 py-1.5 text-[12px] text-red-500"
                >
                  {aiError}
                </div>
              )}

              {aiSuggestion && (
                <div
                  data-testid="pl-ai-suggestion-banner"
                  data-execution-mode={aiSuggestion.ledger.executionMode}
                  className="space-y-1.5 rounded-lg border border-[var(--cv-accent)]/40 bg-[var(--cv-card)] p-2 text-[12px]"
                >
                  <div className="flex items-center justify-between gap-2">
                    <span className="font-medium text-[var(--cv-accent-text)]">
                      {isZh ? '已填入 AI 建议，请检查后点击下方生成预览' : 'AI suggestions filled. Review before generating preview.'}
                    </span>
                    {preAiSnapshot && (
                      <button
                        type="button"
                        data-testid="pl-ai-revert-btn"
                        onClick={handleRevertAISuggestion}
                        className="shrink-0 text-[12px] text-[var(--cv-text-secondary)] underline"
                      >
                        {isZh ? '恢复原值' : 'Revert'}
                      </button>
                    )}
                  </div>
                  {aiSuggestion.blockedClaims && aiSuggestion.blockedClaims.length > 0 && (
                    <div data-testid="pl-ai-blocked-claims" className="text-[12px] text-amber-600 dark:text-amber-300">
                      {isZh
                        ? `已自动拦截未在需求中提供的参数声称（${aiSuggestion.blockedClaims.length} 项），如需展示请手动填写。`
                        : `Blocked ${aiSuggestion.blockedClaims.length} unverified spec claim(s). Add verified specs manually if needed.`}
                    </div>
                  )}
                  {aiSuggestion.missingInfo && aiSuggestion.missingInfo.includes('productImageUrl') && (
                    <div className="text-[12px] text-[var(--cv-text-secondary)]">
                      {isZh ? '提示：请上传产品主图以获得最佳单图展示效果。' : 'Tip: Upload a product image below for single-image showcase.'}
                    </div>
                  )}
                  {aiSuggestion.unsupportedRequests && aiSuggestion.unsupportedRequests.length > 0 && (
                    <div className="text-[12px] text-[var(--cv-text-secondary)]">
                      {aiSuggestion.unsupportedRequests.join('；')}
                    </div>
                  )}
                </div>
              )}
            </div>
          )}
        </div>
      )}

      <div className="grid grid-cols-2 gap-1.5">
        <button
          type="button"
          data-testid="pl-ar-16-9"
          onClick={() => {
            markManualEdit()
            setAspectRatio('16:9')
            setAspectRatioLocked(true)
          }}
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
          onClick={() => {
            markManualEdit()
            setAspectRatio('9:16')
            setAspectRatioLocked(true)
          }}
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
            placeholder={isZh ? '例如：KRONO M1 / 产品名称' : 'e.g. KRONO M1'}
            value={productName}
            onChange={(e) => handleTextFieldChange('productName', e.target.value, productName, setProductName)}
            className="mt-1 w-full rounded-lg border border-[var(--cv-border)] bg-[var(--cv-well)] px-2.5 py-1.5 text-[12px] text-[var(--cv-text)]"
          />
        </label>
        <label className="block text-[12px] text-[var(--cv-text-secondary)]">
          {isZh ? '发布主标题' : 'Launch Headline'}
          <input
            data-testid="pl-input-headline"
            type="text"
            maxLength={28}
            placeholder={isZh ? '例如：光学雕塑 · 真实定格' : 'e.g. Precision Optics'}
            value={launchHeadline}
            onChange={(e) => handleTextFieldChange('launchHeadline', e.target.value, launchHeadline, setLaunchHeadline)}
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
            onChange={(e) => handleTextFieldChange('subtitle', e.target.value, subtitle, setSubtitle)}
            className="mt-1 w-full rounded-lg border border-[var(--cv-border)] bg-[var(--cv-well)] px-2.5 py-1.5 text-[12px] text-[var(--cv-text)]"
          />
        </label>
        <label className="block text-[12px] text-[var(--cv-text-secondary)]">
          {isZh ? '核心卖点（最多 3 项，逗号分隔，留空隐藏）' : 'Highlights (up to 3, comma-separated)'}
          <input
            data-testid="pl-input-features"
            type="text"
            value={featuresText}
            onChange={(e) => handleTextFieldChange('features', e.target.value, featuresText, setFeaturesText)}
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
            onChange={(e) => handleTextFieldChange('ctaText', e.target.value, ctaText, setCtaText)}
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
                onClick={() => { markManualEdit(); setProductImageUrl(''); setProductImageName('') }}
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
              onClick={() => { markManualEdit(); setBrandLogoUrl(''); setBrandLogoName('') }}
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
