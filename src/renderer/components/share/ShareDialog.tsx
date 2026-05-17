import React, { useState } from 'react'
import { Download, Copy, X } from 'lucide-react'
import { Button } from '../ui/Button'
import { Modal } from '../ui/Modal'

interface ShareDialogProps {
  isOpen: boolean
  onClose: () => void
  elementSelector: string
}

export const ShareDialog: React.FC<ShareDialogProps> = ({ isOpen, onClose, elementSelector }) => {
  const [mode, setMode] = useState<'viewport' | 'fullpage'>('viewport')
  const [includeWatermark, setIncludeWatermark] = useState(true)
  const [format, setFormat] = useState<'png' | 'jpeg'>('png')
  const [isGenerating, setIsGenerating] = useState(false)

  const handleCapture = async () => {
    setIsGenerating(true)
    try {
      const result = await window.electron.share.captureImage({
        elementSelector,
        mode,
        style: {
          padding: 24,
          gradient: 'linear-gradient(135deg, #667eea 0%, #764ba2 100%)',
          shadow: '0 25px 50px -12px rgba(0, 0, 0, 0.25)',
          borderRadius: 16
        },
        includeWatermark,
        format
      })

      const blob = new Blob([result.blob as unknown as BlobPart], { type: `image/${format}` })
      const arrayBuffer = await blob.arrayBuffer()
      const uint8Array = new Uint8Array(arrayBuffer)

      await window.electron.share.copyToClipboard(uint8Array)
    } catch (err) {
      console.error('Share failed:', err)
    } finally {
      setIsGenerating(false)
    }
  }

  const handleSave = async () => {
    setIsGenerating(true)
    try {
      const result = await window.electron.share.captureImage({
        elementSelector,
        mode,
        style: {
          padding: 24,
          gradient: 'linear-gradient(135deg, #667eea 0%, #764ba2 100%)',
          shadow: '0 25px 50px -12px rgba(0, 0, 0, 0.25)',
          borderRadius: 16
        },
        includeWatermark,
        format
      })

      const blob = new Blob([result.blob as unknown as BlobPart], { type: `image/${format}` })
      const arrayBuffer = await blob.arrayBuffer()
      const uint8Array = new Uint8Array(arrayBuffer)

      await window.electron.share.saveToFile(uint8Array, format)
    } catch (err) {
      console.error('Save failed:', err)
    } finally {
      setIsGenerating(false)
    }
  }

  return (
    <Modal isOpen={isOpen} onClose={onClose} title="Share as Image">
      <div className="space-y-4">
        <div>
          <label className="mb-2 block text-sm font-medium text-slate-700">Capture Mode</label>
          <div className="flex gap-2">
            <Button
              variant={mode === 'viewport' ? 'primary' : 'secondary'}
              size="sm"
              onClick={() => setMode('viewport')}
            >
              Viewport
            </Button>
            <Button
              variant={mode === 'fullpage' ? 'primary' : 'secondary'}
              size="sm"
              onClick={() => setMode('fullpage')}
            >
              Full Page
            </Button>
          </div>
        </div>

        <div>
          <label className="mb-2 block text-sm font-medium text-slate-700">Format</label>
          <div className="flex gap-2">
            <Button
              variant={format === 'png' ? 'primary' : 'secondary'}
              size="sm"
              onClick={() => setFormat('png')}
            >
              PNG
            </Button>
            <Button
              variant={format === 'jpeg' ? 'primary' : 'secondary'}
              size="sm"
              onClick={() => setFormat('jpeg')}
            >
              JPEG
            </Button>
          </div>
        </div>

        <div className="flex items-center gap-2">
          <input
            type="checkbox"
            id="watermark"
            checked={includeWatermark}
            onChange={e => setIncludeWatermark(e.target.checked)}
            className="h-4 w-4 rounded border-slate-300 text-primary-600 focus:ring-primary-600"
          />
          <label htmlFor="watermark" className="text-sm text-slate-700">
            Include brand watermark
          </label>
        </div>

        <div className="flex justify-end gap-2 pt-2">
          <Button variant="secondary" onClick={onClose}>
            <X size={14} className="mr-2" />
            Cancel
          </Button>
          <Button onClick={handleCapture} disabled={isGenerating}>
            <Copy size={14} className="mr-2" />
            {isGenerating ? 'Generating...' : 'Copy to Clipboard'}
          </Button>
          <Button onClick={handleSave} disabled={isGenerating}>
            <Download size={14} className="mr-2" />
            {isGenerating ? 'Generating...' : 'Save to File'}
          </Button>
        </div>
      </div>
    </Modal>
  )
}
