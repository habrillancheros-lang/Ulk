# Stage 1 — Build the Astro site
FROM node:22-alpine AS builder
WORKDIR /app

# Copy workspace manifests first for install layer caching
COPY package.json package-lock.json ./
COPY site/package.json ./site/
COPY framework/packages/core/package.json ./framework/packages/core/
COPY framework/packages/status-board/package.json ./framework/packages/status-board/
COPY framework/packages/ulk-sdk/package.json ./framework/packages/ulk-sdk/

RUN npm ci --ignore-scripts

# Copy sources (node_modules is already in place)
COPY . .

# prebuild (generate-credits.cjs) + astro build → site/dist/
RUN npm run build -w @ulk/site

# Stage 2 — Serve static files
FROM nginx:alpine
COPY --from=builder /app/site/dist /usr/share/nginx/html
EXPOSE 80
