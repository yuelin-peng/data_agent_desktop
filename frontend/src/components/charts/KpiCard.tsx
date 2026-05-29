import React from 'react'

interface KpiCardProps {
  data: Array<{ [key: string]: any }>
  valueKey: string
  title?: string
}

export const KpiCard: React.FC<KpiCardProps> = ({ data, valueKey, title }) => {
  const value = data.length > 0 ? data[0][valueKey] : null

  return (
    <div className="flex flex-col items-center justify-center h-full">
      {title && <div className="text-sm text-gray-500 dark:text-gray-400 mb-2">{title}</div>}
      <div className="text-4xl font-bold text-gray-800 dark:text-gray-200">
        {value !== null && value !== undefined ? String(value) : '—'}
      </div>
    </div>
  )
}

export default KpiCard
