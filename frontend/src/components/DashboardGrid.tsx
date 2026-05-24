export default function DashboardGrid() {
  return (
    <div className="grid grid-cols-12 gap-4 p-4">
      <div className="col-span-12 flex items-center justify-center bg-gray-50 border rounded p-4 min-h-[200px] text-gray-400 text-sm">
        No dashboard widgets configured. Add widgets from the query results.
      </div>
    </div>
  )
}
