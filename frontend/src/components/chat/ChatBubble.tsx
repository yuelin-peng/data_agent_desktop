import React from 'react'
import { User, Bot } from 'lucide-react'
import { ChatMessageType } from '../../types/text2sql'

interface ChatBubbleProps {
  message: ChatMessageType
}

export const ChatBubble: React.FC<ChatBubbleProps> = ({ message }) => {
  const isUser = message.role === 'user'

  const formatContent = (content: string) => {
    return content
      .replace(/\*\*(.*?)\*\*/g, '<strong class="font-semibold">$1</strong>')
      .replace(/\*(.*?)\*/g, '<em>$1</em>')
      .replace(/`([^`]+)`/g, '<code class="rounded-md bg-slate-100 px-1.5 py-0.5 text-sm font-mono text-primary-700">$1</code>')
      .replace(/\n/g, '<br />')
  }

  return (
    <div className={`flex gap-3 ${isUser ? 'flex-row-reverse' : 'flex-row'}`}>
      <div
        className={`flex h-9 w-9 shrink-0 items-center justify-center rounded-2xl ${
          isUser
            ? 'bg-gradient-to-br from-primary-500 to-primary-700 shadow-soft'
            : 'bg-slate-100'
        }`}
      >
        {isUser ? (
          <User size={16} className="text-white" />
        ) : (
          <Bot size={16} className="text-slate-500" />
        )}
      </div>
      <div className="flex max-w-[80%] flex-col gap-1">
        <div
          className={`rounded-2xl px-5 py-3.5 ${
            isUser
              ? 'bg-primary-600 text-white shadow-soft'
              : 'bg-white text-slate-800 shadow-card'
          }`}
        >
          <div
            className="text-[15px] leading-relaxed"
            dangerouslySetInnerHTML={{ __html: formatContent(message.content) }}
          />
        </div>
        <span
          className={`px-1 text-[11px] font-medium tracking-wide uppercase ${
            isUser ? 'text-right text-slate-400' : 'text-slate-400'
          }`}
        >
          {isUser ? 'You' : 'Assistant'} · {new Date(message.createdAt).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })}
        </span>
      </div>
    </div>
  )
}
