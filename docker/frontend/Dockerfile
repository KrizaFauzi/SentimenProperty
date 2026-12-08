# Build context: root repo (agar nginx.conf di docker/frontend/ ikut terbaca
# tanpa BuildKit). Root .dockerignore membatasi isi context ke frontend/ dan docker/frontend/.
FROM oven/bun:1 AS build
WORKDIR /app
COPY frontend/package.json frontend/bun.lock ./
RUN bun install --frozen-lockfile
COPY frontend/ .
RUN bun run build

FROM nginx:alpine
COPY docker/frontend/nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=build /app/build /usr/share/nginx/html
EXPOSE 80
