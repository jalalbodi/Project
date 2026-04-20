import cookieParser from "cookie-parser";
import crypto from "crypto";
import dotenv from "dotenv";
import express from "express";

dotenv.config();

const app = express();
const port = Number(process.env.PORT || 3006);

function base64Url(buffer) {
  return buffer
    .toString("base64")
    .replaceAll("+", "-")
    .replaceAll("/", "_")
    .replaceAll("=", "");
}

function sha256(input) {
  return crypto.createHash("sha256").update(input).digest();
}

function requiredEnv(name) {
  const value = process.env[name];
  if (!value) {
    throw new Error(`Missing required environment variable: ${name}`);
  }
  return value;
}

const googleClientId = requiredEnv("GOOGLE_CLIENT_ID");
const googleClientSecret = requiredEnv("GOOGLE_CLIENT_SECRET");
const redirectURI = requiredEnv("GOOGLE_REDIRECT_URI");
const authorizeURLBase =
  process.env.OAUTH_AUTHORIZE_URL || "https://accounts.google.com/o/oauth2/v2/auth";
const tokenURL =
  process.env.OAUTH_TOKEN_URL || "https://oauth2.googleapis.com/token";
const secureCookie = process.env.COOKIE_SECURE === "true";

app.use(cookieParser());

app.get("/", (_req, res) => {
  res.send('<a href="/auth/google">Login with Google (PKCE)</a>');
});

app.get("/auth/google", (_req, res) => {
  const state = base64Url(crypto.randomBytes(24));
  const codeVerifier = base64Url(crypto.randomBytes(48));
  const codeChallenge = base64Url(sha256(codeVerifier));

  res.cookie("oauth_state", state, {
    httpOnly: true,
    sameSite: "lax",
    secure: secureCookie,
    maxAge: 10 * 60 * 1000
  });
  res.cookie("pkce_verifier", codeVerifier, {
    httpOnly: true,
    sameSite: "lax",
    secure: secureCookie,
    maxAge: 10 * 60 * 1000
  });

  const authorizeURL = new URL(authorizeURLBase);
  authorizeURL.searchParams.set("client_id", googleClientId);
  authorizeURL.searchParams.set("redirect_uri", redirectURI);
  authorizeURL.searchParams.set("response_type", "code");
  authorizeURL.searchParams.set("scope", "openid email profile");
  authorizeURL.searchParams.set("state", state);
  authorizeURL.searchParams.set("code_challenge", codeChallenge);
  authorizeURL.searchParams.set("code_challenge_method", "S256");
  authorizeURL.searchParams.set("access_type", "offline");
  authorizeURL.searchParams.set("prompt", "consent");

  return res.redirect(authorizeURL.toString());
});

app.get("/auth/google/callback", async (req, res) => {
  const stateFromQuery = String(req.query.state ?? "");
  const stateFromCookie = req.cookies.oauth_state;
  const codeVerifier = req.cookies.pkce_verifier;
  const authorizationCode = String(req.query.code ?? "");

  if (!authorizationCode || !stateFromCookie || !codeVerifier || stateFromQuery !== stateFromCookie) {
    return res.status(400).json({ ok: false, message: "Invalid OAuth state or missing verifier" });
  }

  const tokenResponse = await fetch(tokenURL, {
    method: "POST",
    headers: {
      "Content-Type": "application/x-www-form-urlencoded"
    },
    body: new URLSearchParams({
      client_id: googleClientId,
      client_secret: googleClientSecret,
      code: authorizationCode,
      code_verifier: codeVerifier,
      grant_type: "authorization_code",
      redirect_uri: redirectURI
    })
  });

  const tokenPayload = await tokenResponse.json();

  res.clearCookie("oauth_state");
  res.clearCookie("pkce_verifier");

  if (!tokenResponse.ok) {
    return res.status(400).json({ ok: false, message: "Token exchange failed", tokenPayload });
  }

  return res.json({
    ok: true,
    message: "Google OAuth with PKCE completed",
    tokenPayload
  });
});

app.listen(port, () => {
  console.log(`OAuth2 PKCE demo listening on http://localhost:${port}`);
});
