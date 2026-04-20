$ErrorActionPreference = "Stop"

docker run --rm -v "${PWD}:/src" -w /src semgrep/semgrep semgrep --config p/owasp-top-ten app/
