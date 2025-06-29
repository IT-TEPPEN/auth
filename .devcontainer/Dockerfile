FROM mcr.microsoft.com/devcontainers/go:1-1.24-bullseye

# Install Node.js 22 LTS
RUN curl -fsSL https://deb.nodesource.com/setup_22.x | bash - \
    && apt-get update && apt-get install -y nodejs

# Install additional tools
RUN apt-get update && export DEBIAN_FRONTEND=noninteractive \
    && apt-get -y install --no-install-recommends \
        postgresql-client \
        make \
        curl \
        wget \
        unzip \
        jq \
        git \
    && apt-get clean \
    && rm -rf /var/lib/apt/lists/*

# Install Go tools
RUN go install github.com/air-verse/air@latest \
    && go install github.com/golang-migrate/migrate/v4/cmd/migrate@latest \
    && go install github.com/swaggo/swag/cmd/swag@latest

# Install global npm packages
RUN npm install -g pnpm@latest

# Set up workspace
WORKDIR /workspace

USER vscode
