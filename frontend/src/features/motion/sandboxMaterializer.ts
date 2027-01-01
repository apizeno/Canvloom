/**
 * Trusted Host Sandbox Materializer (Q7 M2)
 *
 * Prepares AI-generated or bundled Motion HTML for execution inside a strict
 * `sandbox="allow-scripts"` (opaque null-origin) iframe WITHOUT relaxing StrictCSP
 * and WITHOUT adding `allow-same-origin`.
 *
 * Security invariants:
 *  1. Embeds the three pinned local trusted runtime scripts (GSAP, runtime, primitives).
 *  2. Authorizes local `/api/v1/assets/<id>/content` image inlining STRICTLY against
 *     the server-authoritative `assetManifest` (plus optional legacy host-provided logoUrl).
 *     Generated HTML can NEVER self-authorize asset IDs.
 *  3. Blocks `reference_only` assets and unauthorized/forged asset IDs with explicit diagnostics.
 *  4. Restricts inlined raster assets to static PNG/JPEG/WebP within strict byte budgets.
 */

export interface AuthoritativeAssetManifestEntry {
  assetId: string
  url: string
  mimeType: string
  width?: number
  height?: number
  sha256?: string
  hasAlpha?: boolean
  usageClass: 'production_asset' | 'reference_only' | 'subject_anchor' | string
  originKind?: string
  authorizedForProduction: boolean
  objectId?: string
  label?: string
}

export interface MaterializeError {
  code:
    | 'unauthorized_asset_reference'
    | 'reference_only_production_violation'
    | 'reference_only_inline_copy_violation'
    | 'unsupported_asset_mime'
    | 'asset_too_large'
    | 'asset_fetch_failed'
    | 'asset_sha256_mismatch'
    | 'asset_hash_verification_unavailable'
    | 'unsupported_css_asset_reference'
    | 'external_image_url_forbidden'
  assetId?: string
  detail: string
}

export interface MaterializeResult {
  html: string
  inlinedAssetIds: string[]
  errors: MaterializeError[]
  totalInlinedBytes: number
}

export const TRUSTED_MOTION_SCRIPTS = [
  '/motion/gsap.min.js',
  '/motion/canvloom-runtime.js',
  '/motion/canvloom-primitives.js',
] as const

// M4.5-C1/C2: Optional Three.js & GLTFLoader runtime scripts loaded STRICTLY ON DEMAND only when referenced by HTML.
// Ordinary 2D works never fetch or inline Three.js or GLTFLoader; procedural C1 3D works never load GLTFLoader.
export const OPTIONAL_THREE_SCRIPTS = [
  '/motion/vendor/three/three.min.js',
  '/motion/vendor/three/gltf-loader.min.js',
  '/motion/canvloom-three-bridge.js',
] as const

// Strictly aligned with backend full pixel-decoded raster admission (PNG/JPEG)
// plus M4.5-C2 governed self-contained binary glTF 2.0 (model/gltf-binary) 3D assets.
const SUPPORTED_RASTER_MIMES = new Set(['image/png', 'image/jpeg', 'model/gltf-binary'])
const MAX_SINGLE_ASSET_BYTES = 8 * 1024 * 1024 // 8 MiB per image
const MAX_TOTAL_INLINED_BYTES = 24 * 1024 * 1024 // 24 MiB total per sandbox

async function sha256Hex(buffer: ArrayBuffer): Promise<string> {
  if (typeof crypto !== 'undefined' && crypto.subtle) {
    const digest = await crypto.subtle.digest('SHA-256', buffer)
    return Array.from(new Uint8Array(digest))
      .map((b) => b.toString(16).padStart(2, '0'))
      .join('')
  }
  return ''
}

