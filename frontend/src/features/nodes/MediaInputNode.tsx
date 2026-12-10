import { memo, useRef, useState } from 'react'
import { Handle, Position, type NodeProps } from '@xyflow/react'
import { useQueryClient } from '@tanstack/react-query'
import { ImageUp, Loader2, Maximize2, Upload } from 'lucide-react'
import { uploadAsset } from '../../api/client'
import { useT } from '../../i18n'
import {
  useCanvasStore,
  type CanvloomNode,
  type MediaInputNodeData,
} from '../canvas/store'

export const MediaInputNode = memo(function MediaInputNode({
  id,
  data,
  selected,
}: NodeProps<CanvloomNode>) {
  const t = useT()
  const nodeData = data as MediaInputNodeData
  const updateNodeData = useCanvasStore((s) => s.updateNodeData)
  const openLightbox = useCanvasStore((s) => s.openLightbox)
  const queryClient = useQueryClient()
  const inputRef = useRef<HTMLInputElement>(null)
  const [uploading, setUploading] = useState(false)
  const [dragOver, setDragOver] = useState(false)
  const [errMsg, setErrMsg] = useState('')

  const handleFile = async (file: File) => {
    if (!file.type.startsWith('image/')) {
      setErrMsg(t('node.imageOnlyErr'))
      return
    }
    setErrMsg('')
    setUploading(true)
    try {
      const asset = await uploadAsset(file)
      updateNodeData(id, {
        assetId: asset.id,
        assetUrl: asset.url,
        fileName: asset.fileName,
        mimeType: asset.mimeType,
        label: nodeData.label || asset.fileName,
      })
      void queryClient.invalidateQueries({ queryKey: ['assets'] })
    } catch (err) {
      setErrMsg((err as Error).message || 'Upload failed')
    } finally {
      setUploading(false)
    }
  }

  return (
    <div
      className={`group w-[264px] rounded-2xl border bg-[var(--cv-card)] shadow-sm transition ${
        selected
          ? 'border-teal-500 ring-2 ring-teal-500/20'
          : 'border-[var(--cv-border)] hover:border-[var(--cv-text-muted)]'
      }`}
      onDragOver={(e) => {
        if (e.dataTransfer.types.includes('Files')) {
          e.preventDefault()
          e.stopPropagation()
          setDragOver(true)
        }
      }}
      onDragLeave={(e) => {
        e.stopPropagation()
        setDragOver(false)
      }}
      onDrop={(e) => {
        const files = e.dataTransfer.files
        if (files && files.length > 0) {
          e.preventDefault()
          e.stopPropagation()
          setDragOver(false)
          void handleFile(files[0])
        }
      }}
    >
      <input
        ref={inputRef}
        type="file"
        accept="image/*"
        className="hidden"
        onChange={(e) => {
          const f = e.target.files?.[0]
          if (f) void handleFile(f)
          e.target.value = ''
        }}
      />

      {/* Minimal Header */}
      <div className="flex items-center justify-between gap-2 px-3 py-2.5">
        <div className="flex min-w-0 items-center gap-2">
          <ImageUp className="h-3.5 w-3.5 shrink-0 text-teal-500" />
          <span className="truncate text-xs font-medium text-[var(--cv-text)]">
            {nodeData.label || t('node.mediaInputDefault')}
          </span>
        </div>

        <button
          type="button"
          disabled={uploading}
          onClick={(e) => {
            e.stopPropagation()
            inputRef.current?.click()
          }}
          title={t('node.uploadRefImage')}
          className="inline-flex h-6 w-6 shrink-0 items-center justify-center rounded-full bg-teal-500/15 text-teal-500 transition hover:bg-teal-500/25 disabled:opacity-60"
        >
          {uploading ? (
            <Loader2 className="h-3 w-3 animate-spin" />
          ) : (
            <Upload className="h-3 w-3" />
          )}
        </button>
      </div>

      {/* Media Preview or Upload Dropzone */}
      <div className="px-2 pb-2">
        {errMsg && (
          <p className="mb-1.5 rounded-xl bg-rose-500/10 px-2.5 py-1.5 text-[11px] leading-snug text-rose-500">
            {errMsg}
          </p>
        )}
        {nodeData.assetUrl ? (
          <div className="relative overflow-hidden rounded-xl bg-[var(--cv-well)]">
            <img
              src={nodeData.assetUrl}
              alt={nodeData.label || 'Reference image'}
              onClick={(e) => {
                e.stopPropagation()
                openLightbox({
                  type: 'image',
                  url: nodeData.assetUrl!,
                  title: nodeData.label || t('node.mediaInputDefault'),
                  fileName: nodeData.fileName || nodeData.label || 'reference.png',
                })
              }}
              className="max-h-56 w-full cursor-zoom-in object-cover"
              loading="lazy"
            />
            <div className="absolute right-2 top-2 flex items-center gap-1 opacity-0 transition group-hover:opacity-100">
              <button
                type="button"
                onClick={(e) => {
                  e.stopPropagation()
                  openLightbox({
                    type: 'image',
                    url: nodeData.assetUrl!,
                    title: nodeData.label || t('node.mediaInputDefault'),
                    fileName: nodeData.fileName || nodeData.label || 'reference.png',
                  })
                }}
                title={t('lightbox.preview')}
                className="inline-flex h-7 w-7 items-center justify-center rounded-full bg-black/55 text-white backdrop-blur-sm transition hover:bg-black/75"
              >
                <Maximize2 className="h-3.5 w-3.5" />
              </button>
              <button
                type="button"
                onClick={(e) => {
                  e.stopPropagation()
                  inputRef.current?.click()
                }}
                title={t('node.replaceRefImage')}
                className="inline-flex h-7 w-7 items-center justify-center rounded-full bg-black/55 text-white backdrop-blur-sm transition hover:bg-black/75"
              >
                <Upload className="h-3.5 w-3.5" />
              </button>
            </div>
          </div>
        ) : (
          <button
            type="button"
            disabled={uploading}
            onClick={(e) => {
              e.stopPropagation()
              inputRef.current?.click()
            }}
            className={`flex h-32 w-full flex-col items-center justify-center gap-1.5 rounded-xl border border-dashed text-[var(--cv-text-muted)] transition ${
              dragOver
                ? 'border-teal-500 bg-teal-500/10 text-teal-500'
                : 'border-[var(--cv-border)] bg-[var(--cv-well)] hover:border-teal-500/60 hover:text-[var(--cv-text)]'
            }`}
          >
            {uploading ? (
              <Loader2 className="h-5 w-5 animate-spin text-teal-500" />
            ) : (
              <>
                <ImageUp className="h-5 w-5 opacity-60" />
                <span className="text-[11px]">{t('node.dropOrClickImage')}</span>
              </>
            )}
          </button>
        )}
      </div>

      <Handle
        type="source"
        position={Position.Right}
        className="!h-2.5 !w-2.5 !border-2 !border-[var(--cv-card)] !bg-teal-500"
      />
    </div>
  )
})
