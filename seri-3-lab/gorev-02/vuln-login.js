import Database from "better-sqlite3";
import express from "express";

const db = new Database("app.db");
const app = express();

app.use(express.json());

app.post("/login", (req, res) => {
  const { username = "", password = "" } = req.body;

  // KASITLI HATA: kullanıcı girdisi doğrudan SQL içine gömülüyor.
  const query = `SELECT id, username FROM users WHERE username = '${username}' AND password = '${password}'`;

  try {
    const row = db.prepare(query).get();
    if (!row) {
      return res.status(401).json({ ok: false, message: "Invalid credentials" });
    }

    return res.json({ ok: true, user: row, mode: "vulnerable", query });
  } catch (error) {
    return res.status(500).json({ ok: false, error: error.message, query });
  }
});

app.listen(3001, () => {
  console.log("Vulnerable login listening on http://localhost:3001");
});
