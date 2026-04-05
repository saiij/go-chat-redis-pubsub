import { useState, useEffect, useRef } from "react";
import "./App.css";

const WS_URL = "ws://localhost:8082/ws";

export default function App() {
  const [username, setUsername] = useState("");
  const [joined, setJoined] = useState(false);
  const [messages, setMessages] = useState([]);
  const [input, setInput] = useState("");
  const ws = useRef(null);
  const bottomRef = useRef(null);

  useEffect(() => {
    if (!joined) return;

    ws.current = new WebSocket(WS_URL);

    ws.current.onmessage = (e) => {
      const data = JSON.parse(e.data);
      setMessages((prev) => [...prev, data]);
    };

    ws.current.onclose = () => {
      setMessages((prev) => [
        ...prev,
        { system: true, text: "Disconnected from server" },
      ]);
    };

    return () => ws.current.close();
  }, [joined]);

  useEffect(() => {
    bottomRef.current?.scrollIntoView({ behavior: "smooth" });
  }, [messages]);

  function join(e) {
    e.preventDefault();
    if (username.trim()) setJoined(true);
  }

  function send(e) {
    e.preventDefault();
    if (!input.trim() || ws.current?.readyState !== WebSocket.OPEN) return;
    ws.current.send(JSON.stringify({ username, text: input.trim() }));
    setInput("");
  }

  if (!joined) {
    return (
      <div className="screen">
        <div className="join-box">
          <h1>Chat</h1>
          <form onSubmit={join}>
            <input
              autoFocus
              placeholder="Your name"
              value={username}
              onChange={(e) => setUsername(e.target.value)}
            />
            <button type="submit">Join</button>
          </form>
        </div>
      </div>
    );
  }

  return (
    <div className="screen">
      <div className="chat-box">
        <header className="chat-header">
          <span>Chat</span>
          <span className="chat-user">@{username}</span>
        </header>

        <div className="messages">
          {messages.map((msg, i) =>
            msg.system ? (
              <div key={i} className="msg system">{msg.text}</div>
            ) : (
              <div key={i} className={`msg ${msg.username === username ? "own" : "other"}`}>
                <span className="msg-user">{msg.username}</span>
                <span className="msg-text">{msg.text}</span>
              </div>
            )
          )}
          <div ref={bottomRef} />
        </div>

        <form className="input-row" onSubmit={send}>
          <input
            autoFocus
            placeholder="Message..."
            value={input}
            onChange={(e) => setInput(e.target.value)}
          />
          <button type="submit">Send</button>
        </form>
      </div>
    </div>
  );
}
