# Stage 1 — Build the Astro site
FROM node:22-alpine AS builder
WORKDIR /app

COPY . .
# --ignore-scripts skips the root prepare hook (copies git hooks, fails without .git)
# @ulk/site has no dependency on other workspace packages so their build is not needed
RUN npm install --ignore-scripts
RUN npm run build -w @ulk/site

# Stage 2 — Serve static files
FROM nginx:alpine
COPY --from=builder /app/site/dist /usr/share/nginx/html
EXPOSE 80
