import React from 'react'
import { ShieldAlert } from 'lucide-react'

interface SecurityViolationCardProps {
  code: number
  message: string
  detail?: string
  sql?: string
}

export const SecurityViolationCard: React.FC<SecurityViolationCardProps> = ({
  code,
  message,
  detail,
  sql
}) => {
  return (
    <div className="rounded-xl border border-red-200 bg-red-50 p-4">
      <div className="flex items-start gap-3">
        <div className="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg bg-red-100">
          <ShieldAlert size={18} className="text-red-600" />
        </div>
        <div className="flex-1 space-y-2">
          <div>
            <h4 className="text-sm font-semibold text-red-800">Security Violation</h4>
            <p className="text-xs text-red-600">Code: {code}</p>
          </div>
          <p className="text-sm text-red-700">{message}</p>
          {detail && (
            <p className="text-xs text-red-500">{detail}</p>
          )}
          {sql && (
            <div className="mt-2 rounded-lg bg-red-100/50 p-2">
              <p className="text-[11px] font-medium uppercase tracking-wide text-red-400">Blocked Query</p>
              <code className="mt-1 block text-xs text-red-700 font-mono">{sql}</code>
            </div>
          )}
        </div>
      </div>
    </div>
  )
}
