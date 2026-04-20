import crypto from "crypto";

import express from "express";

const app = express();
const port = 9090;
const pendingCodes = new Map();

app.use(express.urlencoded({ extended: false }));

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

app.get("/o/oauth2/v2/auth", (req, res) => {
  const {
    client_id: clientId,
    redirect_uri: redirectURI,
    response_type: responseType,
    state,
    code_challenge: codeChallenge,
    code_challenge_method: codeChallengeMethod
  } = req.query;

  if (!clientId || !redirectURI || responseType !== "code" || !state || !codeChallenge || codeChallengeMethod !== "S256") {
    return res.status(400).json({ ok: false, message: "Invalid authorization request" });
  }

  const authorizationCode = base64Url(crypto.randomBytes(24));
  pendingCodes.set(authorizationCode, {
    clientId,
    redirectURI,
    codeChallenge
  });

  const redirectTarget = new URL(String(redirectURI));
  redirectTarget.searchParams.set("code", authorizationCode);
  redirectTarget.searchParams.set("state", String(state));

  return res.redirect(redirectTarget.toString());
});

app.post("/token", (req, res) => {
  const {
    client_id: clientId,
    client_secret: clientSecret,
    code,
    code_verifier: codeVerifier,
    grant_type: grantType,
    redirect_uri: redirectURI
  } = req.body;

  const pending = pendingCodes.get(code);
  if (!pending || !clientId || !clientSecret || !codeVerifier || grantType !== "authorization_code") {
    return res.status(400).json({ ok: false, message: "Invalid token request" });
  }

  const expectedChallenge = base64Url(sha256(codeVerifier));
  if (
    pending.clientId !== clientId ||
    pending.redirectURI !== redirectURI ||
    pending.codeChallenge !== expectedChallenge
  ) {
    return res.status(400).json({ ok: false, message: "PKCE verification failed" });
  }

  pendingCodes.delete(code);

  return res.json({
    access_token: "mock-access-token",
    refresh_token: "mock-refresh-token",
    token_type: "Bearer",
    expires_in: 3600,
    id_token: "mock-id-token"
  });
});

app.listen(port, () => {
  console.log(`Mock Google OAuth provider listening on http://localhost:${port}`);
});
