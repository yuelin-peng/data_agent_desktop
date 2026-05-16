import { useState } from 'react'

export default function ExportDialog() {
  const [isOpen, setIsOpen] = useState(false)

  if (!isOpen) {
    return (
      <button
        onClick={() => setIsOpen(true)}
        className="text-sm text-blue-600 hover:underline"
      >
        Export
      </button>
    )
  }

  return (
    <div className="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center z-50">
      <div className="bg-white rounded-lg shadow-lg p-6 w-96">
        <h3 className="text-lg font-medium mb-4">Export</h3>
        <div className="space-y-2">
          <button className="w-full text-left px-4 py-2 rounded hover:bg-gray-100">
            Export as PNG
          </button>
          <button className="w-full text-left px-4 py-2 rounded hover:bg-gray-100">
            Export as SVG
          </button>
          <button className="w-full text-left px-4 py-2 rounded hover:bg-gray-100">
            Export as PDF
          </button>
        </div>
        <button
          onClick={() => setIsOpen(false)}
          className="mt-4 w-full bg-gray-100 text-gray-700 px-4 py-2 rounded hover:bg-gray-200"
        >
          Cancel
        </button>
      </div>
    </div>
  )
}
