import express from "express";

const app = express();

function escapeHtml(input = "") {
  return input
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;")
    .replaceAll("'", "&#39;");
}

app.get("/vuln", (req, res) => {
  const message = req.query.message ?? "";

  // KASITLI HATA: kullanıcı girdisi doğrudan HTML içine yazılıyor.
  res.send(`
    <html>
      <body>
        <h1>Reflected Message</h1>
        <div>${message}</div>
      </body>
    </html>
  `);
});

app.get("/secure", (req, res) => {
  const message = String(req.query.message ?? "");

  // Savunma 1: CSP ile inline script ve third-party script yüklemelerini sınırla.
  res.setHeader(
    "Content-Security-Policy",
    "default-src 'self'; script-src 'self'; object-src 'none'; base-uri 'self'; frame-ancestors 'none'"
  );

  // Savunma 2: çıktı kodlaması uygula.
  res.send(`
    <html>
      <body>
        <h1>Safe Message</h1>
        <div>${escapeHtml(message)}</div>
      </body>
    </html>
  `);
});

app.listen(3003, () => {
  console.log("XSS demo listening on http://localhost:3003");
});
