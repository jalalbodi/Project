import Database from "better-sqlite3";
import express from "express";

const db = new Database("app.db");
const app = express();

app.use(express.json());

app.post("/login", (req, res) => {
  const { username = "", password = "" } = req.body;

  // Savunma: parametreli sorgu kullanılarak injection engellenir.
  const stmt = db.prepare(
    "SELECT id, username FROM users WHERE username = ? AND password = ?"
  );
  const row = stmt.get(username, password);

  if (!row) {
    return res.status(401).json({ ok: false, message: "Invalid credentials" });
  }

  return res.json({ ok: true, user: row, mode: "secure" });
});

app.listen(3002, () => {
  console.log("Secure login listening on http://localhost:3002");
});
