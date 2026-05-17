declare module 'eventsource' {
  export default class EventSource {
    constructor(url: string, eventSourceInitDict?: { headers?: Record<string, string> })
    static readonly CONNECTING = 0
    static readonly OPEN = 1
    static readonly CLOSED = 2
    readonly readyState: number
    onopen: ((this: EventSource, ev: MessageEvent) => unknown) | null
    onmessage: ((this: EventSource, ev: MessageEvent) => unknown) | null
    onerror: ((this: EventSource, ev: MessageEvent) => unknown) | null
    addEventListener(type: string, listener: EventListener): void
    removeEventListener(type: string, listener: EventListener): void
    close(): void
  }
}
