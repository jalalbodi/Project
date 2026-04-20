import fs from "fs";

import Database from "better-sqlite3";

const sql = fs.readFileSync(new URL("./schema.sql", import.meta.url), "utf8");
const db = new Database("app.db");

db.exec(sql);
db.close();

console.log("Seeded app.db from schema.sql");
