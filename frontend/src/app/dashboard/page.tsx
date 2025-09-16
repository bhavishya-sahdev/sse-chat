"use client";

import { api, getCookie } from "@/utils/api";
import { useState, useEffect, useRef } from "react";

interface Message {
  id?: number;
  userId: number;
  username: string;
  roomId: number;
  content: string;
  createdAt: string;
  isOwn?: boolean;
}

export default function DashboardPage() {
  const [messages, setMessages] = useState<Message[]>([]);
  const [inputMessage, setInputMessage] = useState("");
  const [isConnected, setIsConnected] = useState(false);
  const eventSourceRef = useRef<EventSource | null>(null);

  useEffect(() => {
    api.userDetails()
    const accessToken = getCookie('access_token');
    if (!accessToken) {
      console.error("No access token found");
      return;
    }

    // Create EventSource connection with token in URL
    const eventSource = new EventSource(`http://localhost:8080/api/chat/stream?token=${accessToken}`);

    eventSourceRef.current = eventSource;

    eventSource.onopen = () => {
      console.log("SSE connection opened");
      setIsConnected(true);
    };

    eventSource.onmessage = (event) => {
      try {
        const data = JSON.parse(event.data);

        if (data.type === "connected") {
          console.log("Connected to chat:", data.message);
        } else {
          // This is a chat message
          setMessages(prev => [...prev, data]);
        }
      } catch (error) {
        console.error("Error parsing message:", error);
      }
    };

    eventSource.onerror = async (error) => {
      console.error("SSE error:", error);

      if (eventSource.readyState === EventSource.CLOSED) {
        await api.refershSession()
      }

      setIsConnected(false);
    };

    return () => {
      eventSource.close();
      setIsConnected(false);
    };
  }, []);

  const sendMessage = async () => {
    if (!inputMessage.trim()) return;

    const accessToken = getCookie('access_token');

    if (!accessToken) {
      console.error("No access token found");
      return;
    }

    try {
      const response = await fetch("http://localhost:8080/api/chat/send", {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
          "Authorization": `Bearer ${accessToken}`
        },
        body: JSON.stringify({ content: inputMessage })
      });

      if (response.ok) {
        setInputMessage("");
      } else {
        console.error("Failed to send message");
      }
    } catch (error) {
      console.error("Error sending message:", error);
    }
  };

  const handleKeyDown = (e: React.KeyboardEvent) => {
    if (e.key === "Enter" && !e.shiftKey) {
      e.preventDefault();
      sendMessage();
    }
  };


  return (
    <div className="min-h-screen !text-white" style={{ backgroundColor: '#20252D' }}>
      <div className="container mx-auto px-4 py-8">
        <div className="max-w-4xl mx-auto">
          <div className="mb-4 flex items-center justify-between">
            <h1 className="text-2xl font-bold text-white">Chat Room</h1>
            <div className="flex items-center">
              <div className={`w-3 h-3 mr-2 ${isConnected ? 'bg-green-500' : 'bg-red-500'}`}></div>
              <span className="text-sm text-gray-400">
                {isConnected ? 'Connected' : 'Disconnected'}
              </span>
            </div>
          </div>

          <div className="p-4 mb-4" style={{ height: '400px', overflowY: 'auto' }}>
            {messages.length === 0 ? (
              <div className="text-gray-500 text-center">No messages yet. Start the conversation!</div>
            ) : (
              messages.map((message, index) => (
                <div key={index} className="mb-3 p-3 bg-gray-700">
                  <div className="text-sm text-gray-400 mb-1">
                    @{message.username} • {new Date(message.createdAt).toLocaleTimeString()}
                  </div>
                  <div className="text-white">{message.content}</div>
                </div>
              ))
            )}
          </div>

          <div className="flex gap-2">
            <input
              type="text"
              value={inputMessage}
              onChange={(e) => setInputMessage(e.target.value)}
              onKeyDown={handleKeyDown}
              placeholder="Type your message..."
              className="flex-1 px-4 py-2 bg-gray-800 border border-gray-600 text-white placeholder-gray-400 focus:outline-none focus:border-yellow-500"
            />
            <button
              onClick={sendMessage}
              disabled={!isConnected || !inputMessage.trim()}
              className="px-6 py-2 bg-yellow-500 text-black hover:bg-yellow-400 disabled:opacity-50 disabled:cursor-not-allowed"
            >
              Send
            </button>
          </div>
        </div>
      </div>
    </div>
  );
}