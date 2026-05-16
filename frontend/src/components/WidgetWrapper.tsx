export default function WidgetWrapper({ children }: { children?: React.ReactNode }) {
  return (
    <div className="bg-white rounded-lg shadow border p-4">
      {children || <span className="text-gray-400">Widget</span>}
    </div>
  )
}
