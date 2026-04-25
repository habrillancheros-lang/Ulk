---
name: ulk-docker
description: "Manage Docker containers, images, and compose stacks. Use for any Docker/container operation."
---

# Docker via CLI

## Prerequisite
Verify: `command -v docker && docker info`

## Containers
```bash
docker ps                          # Running containers
docker ps -a                       # All containers
docker logs <container> --follow   # Stream logs
docker exec -it <container> sh     # Shell access
docker stop $(docker ps -q)        # Stop all
```

## Images
```bash
docker build -t <name>:<tag> .
docker images
docker image prune -f              # Clean unused
```

## Compose
```bash
docker compose up -d
docker compose down
docker compose logs -f <service>
docker compose ps
```