function extractCssAssetUrls(html: string): string[] {
  const found: string[] = []
  const re = /\burl\(\s*["']?[^)"']*\/api\/v1\/assets\/([a-zA-Z0-9_-]+)\/content[^)"']*["']?\s*\)/gi
  let m: RegExpExecArray | null
  while ((m = re.exec(html)) !== null) {
    if (m[1]) found.push(m[1])
  }
  return found
}

// Bounded in-memory LRU cache keyed by assetId so repeated preview/export skips redundant fetches.
const MAX_CACHE_ENTRIES = 32
const dataUrlCache = new Map<string, { dataUrl: string; bytes: number; mimeType: string }>()

function cacheSet(key: string, val: { dataUrl: string; bytes: number; mimeType: string }) {
  if (dataUrlCache.has(key)) {
    dataUrlCache.delete(key)
  } else if (dataUrlCache.size >= MAX_CACHE_ENTRIES) {
    const oldest = dataUrlCache.keys().next().value
    if (oldest) dataUrlCache.delete(oldest)
  }
  dataUrlCache.set(key, val)
}

function escapeRegExp(value: string): string {
  return value.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
}

function arrayBufferToBase64(buffer: ArrayBuffer): string {
  const bytes = new Uint8Array(buffer)
  const chunkSize = 0x8000
  let binary = ''
  for (let i = 0; i < bytes.length; i += chunkSize) {
    binary += String.fromCharCode(...bytes.subarray(i, i + chunkSize))
  }
  return btoa(binary)
}

function extractReferencedLocalAssetIds(html: string): string[] {
  const ids = new Set<string>()
  const urlRe = /\/api\/v1\/assets\/([a-zA-Z0-9_-]+)\/content/g
  let m: RegExpExecArray | null
  while ((m = urlRe.exec(html)) !== null) {
    if (m[1]) ids.add(m[1])
  }
  const attrRe = /data-cv-asset-id=["']([a-zA-Z0-9_-]+)["']/gi
  while ((m = attrRe.exec(html)) !== null) {
    if (m[1]) ids.add(m[1])
  }
  return Array.from(ids)
}

function extractExternalImgUrls(html: string): string[] {
  const found: string[] = []
  const re = /<(?:img|image)\b[^>]*(?:src|href|xlink:href)=["'](https?:\/\/[^"']+)["']/gi
  let m: RegExpExecArray | null
  while ((m = re.exec(html)) !== null) {
    if (m[1]) found.push(m[1])
  }
  return found
}

export async function materializeSandboxedMotionHtml(
  html: string,
  opts?: {
    assetManifest?: AuthoritativeAssetManifestEntry[] | null
    legacyLogoUrl?: string | null
    signal?: AbortSignal
  },
): Promise<MaterializeResult> {
  if (opts?.signal?.aborted) {
    throw new DOMException('Motion materialization aborted', 'AbortError')
  }

  const origin = window.location.origin
  const errors: MaterializeError[] = []
  const inlinedAssetIds: string[] = []
  let totalInlinedBytes = 0

  // Build authoritative allowlist map from server-issued AssetManifest.
  const manifestById = new Map<string, AuthoritativeAssetManifestEntry>()
  const refOnlyBySha = new Map<string, string>()
  for (const entry of opts?.assetManifest ?? []) {
    const id = String(entry.assetId || '').trim()
    if (id) manifestById.set(id, entry)
    if (entry.usageClass === 'reference_only' && entry.sha256) {
      refOnlyBySha.set(entry.sha256.trim().toLowerCase(), id)
    }
  }

  // P1-16: Intercept direct base64 data URI copies of known reference_only assets by SHA-256.
  if (refOnlyBySha.size > 0 && typeof crypto !== 'undefined' && crypto.subtle) {
    const inlineDataRe = /<(?:img|image)\b[^>]*(?:src|href|xlink:href)=["'](data:image\/[^;]+;base64,([^"']+))["']/gi
    let im: RegExpExecArray | null
    while ((im = inlineDataRe.exec(html)) !== null) {
      const b64 = (im[2] || '').trim()
      if (!b64) continue
      try {
        const bin = atob(b64)
        const bytes = new Uint8Array(bin.length)
        for (let i = 0; i < bin.length; i++) bytes[i] = bin.charCodeAt(i)
        const digest = await crypto.subtle.digest('SHA-256', bytes)
        const hex = Array.from(new Uint8Array(digest))
          .map((b) => b.toString(16).padStart(2, '0'))
          .join('')
        const refId = refOnlyBySha.get(hex)
        if (refId) {
          errors.push({
            code: 'reference_only_inline_copy_violation',
            assetId: refId,
            detail: `Inline data URI matches reference_only asset "${refId}" (sha256=${hex.slice(0, 16)}) and is forbidden in production HTML`,
          })
        }
      } catch {
        // Ignore malformed inline data URIs; they will not match a valid reference_only SHA-256.
      }
    }
  }

  // Optional legacy compatibility: if host explicitly passed a local logoUrl, allow that exact asset ID.
  let legacyLogoAssetId = ''
  if (opts?.legacyLogoUrl) {
    const lm = opts.legacyLogoUrl.match(/\/api\/v1\/assets\/([a-zA-Z0-9_-]+)\/content/)
    if (lm?.[1]) {
      legacyLogoAssetId = lm[1]
      if (!manifestById.has(legacyLogoAssetId)) {
        manifestById.set(legacyLogoAssetId, {
          assetId: legacyLogoAssetId,
          url: `/api/v1/assets/${legacyLogoAssetId}/content`,
          mimeType: 'image/png',
          usageClass: 'production_asset',
          authorizedForProduction: true,
        })
      }
    }
  }

  // Check for forbidden external http(s):// image URLs.
  for (const extUrl of extractExternalImgUrls(html)) {
    errors.push({
      code: 'external_image_url_forbidden',
      detail: `External image URL "${extUrl}" is forbidden under StrictCSP`,
    })
  }

  // Explicitly reject unsupported CSS url(/api/v1/assets/...) references (P1).
  for (const cssAid of extractCssAssetUrls(html)) {
    errors.push({
      code: 'unsupported_css_asset_reference',
      assetId: cssAid,
      detail: `CSS url(/api/v1/assets/${cssAid}/content) is unsupported in M1-M2; bind assets via <img> or SVG <image>`,
    })
  }

  let out = html.replace(/(["'])\/showcase\//g, `$1${origin}/showcase/`)

  // Validate and inline all referenced local assets strictly against the authoritative manifest.
  const referencedIds = extractReferencedLocalAssetIds(out)
  for (const assetId of referencedIds) {
    const entry = manifestById.get(assetId)
    if (!entry) {
      errors.push({
        code: 'unauthorized_asset_reference',
        assetId,
        detail: `Asset "${assetId}" is not authorized in server-authoritative AssetManifest`,
      })
      continue
    }
    if (entry.usageClass === 'reference_only' || !entry.authorizedForProduction) {
      errors.push({
        code: 'reference_only_production_violation',
        assetId,
        detail: `Asset "${assetId}" (usageClass=${entry.usageClass}) is forbidden in production HTML`,
      })
      continue
    }

    const cacheKey = `${assetId}:${entry.sha256 || 'unhashed'}`
    let cached = dataUrlCache.get(cacheKey)
    if (!cached) {
      const fetchUrl = `${origin}/api/v1/assets/${assetId}/content`
      try {
        const resp = await fetch(fetchUrl, {
          credentials: 'same-origin',
          signal: opts?.signal,
        })
        if (!resp.ok) {
          errors.push({
            code: 'asset_fetch_failed',
            assetId,
            detail: `Failed to fetch authorized asset "${assetId}" (HTTP ${resp.status})`,
          })
          continue
        }
        const rawMime = (resp.headers.get('Content-Type') || entry.mimeType || '')
          .split(';')[0]
          .trim()
          .toLowerCase()
        if (!SUPPORTED_RASTER_MIMES.has(rawMime)) {
          errors.push({
            code: 'unsupported_asset_mime',
            assetId,
            detail: `Unsupported raster MIME "${rawMime}" for asset "${assetId}" (supported: PNG/JPEG)`,
          })
          continue
        }
        const buf = await resp.arrayBuffer()
        if (buf.byteLength === 0) {
          errors.push({
            code: 'asset_fetch_failed',
            assetId,
            detail: `Asset "${assetId}" returned empty response body`,
          })
          continue
        }
        if (buf.byteLength > MAX_SINGLE_ASSET_BYTES) {
          errors.push({
            code: 'asset_too_large',
            assetId,
            detail: `Asset "${assetId}" (${buf.byteLength} bytes) exceeds 8 MiB single-asset limit`,
          })
          continue
        }
        // Verify SHA-256 content digest against server-authoritative manifest when present (P1-5 & P1-09).
        // Fail-closed: if crypto.subtle is unavailable, NEVER silently claim hash verification succeeded.
        if (entry.sha256) {
          const actualHash = await sha256Hex(buf)
          if (!actualHash) {
            errors.push({
              code: 'asset_hash_verification_unavailable',
              assetId,
              detail: `Asset "${assetId}" requires SHA-256 verification but WebCrypto crypto.subtle is unavailable in this context`,
            })
            continue
          }
          if (actualHash.toLowerCase() !== entry.sha256.toLowerCase()) {
            errors.push({
              code: 'asset_sha256_mismatch',
              assetId,
              detail: `Asset "${assetId}" SHA-256 mismatch (expected ${entry.sha256.slice(0, 12)}, got ${actualHash.slice(0, 12)})`,
            })
            continue
          }
        }
        const dataUrl = `data:${rawMime};base64,${arrayBufferToBase64(buf)}`
        cached = { dataUrl, bytes: buf.byteLength, mimeType: rawMime }
        cacheSet(cacheKey, cached)
      } catch (err) {
        if (opts?.signal?.aborted) throw err
        errors.push({
          code: 'asset_fetch_failed',
          assetId,
          detail: `Asset "${assetId}" fetch error: ${err instanceof Error ? err.message : String(err)}`,
        })
        continue
      }
    }

    if (totalInlinedBytes + cached.bytes > MAX_TOTAL_INLINED_BYTES) {
      errors.push({
        code: 'asset_too_large',
        assetId,
        detail: `Total inlined asset memory exceeds 24 MiB ceiling when adding "${assetId}"`,
      })
      continue
    }
    totalInlinedBytes += cached.bytes
    inlinedAssetIds.push(assetId)

    // Replace both relative and origin-prefixed references for this exact authorized asset ID.
    const assetPathPattern = new RegExp(
      `(?:${escapeRegExp(origin)})?/api/v1/assets/${escapeRegExp(assetId)}/content(?:\\?[^"'\\s)]*)?`,
      'g',
    )
    out = out.replace(assetPathPattern, () => cached.dataUrl)
  }

  // Embed the three pinned local trusted runtime scripts (keeps StrictCSP + sandbox="allow-scripts").
  // Plus on-demand Three.js scripts and local trusted modular template scripts (/motion/templates/*.js)
  // ONLY when explicitly referenced by the HTML (0 overhead for 2D works).
  const neededScripts: string[] = [...TRUSTED_MOTION_SCRIPTS]
  for (const optPath of OPTIONAL_THREE_SCRIPTS) {
    const optTag = new RegExp(
      `<script\\b[^>]*\\bsrc=["'](?:${escapeRegExp(origin)})?${escapeRegExp(optPath)}["'][^>]*>\\s*<\\/script>`,
      'i',
    )
    if (optTag.test(out)) {
      neededScripts.push(optPath)
    }
  }
  const tplScriptRe = new RegExp(
    `<script\\b[^>]*\\bsrc=["'](?:${escapeRegExp(origin)})?(\\/motion\\/templates\\/[a-zA-Z0-9_\\/-]+\\.js)["'][^>]*>\\s*<\\/script>`,
    'gi',
  )
  let tplMatch: RegExpExecArray | null
  while ((tplMatch = tplScriptRe.exec(out)) !== null) {
    const p = tplMatch[1]
    if (p && !p.includes('..') && !neededScripts.includes(p)) {
      neededScripts.push(p)
    }
  }
  const scripts = await Promise.all(
    neededScripts.map(async (path) => {
      const response = await fetch(`${origin}${path}`, {
        credentials: 'same-origin',
        signal: opts?.signal,
      })
      if (!response.ok) {
        throw new Error(`Unable to load trusted motion runtime ${path} (${response.status})`)
      }
      return { path, source: await response.text() }
    }),
  )

  for (const { path, source } of scripts) {
    if (/<\/script/i.test(source)) {
      throw new Error(`Trusted motion runtime contains an unsafe script terminator: ${path}`)
    }
    const filename = path.slice(path.lastIndexOf('/') + 1)
    const scriptTag = new RegExp(
      `<script\\b[^>]*\\bsrc=["'](?:${escapeRegExp(origin)})?${escapeRegExp(path)}["'][^>]*>\\s*<\\/script>`,
      'gi',
    )
    const inlineTag = `<script data-canvloom-trusted="${filename}">\n${source}\n</script>`
    if (scriptTag.test(out)) {
      out = out.replace(scriptTag, () => inlineTag)
    } else {
      out = out.includes('</head>')
        ? out.replace('</head>', () => `${inlineTag}\n</head>`)
        : `${inlineTag}\n${out}`
    }
  }

  return {
    html: out,
    inlinedAssetIds,
    errors,
    totalInlinedBytes,
  }
}
