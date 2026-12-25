import { useCallback, useEffect, useState } from 'react'
import { Download, FolderSearch, Loader2, Power, Trash2, XCircle } from 'lucide-react'
import {
  cancelBlenderInstallApi,
  configureBlenderExtensionApi,
  detectBlenderExtensionApi,
  getBlenderExtensionApi,
  startBlenderInstallApi,
  uninstallManagedBlenderApi,
  type BlenderExtensionStatus,
} from '../../api/client'
import { useI18nStore } from '../../i18n'

/**
 * M5 Progressive Optional Extension Management Panel (Blender External 3D Asset Worker).
 * - Strictly respects P0-26 host-admin boundary (never auto-downloads or auto-installs).
 * - Clearly distinguishes managed extension installs vs external user installs.
 * - Uninstall can ONLY remove Canvloom-managed extension files.
 * - Shows explicit administrator guidance on Docker/remote/unsupported deployments.
 */
export function BlenderExtensionPanel() {
  const locale = useI18nStore((s) => s.locale)
  const zh = locale === 'zh'

  const [status, setStatus] = useState<BlenderExtensionStatus | null>(null)
  const [loading, setLoading] = useState(false)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [customPath, setCustomPath] = useState('')
  const [installConfirmed, setInstallConfirmed] = useState(false)

  const refresh = useCallback(async () => {
    setLoading(true)
    setError(null)
    try {
      const st = await getBlenderExtensionApi()
      setStatus(st)
      if (st.executablePath && !customPath) {
        setCustomPath(st.executablePath)
      }
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e))
    } finally {
      setLoading(false)
    }
  }, [customPath])

  useEffect(() => {
    void refresh()
  }, []) // eslint-disable-line react-hooks/exhaustive-deps

  // Poll install progress while downloading/verifying/extracting.
  const progStatus = status?.installProgress?.status ?? 'idle'
  const isInstalling =
    progStatus === 'downloading' || progStatus === 'verifying' || progStatus === 'extracting'

  useEffect(() => {
    if (!isInstalling) return
    const timer = window.setInterval(() => {
      void getBlenderExtensionApi()
        .then((st) => setStatus(st))
        .catch(() => {})
    }, 1500)
    return () => window.clearInterval(timer)
  }, [isInstalling])

  const handleDetect = async () => {
    setBusy(true)
    setError(null)
    try {
      const st = await detectBlenderExtensionApi(customPath.trim() || undefined)
      setStatus(st)
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e))
    } finally {
      setBusy(false)
    }
  }

  const handleToggleEnabled = async () => {
    if (!status) return
    setBusy(true)
    setError(null)
    try {
      const st = await configureBlenderExtensionApi({ enabled: !status.enabled })
      setStatus(st)
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e))
    } finally {
      setBusy(false)
    }
  }

  const handleSaveTrustedPath = async () => {
    if (!customPath.trim()) return
    setBusy(true)
    setError(null)
    try {
      const st = await configureBlenderExtensionApi({ executablePath: customPath.trim() })
      setStatus(st)
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e))
    } finally {
      setBusy(false)
    }
  }

  const handleStartInstall = async () => {
    if (!installConfirmed) return
    setBusy(true)
    setError(null)
    try {
      const res = await startBlenderInstallApi(true)
      setStatus(res.status)
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e))
    } finally {
      setBusy(false)
    }
  }

  const handleCancelInstall = async () => {
    setBusy(true)
    setError(null)
    try {
      await cancelBlenderInstallApi()
      await refresh()
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e))
    } finally {
      setBusy(false)
    }
  }

  const handleUninstallManaged = async () => {
    setBusy(true)
    setError(null)
    try {
      const st = await uninstallManagedBlenderApi()
      setStatus(st)
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e))
    } finally {
      setBusy(false)
    }
  }

  const spec = status?.officialInstallSpec
  const dep = status?.deployment

  return (
    <div
      data-testid="blender-extension-panel"
      className="mt-1.5 space-y-2 rounded-lg border border-[var(--cv-border)] bg-[var(--cv-panel)] p-2 text-[10px] text-[var(--cv-text-secondary)]"
    >
      <div className="flex items-center justify-between gap-1">
        <span className="font-semibold text-[var(--cv-text-primary)]">
          {zh ? 'Blender 外部可选三维扩展' : 'Blender Optional 3D Extension'}
        </span>
        <span
          data-testid="blender-status-badge"
          className={`rounded px-1.5 py-0.5 text-[9px] font-medium ${
            status?.available
              ? 'bg-emerald-500/15 text-emerald-400'
              : 'bg-[var(--cv-well)] text-[var(--cv-text-muted)]'
          }`}
        >
          {loading
            ? zh
              ? '检测中…'
              : 'Checking…'
            : status?.available
              ? zh
                ? `已就绪 · v${status.version}`
                : `Ready · v${status.version}`
              : !status?.hostAdminAuthorized
                ? zh
                  ? '需主机管理员授权'
                  : 'Host Admin Required'
                : zh
                  ? '未安装（普通 2D 无需安装）'
                  : 'Not Installed (Optional)'}
        </span>
      </div>

      {status && (
        <div className="space-y-1 text-[9px] text-[var(--cv-text-muted)]">
          <div className="flex flex-wrap gap-x-2 gap-y-0.5">
            <span>
              {zh ? '部署模式：' : 'Deployment: '}
              <code className="text-[var(--cv-text-secondary)]">{dep?.mode || 'unknown'}</code>
            </span>
            {status.installed && (
              <span>
                {zh ? '来源：' : 'Origin: '}
                <strong className="text-[var(--cv-text-secondary)]">
                  {status.managedInstall
                    ? zh
                      ? 'Canvloom 托管扩展目录'
                      : 'Canvloom Managed Dir'
                    : zh
                      ? '外部已有安装（卸载受保护）'
                      : 'External Install (Protected)'}
                </strong>
              </span>
            )}
          </div>

          {!status.hostAdminAuthorized && dep?.adminGuidance && (
            <div
              data-testid="blender-admin-guidance"
              className="rounded border border-amber-500/30 bg-amber-500/10 p-1.5 text-[9px] text-amber-300"
            >
              {dep.adminGuidance}
            </div>
          )}

          {status.hostAdminAuthorized && (
            <>
              <div className="flex items-center gap-1 pt-0.5">
                <input
                  type="text"
                  data-testid="blender-path-input"
                  value={customPath}
                  onChange={(e) => setCustomPath(e.target.value)}
                  placeholder={
                    zh
                      ? '受信任本地 blender 可执行文件路径（可选）'
                      : 'Trusted local blender executable path (optional)'
                  }
                  className="min-w-0 flex-1 rounded border border-[var(--cv-border)] bg-[var(--cv-well)] px-1.5 py-0.5 text-[9px] text-[var(--cv-text-primary)]"
                />
                <button
                  type="button"
                  data-testid="blender-detect-btn"
                  disabled={busy}
                  onClick={() => void handleDetect()}
                  className="inline-flex items-center gap-0.5 rounded border border-[var(--cv-border)] bg-[var(--cv-well)] px-1.5 py-0.5 text-[9px] hover:border-[var(--cv-accent)] disabled:opacity-50"
                >
                  <FolderSearch className="h-2.5 w-2.5" />
                  {zh ? '检测' : 'Detect'}
                </button>
                {customPath.trim() && (
                  <button
                    type="button"
                    data-testid="blender-save-path-btn"
                    disabled={busy}
                    onClick={() => void handleSaveTrustedPath()}
                    className="rounded border border-[var(--cv-border)] bg-[var(--cv-well)] px-1.5 py-0.5 text-[9px] hover:border-[var(--cv-accent)] disabled:opacity-50"
                  >
                    {zh ? '保存路径' : 'Save'}
                  </button>
                )}
              </div>

              {dep?.onlineInstallSupported ? (
                <div className="space-y-1 rounded border border-[var(--cv-border)] bg-[var(--cv-well)] p-1.5">
                  <div className="text-[9px] text-[var(--cv-text-secondary)]">
                    {zh
                      ? `官方推荐：Blender ${spec?.recommendedVersion}（下载约 ${spec?.expectedDownloadMb} MB，解压占用约 ${spec?.expectedDiskMb} MB，强制 SHA-256 校验，仅安装至隔离目录，不修改系统 PATH）`
                      : `Official: Blender ${spec?.recommendedVersion} (~${spec?.expectedDownloadMb} MB download, ~${spec?.expectedDiskMb} MB disk, SHA-256 verified into isolated dir, no PATH change)`}
                  </div>
                  <label className="flex cursor-pointer items-center gap-1.5 text-[9px]">
                    <input
                      type="checkbox"
                      data-testid="blender-install-confirm-checkbox"
                      checked={installConfirmed}
                      onChange={(e) => setInstallConfirmed(e.target.checked)}
                      className="h-3 w-3 accent-[var(--cv-accent)]"
                    />
                    <span>
                      {zh
                        ? '我确认从 blender.org 官方下载并安装到本机隔离扩展目录'
                        : 'I confirm downloading official Blender from blender.org into local managed dir'}
                    </span>
                  </label>
                  <div className="flex flex-wrap items-center gap-1">
                    {!isInstalling ? (
                      <button
                        type="button"
                        data-testid="blender-install-btn"
                        disabled={busy || !installConfirmed}
                        onClick={() => void handleStartInstall()}
                        className="inline-flex items-center gap-1 rounded bg-[var(--cv-accent)] px-2 py-0.5 text-[9px] font-semibold text-[var(--cv-accent-fg)] disabled:opacity-40"
                      >
                        <Download className="h-2.5 w-2.5" />
                        {zh ? '下载并安装 Blender' : 'Download & Install Blender'}
                      </button>
                    ) : (
                      <button
                        type="button"
                        data-testid="blender-cancel-install-btn"
                        disabled={busy}
                        onClick={() => void handleCancelInstall()}
                        className="inline-flex items-center gap-1 rounded border border-red-500/40 bg-red-500/10 px-2 py-0.5 text-[9px] text-red-300"
                      >
                        <XCircle className="h-2.5 w-2.5" />
                        {zh ? '取消下载' : 'Cancel'}
                      </button>
                    )}

                    <button
                      type="button"
                      data-testid="blender-toggle-enabled-btn"
                      disabled={busy}
                      onClick={() => void handleToggleEnabled()}
                      className="inline-flex items-center gap-1 rounded border border-[var(--cv-border)] px-1.5 py-0.5 text-[9px] hover:border-[var(--cv-accent)]"
                    >
                      <Power className="h-2.5 w-2.5" />
                      {status.enabled ? (zh ? '禁用扩展' : 'Disable') : zh ? '启用扩展' : 'Enable'}
                    </button>

                    {status.installed && status.managedInstall && (
                      <button
                        type="button"
                        data-testid="blender-uninstall-btn"
                        disabled={busy || isInstalling}
                        onClick={() => void handleUninstallManaged()}
                        className="inline-flex items-center gap-1 rounded border border-red-500/30 px-1.5 py-0.5 text-[9px] text-red-300 hover:bg-red-500/10 disabled:opacity-40"
                      >
                        <Trash2 className="h-2.5 w-2.5" />
                        {zh ? '卸载托管副本' : 'Uninstall Managed'}
                      </button>
                    )}
                  </div>

                  {(isInstalling || progStatus === 'failed' || progStatus === 'canceled') && (
                    <div data-testid="blender-install-progress" className="space-y-0.5 pt-0.5">
                      <div className="flex items-center justify-between text-[9px]">
                        <span className="inline-flex items-center gap-1">
                          {isInstalling && <Loader2 className="h-2.5 w-2.5 animate-spin" />}
                          {progStatus}
                        </span>
                        <span>{status.installProgress.progressPct}%</span>
                      </div>
                      <div className="h-1 w-full overflow-hidden rounded bg-[var(--cv-border)]">
                        <div
                          className="h-full bg-[var(--cv-accent)] transition-all"
                          style={{ width: `${Math.min(100, Math.max(0, status.installProgress.progressPct))}%` }}
                        />
                      </div>
                      {status.installProgress.error && (
                        <div className="text-[9px] text-red-400">{status.installProgress.error}</div>
                      )}
                    </div>
                  )}
                </div>
              ) : (
                <div className="rounded border border-[var(--cv-border)] bg-[var(--cv-well)] p-1.5 text-[9px]">
                  {dep?.adminGuidance}
                </div>
              )}
            </>
          )}
        </div>
      )}

      {error && (
        <div data-testid="blender-extension-error" className="rounded border border-red-500/30 bg-red-500/10 p-1 text-[9px] text-red-400">
          {error}
        </div>
      )}
    </div>
  )
}
