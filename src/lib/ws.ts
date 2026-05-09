import { useAppStore } from "../store/app"

const WS_URL = "ws://localhost:7474/ws"

let socket: WebSocket | null = null

export function connectWS() {
  if (socket && (socket.readyState === WebSocket.OPEN || socket.readyState === WebSocket.CONNECTING)) return
  socket = new WebSocket(WS_URL)
  socket.onmessage = (event) => {
    try {
      const msg = JSON.parse(event.data) as { type: string; text: string }
      const store = useAppStore.getState()
      const panel = store.activePanel === "weekly" ? "weekly" : "daily"
      if (msg.type === "chunk" && msg.text) {
        store.appendChunk(panel, msg.text)
      } else if (msg.type === "done") {
        store.setStreaming(false)
      }
    } catch {
      console.error("ws: malformed message", event.data)
    }
  }
  socket.onclose = () => {
    setTimeout(connectWS, 2000) // reconnect
  }
}
