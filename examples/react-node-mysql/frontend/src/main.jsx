import React, { useEffect, useState } from "react";
import { createRoot } from "react-dom/client";
import "./style.css";

function App() {
  const [items, setItems] = useState([]);
  const [status, setStatus] = useState("正在连接后端和 MySQL…");
  useEffect(() => {
    Promise.all([fetch("/api/health").then(r => r.json()), fetch("/api/items").then(r => r.json())])
      .then(([health, rows]) => { setStatus(health.status === "UP" ? "全部服务正常" : "服务异常"); setItems(rows); })
      .catch(() => setStatus("服务异常"));
  }, []);
  return <main><p>AI-Deploy runnable demo</p><h1>React + Node.js + MySQL</h1><strong>{status}</strong><ul>{items.map(item => <li key={item.id}>{item.name}</li>)}</ul></main>;
}

createRoot(document.getElementById("root")).render(<App />);

