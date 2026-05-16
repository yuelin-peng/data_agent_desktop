import { useState } from 'react'
import { useKnowledgeStore } from '../stores/knowledgeStore'

export default function DocumentUpload() {
  const { documents, addDocument } = useKnowledgeStore()
  const [content, setContent] = useState('')
  const [filename, setFilename] = useState('')

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault()
    addDocument({ id: Date.now().toString(), filename, content })
    setContent('')
    setFilename('')
  }

  return (
    <div className="p-6">
      <h2 className="text-xl font-bold mb-4">Knowledge Documents</h2>
      
      <form onSubmit={handleSubmit} className="mb-6 space-y-4">
        <input
          type="text"
          placeholder="Document Name"
          value={filename}
          onChange={(e) => setFilename(e.target.value)}
          className="w-full border rounded px-3 py-2"
        />
        <textarea
          placeholder="Paste business rules or documentation here..."
          value={content}
          onChange={(e) => setContent(e.target.value)}
          rows={6}
          className="w-full border rounded px-3 py-2"
        />
        <button type="submit" className="bg-blue-600 text-white px-4 py-2 rounded hover:bg-blue-700">
          Upload Document
        </button>
      </form>

      <div className="space-y-2">
        {documents.map((doc) => (
          <div key={doc.id} className="border rounded p-3">
            <div className="font-medium">{doc.filename}</div>
          </div>
        ))}
      </div>
    </div>
  )
}
