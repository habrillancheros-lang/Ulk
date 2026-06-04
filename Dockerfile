# Stage 1 — Build the Astro site
FROM node:22-alpine AS builder
WORKDIR /app

COPY . .
RUN npm install
RUN npm run build -w @ulk/site

# Stage 2 — Serve static files
FROM nginx:alpine
COPY --from=builder /app/site/dist /usr/share/nginx/html
EXPOSE 80
