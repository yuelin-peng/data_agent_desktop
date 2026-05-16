import { useQueryStore } from '../stores/queryStore'

export default function QueryProgress() {
  const { isLoading } = useQueryStore()

  if (!isLoading) return null

  return (
    <div className="fixed bottom-4 right-4 bg-blue-600 text-white px-4 py-2 rounded-lg shadow-lg flex items-center gap-2">
      <div className="animate-spin w-4 h-4 border-2 border-white border-t-transparent rounded-full"></div>
      Processing query...
    </div>
  )
}
