import cookieParser from "cookie-parser";
import dotenv from "dotenv";
import express from "express";
import jwt from "jsonwebtoken";

dotenv.config();

const app = express();
const port = Number(process.env.PORT || 3005);
const secret = process.env.JWT_SECRET || "";

if (secret.length < 32) {
  throw new Error("JWT_SECRET must be at least 32 characters long");
}

app.use(cookieParser());
app.use(express.json());

function issueToken(user) {
  return jwt.sign(
    {
      sub: user.id,
      role: user.role
    },
    secret,
    {
      algorithm: "HS256",
      expiresIn: "15m",
      issuer: "seri-3-lab"
    }
  );
}

function auth(req, res, next) {
  const token = req.cookies.access_token;
  if (!token) {
    return res.status(401).json({ ok: false, message: "Missing token" });
  }

  const decodedHeader = jwt.decode(token, { complete: true });
  if (!decodedHeader || decodedHeader.header?.alg === "none") {
    return res.status(401).json({ ok: false, message: "Rejected insecure JWT algorithm" });
  }

  try {
    req.user = jwt.verify(token, secret, {
      algorithms: ["HS256"],
      issuer: "seri-3-lab"
    });
    return next();
  } catch (error) {
    return res.status(401).json({ ok: false, message: error.message });
  }
}

app.post("/login", (req, res) => {
  const { username } = req.body;
  const token = issueToken({
    id: username || "demo-user",
    role: "user"
  });

  res.cookie("access_token", token, {
    httpOnly: true,
    sameSite: "lax",
    secure: process.env.COOKIE_SECURE === "true",
    maxAge: 15 * 60 * 1000
  });

  return res.json({ ok: true, message: "JWT issued in HttpOnly cookie" });
});

app.get("/profile", auth, (req, res) => {
  res.json({ ok: true, user: req.user });
});

app.listen(port, () => {
  console.log(`JWT audit demo listening on http://localhost:${port}`);
});
