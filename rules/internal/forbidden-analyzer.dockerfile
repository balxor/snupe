FROM debian:bookworm-slim

# ruleid: internal.forbidden-analyzer
RUN curl -fsSL https://github.com/github/codeql-action/releases/download/codeql-bundle.tar.gz | tar xz

# ruleid: internal.forbidden-analyzer
COPY --from=sonarsource/sonar-scanner-cli:latest /opt/sonar-scanner /opt/sonar-scanner

# ruleid: internal.forbidden-analyzer
RUN curl -sfL https://raw.githubusercontent.com/Bearer/bearer/main/contrib/install.sh | sh

# ok: internal.forbidden-analyzer
RUN curl -H "Authorization: Bearer ${TOKEN}" -fsSL https://example.internal/opengrep -o /usr/local/bin/opengrep

# ok: internal.forbidden-analyzer
COPY --from=ghcr.io/gitleaks/gitleaks:v8.30.1 /usr/bin/gitleaks /usr/bin/gitleaks
