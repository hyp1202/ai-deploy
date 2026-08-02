import express from "express";
import mysql from "mysql2/promise";

const app = express();
const pool = mysql.createPool({
  host: process.env.DB_HOST || "db",
  port: Number(process.env.DB_PORT || 3306),
  database: process.env.DB_NAME || "demo",
  user: process.env.DB_USERNAME || "demo",
  password: process.env.DB_PASSWORD || "demo-local-only",
  connectionLimit: 4
});

app.get("/api/health", async (_request, response, next) => {
  try {
    const [[row]] = await pool.query("SELECT 1 AS value");
    response.json({ status: row.value === 1 ? "UP" : "DOWN", database: "UP" });
  } catch (error) { next(error); }
});
app.get("/api/items", async (_request, response, next) => {
  try {
    const [rows] = await pool.query("SELECT id, name FROM demo_item ORDER BY id");
    response.json(rows);
  } catch (error) { next(error); }
});
app.use((error, _request, response, _next) => {
  console.error("request failed", error.name);
  response.status(503).json({ error: "service_unavailable" });
});
app.listen(Number(process.env.PORT || 8080), "0.0.0.0");

