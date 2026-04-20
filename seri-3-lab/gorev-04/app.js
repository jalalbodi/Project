import cookieParser from "cookie-parser";
import csrf from "csurf";
import express from "express";

const app = express();

app.use(cookieParser());
app.use(express.urlencoded({ extended: false }));

const transfers = [];
const csrfProtection = csrf({ cookie: true });

app.get("/unsafe/transfer", (_req, res) => {
  res.send(`
    <form method="POST" action="/unsafe/transfer">
      <input name="to" value="mallory" />
      <input name="amount" value="1000" />
      <button type="submit">Transfer</button>
    </form>
  `);
});

app.post("/unsafe/transfer", (req, res) => {
  transfers.push({
    mode: "unsafe",
    to: req.body.to,
    amount: req.body.amount
  });

  res.send(`Unsafe transfer completed: ${req.body.amount} -> ${req.body.to}`);
});

app.get("/transfer", csrfProtection, (req, res) => {
  res.send(`
    <form method="POST" action="/transfer">
      <input type="hidden" name="_csrf" value="${req.csrfToken()}" />
      <input name="to" value="trusted-user" />
      <input name="amount" value="25" />
      <button type="submit">Secure Transfer</button>
    </form>
  `);
});

app.post("/transfer", csrfProtection, (req, res) => {
  transfers.push({
    mode: "secure",
    to: req.body.to,
    amount: req.body.amount
  });

  res.send(`Secure transfer completed: ${req.body.amount} -> ${req.body.to}`);
});

app.get("/transfers", (_req, res) => {
  res.json(transfers);
});

app.listen(3004, () => {
  console.log("CSRF demo listening on http://localhost:3004");
});
